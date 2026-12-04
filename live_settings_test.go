package turborel

import (
	"context"
	"crypto/tls"
	"net"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/turborel/turborel-go/internal/testserver"
)

// liveSettings are the settings of a URI to the live server, its query
// query, as the owner proved by password.
func liveSettings(t *testing.T, hosts, query string) *Settings {
	t.Helper()

	s := liveServer(t)
	if hosts == "" {
		hosts = s.Address
	}

	uri := URIScheme + testserver.Owner + ":" + url.PathEscape(testserver.OwnerPassword) + "@" + hosts + "/?tls_roots=" +
		url.QueryEscape(s.Files.CA) + "&server_name=localhost"
	if query != "" {
		uri += "&" + query
	}

	settings, err := ResolveIn(mustURI(t, uri), environment())
	if err != nil {
		t.Fatal(err)
	}

	return settings
}

// connectSettings connects by settings, failing the test if it fails.
func connectSettings(t *testing.T, s *Settings) *Conn {
	t.Helper()

	c, err := s.Connect(context.Background())
	if err != nil {
		t.Fatalf("connecting by %v: %v", s, err)
	}

	t.Cleanup(func() { _ = c.Close() })

	return c
}

// TestLiveSettingsTLS connects by settings over TLS, by SCRAM.
//
// Verifies: [CLIENT Connecting by settings] settings connect as a
// target's connection does, a password proved by SCRAM over TLS checked
// against server_name; application_name is sent as the connection
// attribute application [CLIENT Where settings come from]; every
// connection the settings make shares one key cache, the second skipping
// the derivation [CLIENT The SCRAM key cache]; the role a session sees is
// read-write of a server alone [CLIENT Several servers].
func TestLiveSettingsTLS(t *testing.T) {
	t.Parallel()

	settings := liveSettings(t, "", "tls_mode=verify-full&application_name=go%20settings")

	var c *Conn
	for range 2 {
		c = connectSettings(t, settings)
	}

	rows := mustQuery(t, c, "SELECT ATTRIBUTE_VALUE FROM INFORMATION_SCHEMA.CONNECTION_ATTRIBUTES "+
		"WHERE ATTRIBUTE_NAME = 'application'")
	if !slices.ContainsFunc(rows, func(r Row) bool { return r[0] == Char("go settings") }) {
		t.Errorf("attributes %v", rows)
	}

	if hits, misses := settings.KeyCache.Lookups(); hits != 1 || misses != 1 || c.Authorization() != testserver.Owner {
		t.Errorf("hits %d, misses %d, as %s", hits, misses, c.Authorization())
	}

	if role, err := c.Role(context.Background()); err != nil || role != RoleReadWrite {
		t.Errorf("role %v, %v", role, err)
	}
}

// TestLiveSettingsModes connects in each TLS mode.
//
// Verifies: [CLIENT TLS by mode] require takes any certificate;
// verify-ca checks it against the authorities trusted, not its name,
// refusing one of an authority not trusted whatever its name;
// verify-full checks its name too, server_name's; disable is plain TCP,
// where a password is refused before it is sent (SQLSTATE 28000) and
// trust is taken; channel binding disable and require each connect over
// TLS by SCRAM, and require refuses a connection that cannot bind
// (SQLSTATE 28000).
func TestLiveSettingsModes(t *testing.T) {
	t.Parallel()

	for _, query := range []string{
		"tls_mode=require", "tls_mode=verify-ca&server_name=wrong.example", "tls_mode=verify-full&channel_binding=require",
		"tls_mode=verify-full&channel_binding=disable",
	} {
		if c := connectSettings(t, liveSettings(t, "", query)); c.Authorization() != testserver.Owner {
			t.Errorf("%s: as %s", query, c.Authorization())
		}
	}

	misnamed := liveSettings(t, "", "tls_mode=verify-full&server_name=wrong.example")
	if _, err := misnamed.Connect(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "trust the authority that signed it by tls_roots") {
		t.Errorf("verify-full of a certificate of another name gave %v", err)
	}

	untrusted := liveSettings(t, "", "tls_mode=verify-ca&server_name=wrong.example")
	untrusted.TLS.Roots = writePEM(t, "other.pem", testCertificatePEM(t))

	if _, err := untrusted.Connect(context.Background()); err == nil {
		t.Error("verify-ca took a certificate of an authority not trusted")
	}

	_, err := liveSettings(t, "", "tls_mode=disable").Connect(context.Background())
	assertState(t, err, sqlstateInvalidAuthorization)

	trusted := liveSettings(t, "", "tls_mode=disable")
	trusted.HasPassword, trusted.Passfile = false, ""

	if c := connectSettings(t, trusted); c.target == nil || !c.target.IsPlainTCP() {
		t.Errorf("disable connected over %v", c.target)
	}

	trusted.ChannelBinding, trusted.HasChannelBinding = BindingRequire, true

	_, err = trusted.Connect(context.Background())
	assertState(t, err, sqlstateInvalidAuthorization)
}

