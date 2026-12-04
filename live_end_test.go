package turborel

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/turborel/turborel-go/internal/testserver"
)

// pipelinedQueries is Queries framed, about 48 KiB of them, under the
// 64 KiB a server reads past as it ends a connection, to send behind
// another request.
func pipelinedQueries() []byte {
	const queries = 600

	all := make([]byte, 0, queries*frameHeaderBytes*20)

	for range queries {
		all = append(all, encodeRequest(queryRequest{sql: "VALUES '" + strings.Repeat("x", 64) + "'", ends: true})...)
	}

	return all
}

// TestLiveEndOfConnection ends connections with requests pipelined
// behind the last the server reads.
//
// Verifies: [PROTOCOL The end of a connection] a request that fails the
// connection, requests pipelined behind it, is answered by the server's
// Error, read before the end of the stream, not a reset; a Terminate
// with requests pipelined behind it ends with the end of the stream, no
// reply and no reset [PROTOCOL Errors and notices] [PROTOCOL Terminate
// 'X'].
func TestLiveEndOfConnection(t *testing.T) {
	t.Parallel()

	failing := liveConnect(t, liveTLS(t, 0, false), Trust{}, nil)
	malformed := appendFrameHeader(nil, frameHeader{kind: 0xFF})

	err := failing.sendEncoded(append(malformed, pipelinedQueries()...))
	if err == nil {
		rep, received := failing.receive()
		if said, ok := rep.(errorReply); ok {
			err = said.failure
		} else {
			err = received
		}
	}

	if failure, ok := errors.AsType[*Error](err); !ok || strings.HasPrefix(failure.Message, "cannot ") {
		t.Errorf("a request failing the connection gave %v", err)
	}

	ending := liveConnect(t, liveTLS(t, 0, false), Trust{}, nil)
	if err := ending.sendEncoded(append(encodeRequest(terminateRequest{}), pipelinedQueries()...)); err != nil {
		t.Fatal(err)
	}

	for {
		kind, _, err := readFrame(ending.r, maxBody, false)
		if err != nil {
			if !errors.Is(err, io.EOF) && !strings.Contains(err.Error(), "EOF") {
				t.Errorf("a Terminate ended with %v", err)
			}

			break
		}

		t.Errorf("a Terminate was answered by %c", kind)
	}
}

// TestLiveRefusedInTheClear connects in the clear to a server that takes
// TCP over TLS alone.
//
// Verifies: [PROTOCOL A refusal before Hello] a server of SERVER.TLS
// REQUIRED refuses a client in the clear before Hello with one Error,
// SQLSTATE 08004, which the client reads before the end of the stream
// and gives, not 08006 [PROTOCOL The end of a connection].
func TestLiveRefusedInTheClear(t *testing.T) {
	t.Parallel()

	spec, _ := testserver.Spec()
	liveServer(t)

	required, err := testserver.Another(spec, "SERVER.TLS=REQUIRED")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = required.Stop() })

	_, err = Connect(context.Background(), required.Address, testserver.Owner, Trust{})
	assertState(t, err, sqlstateConnectionRejected)
}
