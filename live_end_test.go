package turborel

import (
	"errors"
	"io"
	"strings"
	"testing"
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
