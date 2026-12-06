package turborel

import (
	"context"
	"testing"
)

// TestLiveRange connects with and without a range named.
//
// Verifies: [CLIENT Where settings come from] settings that name a range
// send it as the connection opens, and a server that is no node of a
// cluster refuses it with SQLSTATE 08004; [PROTOCOL Capabilities] with no
// range named, every Hello asks for range, which such a server takes,
// the connection made (Turborel's RULES.md D3610, D3619).
func TestLiveRange(t *testing.T) {
	t.Parallel()

	_, err := liveSettings(t, "", "range=1").Connect(context.Background())
	assertState(t, err, sqlstateConnectionRejected)

	if c := connectSettings(t, liveSettings(t, "", "")); c.Authorization() == "" {
		t.Error("no session")
	}
}
