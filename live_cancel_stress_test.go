package turborel

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"math/rand/v2"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// stressFor is how long TestLiveLateCancel runs: a few seconds, or as
// TURBOREL_STRESS_SECONDS says.
func stressFor() time.Duration {
	if d, err := time.ParseDuration(os.Getenv("TURBOREL_STRESS_SECONDS") + "s"); err == nil && d > 0 {
		return d
	}

	return 4 * time.Second
}

// TestLiveLateCancel runs callers that time out at random beside callers
// with no deadline on two connections.
//
// Verifies: [PROTOCOL Cancel 'Z'] a Cancel names the session, not a
// statement, so one sent as a caller's context ends may arrive after its
// statement ended; the driver waits for a Cancel it began before the
// connection runs another statement, so no statement of a caller with no
// deadline ever fails as cancelled, -920 [CLIENT Running statements]
// [CLIENT Pools].
func TestLiveLateCancel(t *testing.T) {
	t.Parallel()

	// Over a proxy that holds each Cancel back a little, as a network
	// between client and server may, so one comes after its statement
	// ended; in the clear, so the proxy sees which connection cancels.
	settings := liveSettings(t, delayingCancels(t, liveServer(t).Address), "tls_mode=disable")
	settings.HasPassword, settings.Passfile = false, ""

	db := sql.OpenDB(NewDBConnector(settings))
	db.SetMaxOpenConns(2)

	t.Cleanup(func() { _ = db.Close() })

	var (
		tally stressTally
		wg    sync.WaitGroup
	)

	until := time.Now().Add(stressFor())
	for caller := range 6 {
		wg.Go(func() { tally.run(t, db, caller%2 == 0, until) })
	}

	wg.Wait()
	t.Logf("%d of %d statements with no deadline were cancelled; %d timed out",
		tally.cancelled.Load(), tally.innocent.Load(), tally.timedOut.Load())

	if tally.cancelled.Load() != 0 || tally.innocent.Load() == 0 {
		t.Error("a statement with no deadline was cancelled")
	}
}

// stressTally counts TestLiveLateCancel's statements.
type stressTally struct {
	innocent, cancelled, timedOut atomic.Int64
}

// run queries until until, each with a deadline at random within 3 ms if
// deadline, else with none, and counts what comes of each.
func (s *stressTally) run(t *testing.T, db *sql.DB, deadline bool, until time.Time) {
	t.Helper()

	for time.Now().Before(until) {
		ctx, cancel := context.Background(), context.CancelFunc(func() {})
		if deadline {
			within := time.Duration(rand.IntN(3000)) * time.Microsecond //nolint:gosec // G404: a test's timing.
			ctx, cancel = context.WithTimeout(ctx, within)
		}

		var n int64

		err := db.QueryRowContext(ctx, "VALUES 1").Scan(&n)

		cancel()

		switch {
		case deadline:
			if err != nil {
				s.timedOut.Add(1)
			}
		case err == nil:
			s.innocent.Add(1)
		default:
			s.innocent.Add(1)

			if failure, ok := errors.AsType[*Error](err); ok && failure.SQLCode == sqlcodeCancelled {
				s.cancelled.Add(1)
			} else {
				t.Errorf("a statement with no deadline: %v", err)
			}
		}
	}
}

// delayingCancels is the address of a proxy to the server at upstream
// that forwards each connection as it is, but holds a Cancel, a
// connection whose first byte is Cancel's kind, back up to 3 ms.
func delayingCancels(t *testing.T, upstream string) string {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(context.Background(), networkTCP, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}

			go forward(client, upstream)
		}
	}()

	return listener.Addr().String()
}

// forward carries client's connection to upstream and back, a Cancel held
// back first.
func forward(client net.Conn, upstream string) {
	defer func() { _ = client.Close() }()

	server, err := (&net.Dialer{}).DialContext(context.Background(), networkTCP, upstream)
	if err != nil {
		return
	}

	defer func() { _ = server.Close() }()

	go func() {
		_, _ = io.Copy(client, server)
		_ = client.Close()
	}()

	first := make([]byte, 1)
	if _, err := io.ReadFull(client, first); err != nil {
		return
	}

	if first[0] == kindCancel {
		time.Sleep(time.Duration(rand.IntN(3000)) * time.Microsecond) //nolint:gosec // G404: a test's timing.
	}

	if _, err := server.Write(first); err == nil {
		_, _ = io.Copy(server, client)
	}
}
