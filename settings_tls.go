package turborel

// The TLS version and key exchange a connection by settings offers
// [CLIENT Versions and key exchange]: TLS 1.3 alone unless
// tls_least_version is 1.2, and the groups of tls_key_exchange in their
// order, the names those of the server's SERVER.TLS_KEY_EXCHANGE, written
// in any case. crypto/tls has X25519MLKEM768, X25519, SECP256R1 and
// SECP384R1; a group of the server's it does not offer here, as
// SECP256R1MLKEM768, MLKEM768 or MLKEM1024, is left out of the offer, and
// a list of none it offers is refused.

import (
	"crypto/tls"
	"slices"
	"strings"
)

// The settings of the TLS version and key exchange.
const (
	OptionTLSLeastVersion = "tls_least_version"
	OptionTLSKeyExchange  = "tls_key_exchange"
)

// DefaultKeyExchange is the groups offered by default, in order.
const DefaultKeyExchange = "X25519MLKEM768,X25519,SECP256R1,SECP384R1"

// keyExchangeGroups gives each group's name, as the server names it, and
// crypto/tls's identifier of it, 0 for one crypto/tls is not given here.
func keyExchangeGroups() map[string]tls.CurveID {
	return map[string]tls.CurveID{
		"X25519MLKEM768":    tls.X25519MLKEM768,
		"SECP256R1MLKEM768": 0,
		"MLKEM768":          0,
		"MLKEM1024":         0,
		"X25519":            tls.X25519,
		"SECP256R1":         tls.CurveP256,
		"SECP384R1":         tls.CurveP384,
	}
}

// leastVersionOf gives the TLS version text names: 1.2 or 1.3.
func leastVersionOf(text string) (uint16, error) {
	switch strings.TrimSpace(text) {
	case "1.2":
		return tls.VersionTLS12, nil
	case "1.3":
		return tls.VersionTLS13, nil
	}

	return 0, invalid(OptionTLSLeastVersion + " is " + text + ", not 1.2 or 1.3")
}

// keyExchangeOf gives the groups text names, by commas, in order: each a
// group's name, in any case, none twice, one at least.
func keyExchangeOf(text string) ([]string, error) {
	groups := keyExchangeGroups()

	var names []string

	for name := range strings.SplitSeq(text, ",") {
		name = strings.ToUpper(strings.TrimSpace(name))
		if _, ok := groups[name]; !ok {
			return nil, invalid(OptionTLSKeyExchange + " names " + name + ", no key exchange group")
		}

		if slices.Contains(names, name) {
			return nil, invalid(OptionTLSKeyExchange + " names " + name + " twice")
		}

		names = append(names, name)
	}

	return names, nil
}

// curvesOf gives crypto/tls's identifiers of the groups names, those it
// is given here, in order; it fails if there are none.
func curvesOf(names []string) ([]tls.CurveID, error) {
	groups := keyExchangeGroups()

	var curves []tls.CurveID

	for _, name := range names {
		if id := groups[name]; id != 0 {
			curves = append(curves, id)
		}
	}

	if len(curves) == 0 {
		return nil, invalid("crypto/tls offers none of the key exchange groups " + strings.Join(names, ","))
	}

	return curves, nil
}

// readTLSOffer reads tls_least_version and tls_key_exchange into s, the
// defaults where they are not set.
func (s *Settings) readTLSOffer(o Options) error {
	s.TLS.LeastVersion = tls.VersionTLS13
	if text, ok := o.Get(OptionTLSLeastVersion); ok {
		least, err := leastVersionOf(text)
		if err != nil {
			return err
		}

		s.TLS.LeastVersion = least
	}

	text, ok := o.Get(OptionTLSKeyExchange)
	if !ok {
		text = DefaultKeyExchange
	}

	names, err := keyExchangeOf(text)
	if err != nil {
		return err
	}

	s.TLS.KeyExchange = names

	_, err = curvesOf(names)

	return err
}

// offer gives a TLS configuration of the version and groups f offers.
func (f TLSFiles) offer() (*tls.Config, error) {
	least := f.LeastVersion
	if least == 0 {
		least = tls.VersionTLS13
	}

	names := f.KeyExchange
	if len(names) == 0 {
		names = strings.Split(DefaultKeyExchange, ",")
	}

	curves, err := curvesOf(names)
	if err != nil {
		return nil, err
	}

	return &tls.Config{MinVersion: least, CurvePreferences: curves}, nil
}
