package turborel

import (
	"context"
	"database/sql/driver"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

// TestReopenAgain decides whether a round is made again, and how long it
// waits.
//
// Verifies: [CLIENT Several servers] a round is made again only if a host
// refused for a reopen, SQLSTATE 08T02, by its SQLSTATE alone, and the
// wait ends within the connect timeout; never with no timeout, and never
// for another refusal, as 08004, 08T01 or 08006. Each wait doubles, or is
// the round's time if that is longer, and is at least 1 ms, so a round
// measured as 0 is not made again at once [PROTOCOL Errors and notices].
func TestReopenAgain(t *testing.T) {
	t.Parallel()

	of := func(state string) tried { return tried{at: "a", failure: &Error{SQLState: state}} }
	second := time.Second
	reopened := []tried{of(sqlstateConnectionRejected), of(sqlstateReopening)}

	if !again(reopened, second, second, 3*second) {
		t.Error("a reopen within the timeout was not made again")
	}

	if again(reopened, 2*second, second, 3*second) {
		t.Error("the wait would end at the timeout")
	}

	if again(reopened, 0, 0, 0) {
		t.Error("no timeout, no bound to keep")
	}

	for _, other := range []string{sqlstateConnectionRejected, sqlstateNotRetried, sqlstateConnectionFailure} {
		if again([]tried{of(other)}, 0, 0, second) {
			t.Errorf("%s was made again", other)
		}
	}

	ms := time.Millisecond
	if pause(0, 3*ms) != 3*ms || pause(3*ms, ms) != 6*ms || pause(6*ms, 20*ms) != 20*ms {
		t.Error("each wait is twice the one before, or the round's, if longer")
	}

	if first := pause(0, 0); first != ms || pause(first, 0) != 2*ms {
		t.Error("a round measured as taking no time waits 1 ms, then doubles")
	}
}

// reopening serves each connection made to a local port: the first
// refused of them refuse a login with SQLSTATE 08T02, the rest are
// greeted; it gives the port and the count of connections made.
func reopening(t *testing.T, refused int) (uint16, *atomic.Int32) {
	t.Helper()

	return reopeningAs(t, sqlstateReopening, refused)
}

// reopeningAs serves each connection made to a local port: the first
// refused of them refuse a login with sqlstate, the rest are greeted; it
// gives the port and the count of connections made.
func reopeningAs(t *testing.T, sqlstate string, refused int) (uint16, *atomic.Int32) {
	t.Helper()

	var made atomic.Int32

	scripts := make([]func(f *fake), 0, refused+1)
	for range refused {
		scripts = append(scripts, func(f *fake) {
			made.Add(1)
			rejected(sqlstate)(f)
		})
	}

	scripts = append(scripts, func(f *fake) {
		made.Add(1)
		greeted(nil)(f)
	})

	return listen(t, scripts...), &made
}

// TestConnectAgainPastReopen connects again to a server whose database is
// opened again in place.
//
// Verifies: [CLIENT Several servers] a round of the hosts that kept none,
// one refusing with 08T02, is made again after a wait, until the server
// takes the login; with connect_timeout 0 no round is made again, the
// refusal given; past the connect timeout the rounds end with the
// refusal, and database/sql is given it wrapping driver.ErrBadConn
// [PROTOCOL Errors and notices].
func TestConnectAgainPastReopen(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	port, made := reopening(t, 3)
	s := localSettings(port)
	s.TLSMode = TLSDisable

	c, err := s.Connect(ctx)
	if err != nil || made.Load() != 4 {
		t.Fatalf("after %d connections: %v", made.Load(), err)
	}

	_ = c.Close()

	port, made = reopening(t, 1)
	unbounded := localSettings(port)
	unbounded.TLSMode, unbounded.ConnectTimeout = TLSDisable, 0

	_, err = unbounded.Connect(ctx)
	if assertState(t, err, sqlstateReopening); made.Load() != 1 {
		t.Errorf("with no timeout, %d connections", made.Load())
	}

	port, made = reopening(t, 1000)
	bounded := localSettings(port)
	// Long enough that a slow runner's login is no wait run out, short
	// enough that the rounds end soon.
	bounded.TLSMode, bounded.ConnectTimeout = TLSDisable, time.Second

	began := time.Now()

	_, err = NewDBConnector(bounded).Connect(ctx)
	if assertState(t, err, sqlstateReopening); !errors.Is(err, driver.ErrBadConn) || made.Load() < 2 ||
		time.Since(began) > 3*time.Second {
		t.Errorf("past the timeout: %d connections in %v, %v", made.Load(), time.Since(began), err)
	}
}