// TestLiveSettingsLocalAndCertificate connects over the local socket and
// by a client certificate.
//
// Verifies: [CLIENT TLS by mode] a host that is a path is the server's
// Unix socket, over which no TLS is used whatever the mode, so settings
// of it alone connect under verify-full, the default, with no authority
// trusted; with no
// password and a client certificate named, the certificate proves the
// user [CLIENT Connecting by settings].
func TestLiveSettingsLocalAndCertificate(t *testing.T) {
	t.Parallel()

	s := liveServer(t)

	if s.Socket != "" {
		// verify-full, the default, with no authority trusted: a socket
		// uses no TLS, so it needs none.
		local := liveSettings(t, url.PathEscape(s.Socket), "")
		local.TLS.Roots = ""

		if c := connectSettings(t, local); c.target == nil || c.target.IsTLS() || c.target.IsPlainTCP() {
			t.Errorf("the socket connected over %v", c.target)
		}
	}

	presenting := liveSettings(t, "", "tls_mode=verify-full&tls_certificate="+url.QueryEscape(s.Files.ClientCert)+
		"&tls_key="+url.QueryEscape(s.Files.ClientKey))
	presenting.HasPassword, presenting.Passfile = false, ""

	if c := connectSettings(t, presenting); c.Authorization() != testserver.Owner {
		t.Errorf("the certificate logged in as %s", c.Authorization())
	}
}

// TestLiveSettingsHosts connects to the first of several servers kept.
//
// Verifies: [CLIENT Several servers] hosts are tried in order, one
// unreachable passed for the next, each address a name resolves to
// tried; read-write takes a server alone; read-only passes it, and with
// none kept the failure names each address and why (SQLSTATE 08001);
// load_balance random tries them in a random order.
func TestLiveSettingsHosts(t *testing.T) {
	t.Parallel()

	s := liveServer(t)
	_, port, _ := net.SplitHostPort(s.Address)
	closed := "127.0.0.1:" + strconv.Itoa(int(closedPort(t)))
	hosts := closed + ",localhost:" + port

	connectSettings(t, liveSettings(t, hosts, "tls_mode=require&target=read-write"))
	connectSettings(t, liveSettings(t, s.Address+","+s.Address, "tls_mode=require&load_balance=random"))

	_, err := liveSettings(t, hosts, "tls_mode=require&target=read-only").Connect(context.Background())
	assertUnable(t, "read-only of a server alone", err)

	if err == nil || !strings.Contains(err.Error(), closed) || !strings.Contains(err.Error(), "localhost (") {
		t.Errorf("none kept: %v", err)
	}
}

// TestLiveTLSOffer connects offering a TLS version and key exchange.
//
// Verifies: [CLIENT Versions and key exchange] a connection by settings
// takes TLS 1.3 alone by default, agreeing its keys by the hybrid
// X25519MLKEM768 the server takes; one told tls_least_version 1.2 and the
// group X25519 alone agrees by X25519, over TLS 1.3 still, as the server
// takes it [CLIENT Connecting].
func TestLiveTLSOffer(t *testing.T) {
	t.Parallel()

	for query, group := range map[string]tls.CurveID{
		"tls_mode=verify-full": tls.X25519MLKEM768,
		"tls_mode=verify-full&tls_least_version=1.2&tls_key_exchange=x25519": tls.X25519,
	} {
		c := connectSettings(t, liveSettings(t, "", query))

		secured, ok := c.stream.(*tls.Conn)
		if !ok || secured.ConnectionState().CurveID != group || secured.ConnectionState().Version != tls.VersionTLS13 {
			t.Errorf("%s secured the connection otherwise", query)
		}
	}
}

// TestLiveIdentityHeldInMemory presents a certificate held in memory.
//
// Verifies: [CLIENT A certificate held in memory] a certificate chain and
// key read into memory, presented by settings in place of tls_certificate
// and tls_key, prove the user by certificate; replaced by one no
// authority of the server's issued, the connection made after is refused
// [CLIENT Connecting].
func TestLiveIdentityHeldInMemory(t *testing.T) {
	t.Parallel()

	s := liveServer(t)

	chain, err := os.ReadFile(s.Files.ClientCert)
	if err != nil {
		t.Fatal(err)
	}

	key, err := os.ReadFile(s.Files.ClientKey)
	if err != nil {
		t.Fatal(err)
	}

	identity, err := IdentityFromPEM(chain, key)
	clear(key)

	if err != nil {
		t.Fatal(err)
	}

	held := liveSettings(t, "", "tls_mode=verify-full")
	held.HasPassword, held.Passfile, held.TLS.Identity = false, "", identity

	if c := connectSettings(t, held); c.Authorization() != testserver.Owner {
		t.Errorf("the certificate held in memory logged in as %s", c.Authorization())
	}

	cert, otherKey := selfSigned(t, "ann")

	if held.TLS.Identity, err = IdentityFromDER([][]byte{cert}, otherKey); err != nil {
		t.Fatal(err)
	}

	if c, err := held.Connect(context.Background()); err == nil {
		_ = c.Close()

		t.Error("a certificate no authority issued was taken")
	}
}
