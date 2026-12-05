//go:build unix

package turborel

import (
	"context"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestWaitThroughSignals waits out a login while signals interrupt it.
//
// Verifies: [CLIENT Timeouts] a read a signal interrupts (EINTR) is made
// again, no failure of the connection, and with the time left of its
// limit: each wait is bounded by a deadline set once as it began, so a
// login whose server never answers fails as the connect timeout runs out,
// not sooner and not a whole timeout later, however many signals came.
func TestWaitThroughSignals(t *testing.T) {
	t.Parallel()

	listener, err := (&net.ListenConfig{}).Listen(context.Background(), networkTCP, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		held, err := listener.Accept()
		if err == nil {
			t.Cleanup(func() { _ = held.Close() })
		}
	}()

	// A handler installed, so each signal interrupts the waiting system
	// call rather than being ignored.
	caught := make(chan os.Signal, 1)
	signal.Notify(caught, syscall.SIGWINCH)
	t.Cleanup(func() { signal.Stop(caught) })

	done := make(chan struct{})
	t.Cleanup(func() { close(done) })

	go func() {
		for {
			select {
			case <-done:
				return
			case <-time.After(5 * time.Millisecond):
				_ = syscall.Kill(os.Getpid(), syscall.SIGWINCH)
			}
		}
	}()

	const within = 300 * time.Millisecond

	began := time.Now()
	config := &Config{Timeouts: Timeouts{Connect: within}}

	_, err = ConnectTo(context.Background(), TCP(listener.Addr().String()), "ANN", Trust{}, config)
	took := time.Since(began)

	if err == nil || !strings.Contains(err.Error(), "did not answer in time") || took < within || took > 2*within {
		t.Errorf("after %v: %v", took, err)
	}
}
