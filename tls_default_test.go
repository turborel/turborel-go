package turborel

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

// errNoGroupInCommon is a handshake's failure that has no advice.
var errNoGroupInCommon = errors.New("no group in common")

// TestTLSDefaults resolves settings that name no TLS.
//
// Verifies: [CLIENT Where settings come from] tls_mode is verify-full
// unless the settings name another, as TLSMode's zero value is;
// TURBOREL_TLS_ROOTS gives tls_roots; channel_binding named by none is
// require for SCRAM over TLS that verify-ca or verify-full verifies, and
// prefer elsewhere, one named taken over either.
func TestTLSDefaults(t *testing.T) {
	t.Parallel()

	byDefault, err := ResolveIn(optionsOf(t, OptionUser, "ann"), environment("TURBOREL_TLS_ROOTS", "ca.pem"))
	if err != nil {
		t.Fatal(err)
	}

	if byDefault.TLSMode != TLSVerifyFull || (&Settings{}).TLSMode != TLSVerifyFull || byDefault.TLS.Roots != "ca.pem" ||
		byDefault.HasChannelBinding {
		t.Errorf("settings %+v", byDefault)
	}

	binding := func(binds, overTLS bool, options ...string) ChannelBinding {
		s, err := ResolveIn(optionsOf(t, append([]string{OptionUser, "ann"}, options...)...), environment())
		if err != nil {
			t.Fatal(err)
		}

		return s.BindingFor(binds, overTLS)
	}

	cases := []struct {
		binds, overTLS bool
		options        []string
		want           ChannelBinding
	}{
		{true, true, nil, BindingRequire},
		{true, true, []string{OptionTLSMode, "verify-ca"}, BindingRequire},
		{false, true, nil, BindingPrefer},
		{true, false, nil, BindingPrefer},
		{true, true, []string{OptionTLSMode, "require"}, BindingPrefer},
		{true, true, []string{OptionTLSMode, "require", OptionChannelBinding, "require"}, BindingRequire},
		{true, true, []string{OptionChannelBinding, "disable"}, BindingDisable},
	}
	for _, c := range cases {
		if got := binding(c.binds, c.overTLS, c.options...); got != c.want {
			t.Errorf("binds %t, over TLS %t, %v: %v, want %v", c.binds, c.overTLS, c.options, got, c.want)
		}
	}
}

// TestLocalNeedsNoAuthority connects to a local socket alone under the
// default.
//
// Verifies: [CLIENT TLS by mode] a Unix socket or a named pipe uses no
// TLS whatever the mode, so settings of such alone trust no authority
// under verify-full: the connection is tried, and fails as the socket is
// not there.
func TestLocalNeedsNoAuthority(t *testing.T) {
	t.Parallel()

	s := &Settings{User: "u", Hosts: []Host{{Path: filepath.Join(t.TempDir(), "none.sock")}}, KeyCache: NewKeyCache()}

	_, err := s.Connect(context.Background())
	if err == nil || strings.Contains(err.Error(), "no certificate authority") {
		t.Errorf("a socket alone gave %v", err)
	}
}

// TestHandshakeAdvice says what to do of a handshake that failed.
//
// Verifies: [CLIENT TLS by mode] a certificate that does not verify is
// trusted by tls_roots, or a weaker mode chosen knowingly; a server
// answering with no TLS, or ending the handshake unanswered, is reached
// over plain TCP by disable or prefer, chosen knowingly; another failure
// has no advice.
func TestHandshakeAdvice(t *testing.T) {
	t.Parallel()

	for _, err := range []error{
		&tls.CertificateVerificationError{Err: x509.UnknownAuthorityError{}}, x509.UnknownAuthorityError{},
		x509.CertificateInvalidError{},
	} {
		if !strings.Contains(advice(err), "trust the authority that signed it by tls_roots") {
			t.Errorf("%T: %q", err, advice(err))
		}
	}

	for _, err := range []error{tls.RecordHeaderError{}, io.EOF, io.ErrUnexpectedEOF} {
		if !strings.Contains(advice(err), "offers no TLS here") {
			t.Errorf("%T: %q", err, advice(err))
		}
	}

	if got := advice(errNoGroupInCommon); got != "" {
		t.Errorf("another failure: %q", got)
	}
}
