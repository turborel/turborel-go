package turborel

import (
	"context"
	"strings"
	"testing"

	"github.com/turborel/turborel-go/internal/testserver"
)

// TestLiveTLSDefault connects by settings that name no TLS mode.
//
// Verifies: [CLIENT TLS by mode] verify-full is the default: with the
// server's authority trusted by tls_roots it connects, SCRAM's channel
// bound as required; with none trusted it is refused before connecting,
// saying to name tls_roots or a weaker mode knowingly; a server offering
// no TLS is refused, saying to offer it or connect over plain TCP
// knowingly [CLIENT Where settings come from].
func TestLiveTLSDefault(t *testing.T) {
	t.Parallel()

	spec, _ := testserver.Spec()

	verified := liveSettings(t, "", "")
	if verified.TLSMode != TLSVerifyFull || verified.BindingFor(true, true) != BindingRequire {
		t.Fatalf("settings %v", verified)
	}

	if c := connectSettings(t, verified); c.Authorization() != testserver.Owner {
		t.Errorf("as %s", c.Authorization())
	}

	untrusted := liveSettings(t, "", "")
	untrusted.TLS.Roots = ""

	if _, err := untrusted.Connect(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "no certificate authority is trusted, and tls_mode verify-full") {
		t.Errorf("no authority trusted gave %v", err)
	}

	plain, err := testserver.Another(spec, "SERVER.TLS=OFF")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = plain.Stop() })

	if _, err := liveSettings(t, plain.Address, "").Connect(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "the server offers no TLS here") {
		t.Errorf("a server offering no TLS gave %v", err)
	}
}
