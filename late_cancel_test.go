package turborel

import (
	"bufio"
	"context"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// TestLateCancelWaited holds a call until a Cancel it began has ended.
//
// Verifies: [PROTOCOL Cancel 'Z'] a Cancel names the session, not a
// statement, and cancels what the session runs as it arrives: a call
// whose context ends as its statement does begins a Cancel that may
// arrive after the statement ended, so the call does not return, and the
// connection runs nothing more, until the server has taken that Cancel
// and closed its connection [CLIENT Running statements].
func TestLateCancelWaited(t *testing.T) {
	t.Parallel()

	listener, err := (&net.ListenConfig{}).Listen(context.Background(), networkTCP, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = listener.Close() })

	const held = 150 * time.Millisecond

	var cancelClosed atomic.Int64

	go serveLateCancel(t, listener, held, &cancelClosed)

	c, err := ConnectTo(context.Background(), TCP(listener.Addr().String()), "ANN", Trust{}, fakeConfig(DefaultOffer()))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = c.stream.Close() })

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(20*time.Millisecond, cancel)

	_, err = c.Query(ctx, "VALUES 1")
	returned := time.Now().UnixNano()

	if err != nil || cancelClosed.Load() == 0 || returned < cancelClosed.Load() {
		t.Errorf("the call returned before the Cancel it began ended: %v", err)
	}
}

// serveLateCancel serves TestLateCancelWaited: a session whose Query ends
// once the Cancel's connection is made, then that connection, held a
// while before it is closed, its close's time kept.
func serveLateCancel(t *testing.T, listener net.Listener, held time.Duration, cancelClosed *atomic.Int64) {
	t.Helper()

	session, err := listener.Accept()
	if err != nil {
		return
	}

	f := &fake{t: t, conn: session, r: bufio.NewReader(session)}
	greeted(nil)(f)
	f.expect(kindQuery)

	canceller, err := listener.Accept()
	if err != nil {
		return
	}

	// The statement ends before the Cancel is taken, which the server
	// holds a while, then closes.
	f.complete("00000", false)

	if kind, _, err := readFrame(bufio.NewReader(canceller), maxBody, false); err != nil || kind != kindCancel {
		t.Errorf("the second connection sent %c, %v", kind, err)
	}

	time.Sleep(held)
	cancelClosed.Store(time.Now().UnixNano())
	_ = canceller.Close()

	_, _ = f.r.ReadByte() // Read until the client closes.
	_ = session.Close()
}
