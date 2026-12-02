package turborel

import (
	"bufio"
	"bytes"
	"context"
	"database/sql/driver"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// refusal is the message of the refusals these tests send.
const refusal = "the database is held: the account is suspended, call support"

// counted serves each connection made to a local port by script, as
// many as are made, and counts them; it gives the port and the count.
func counted(t *testing.T, script func(f *fake)) (uint16, *atomic.Int32) {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(context.Background(), networkTCP, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	var (
		accepted atomic.Int32
		serving  sync.WaitGroup
	)

	serving.Go(func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}

			accepted.Add(1)
			serving.Go(func() {
				defer func() { _ = conn.Close() }()

				_ = conn.SetDeadline(time.Now().Add(fakeWait))
				script(&fake{t: t, conn: conn, r: bufio.NewReader(conn)})
			})
		}
	})

	t.Cleanup(func() {
		_ = listener.Close()
		serving.Wait()
	})

	return portOf(t, listener), &accepted
}

// refuseFinal writes the refusal not to be retried, then waits for the
// client to close.
func (f *fake) refuseFinal() {
	f.reply(kindError, func(w *writer) {
		w.failure(&Error{SQLCode: sqlcodeConnection, SQLState: sqlstateRefusedFinal, Message: refusal})
	})

	_, _ = io.Copy(io.Discard, f.conn)
}

// assertRefusedFinal checks err is the refusal as the server sent it.
func assertRefusedFinal(t *testing.T, err error) {
	t.Helper()

	failure, ok := errors.AsType[*Error](err)
	if !ok || failure.SQLState != sqlstateRefusedFinal || failure.SQLCode != sqlcodeConnection ||
		failure.Message != refusal {
		t.Errorf("err = %v, want the refusal as sent", err)
	}
}

// TestRefusedFinal ends a connect at a refusal not to be retried.
//
// Verifies: [CLIENT Several servers] a refusal of SQLSTATE 08T01, sent
// as the connection is made before Hello is read or in reply to Hello,
// is given as the server sent it, its message unchanged; the next host
// is not tried, the same host not tried again, a pool's Get fails after
// one attempt, and database/sql is not told to connect again [PROTOCOL
// Opening a connection].
func TestRefusedFinal(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cases := []struct {
		name   string
		script func(f *fake)
	}{
		{"before Hello", (*fake).refuseFinal},
		{"after Hello", func(f *fake) {
			f.expect(kindHello)
			f.refuseFinal()
		}},
	}

	// Each case connects three ways, each once: by the settings, by a
	// pool and by database/sql.
	const connects = 3

	for _, c := range cases {
		refusing, refused := counted(t, c.script)
		next, reached := counted(t, greeted(nil))

		settings := localSettings(refusing, next)
		settings.TLSMode = TLSDisable

		_, err := settings.Connect(ctx)
		assertRefusedFinal(t, err)

		_, err = NewPool(settings, DefaultPoolConfig()).Get(ctx)
		assertRefusedFinal(t, err)

		_, err = NewDBConnector(settings).Connect(ctx)
		if assertRefusedFinal(t, err); errors.Is(err, driver.ErrBadConn) {
			t.Errorf("%s: the refusal is ErrBadConn", c.name)
		}

		if refused.Load() != connects || reached.Load() != 0 {
			t.Errorf("%s: the refusing server took %d, the next %d", c.name, refused.Load(), reached.Load())
		}
	}
}

// refusedStream is a connection to a server that sent what Reader
// holds and closed: each write fails.
type refusedStream struct {
	io.Reader
}

// Write fails, as to a server that has closed.
func (refusedStream) Write([]byte) (int, error) { return 0, net.ErrClosed }

// Close does nothing.
func (refusedStream) Close() error { return nil }

// TestRefusedBeforeHelloWritten reads the server's Error when Hello
// cannot be written.
//
// Verifies: [PROTOCOL Opening a connection] a server that sent an Error
// as the connection was made and closed before reading Hello gives that
// Error, not the write's failure; with nothing to read, the write's
// failure (SQLSTATE 08006) is given.
func TestRefusedBeforeHelloWritten(t *testing.T) {
	t.Parallel()

	var w writer

	w.frame(kindError, func() {
		w.failure(&Error{SQLCode: sqlcodeConnection, SQLState: sqlstateRefusedFinal, Message: refusal})
	})

	_, err := Open(context.Background(), refusedStream{bytes.NewReader(w.buf)}, "u", Trust{}, fakeConfig(DefaultOffer()))
	assertRefusedFinal(t, err)

	_, err = Open(context.Background(), refusedStream{bytes.NewReader(nil)}, "u", Trust{}, fakeConfig(DefaultOffer()))
	assertState(t, err, sqlstateConnectionFailure)
}
