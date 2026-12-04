package turborel

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
)

// endingStream is a connection whose server has ended it: its replies to
// read, then the end, and writes failing once failAfter have been
// written, as a server's closed side refuses them.
type endingStream struct {
	io.Reader

	writes    int
	failAfter int
}

func (s *endingStream) Write(b []byte) (int, error) {
	if s.writes >= s.failAfter {
		return 0, io.ErrClosedPipe
	}

	s.writes++

	return len(b), nil
}

func (*endingStream) Close() error { return nil }

// TestEndAfterPipelined reads the server's Error past requests the server
// did not read.
//
// Verifies: [PROTOCOL The end of a connection] a write failing as the
// server has closed, with requests pipelined behind the one refused,
// reads the server's last reply, past any reply before it, and gives the
// server's Error, not the write's failure, each request after it failing
// by that Error; with no Error to read, the write's failure (08006)
// [PROTOCOL Errors and notices].
func TestEndAfterPipelined(t *testing.T) {
	t.Parallel()

	var replies bytes.Buffer

	replies.Write(encodeReply(kindReady, func(w *writer) {
		w.str("ANN")
		w.buf = append(w.buf, make([]byte, keyBytes)...)
		w.strs(nil)
		w.str("turborel 0.1.0")
	}))

	for _, n := range []int{1, 2} {
		replies.Write(encodeReply(kindRows, func(w *writer) {
			w.u32(1)
			encodeValues(w, []Value{DecimalOf(int64(n), 0)})
		}))
	}

	replies.Write(encodeReply(kindError, func(w *writer) {
		w.failure(&Error{SQLCode: sqlcodeConnection, SQLState: sqlstateConnectionFailure, Message: "a malformed message"})
	}))

	c, err := Open(context.Background(), &endingStream{Reader: &replies, failAfter: 1}, "ANN", Trust{}, noOfferConfig())
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.Query(context.Background(), "VALUES 1")
	if failure, ok := errors.AsType[*Error](err); !ok || failure.Message != "a malformed message" || !c.IsLost() {
		t.Errorf("the pipelined requests gave %v", err)
	}

	_, after := c.Query(context.Background(), "VALUES 2")
	if !errors.Is(after, err) && asError(after).Message != "a malformed message" {
		t.Errorf("a request after the Error gave %v", after)
	}

	ready := bytes.NewReader(replies.Bytes()[:0])
	_, err = Open(context.Background(), &endingStream{Reader: ready}, "ANN", Trust{}, noOfferConfig())
	assertState(t, err, sqlstateConnectionFailure)
}

// noOfferConfig is a configuration asking for no capability.
func noOfferConfig() *Config {
	offer := NoOffer()

	return &Config{Offer: &offer}
}

// TestRefusedInTheClear reads a TLS-only server's refusal of a client in
// the clear.
//
// Verifies: [PROTOCOL A refusal before Hello] a server that takes TCP over
// TLS alone writes one Error to a client in the clear and ends the
// connection as every connection ends; the client reads the Error before
// the end and gives it, its Hello in flight [PROTOCOL The end of a
// connection].
func TestRefusedInTheClear(t *testing.T) {
	t.Parallel()

	s := localSettings(listen(t, func(f *fake) {
		f.reply(kindError, func(w *writer) {
			w.failure(&Error{SQLCode: sqlcodeConnection, SQLState: sqlstateConnectionRejected, Message: "TLS alone"})
		})
	}))
	s.TLSMode = TLSDisable

	_, err := s.Connect(context.Background())
	if assertState(t, err, sqlstateConnectionRejected); err != nil && asError(err).Message != "TLS alone" {
		t.Errorf("the refusal gave %v", err)
	}
}
