package turborel

// Connecting as Settings say, to one of several servers [CLIENT Several
// servers]: each host tried in the order given, or in an order chosen at
// random for each connection under LoadBalanceRandom, and each address a
// host's name resolves to in turn, every step within the connect timeout.
// A server reached, logged in to and of the role the settings ask is
// kept; another is left and the next tried. No server kept, the failure
// says why each was not.

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The generator that orders hosts at random: Knuth's MMIX linear
// congruential generator, as turborel-client's, the high bits of its
// state taken for each draw.
const (
	shuffleMultiplier uint64 = 6364136223846793005
	shuffleIncrement  uint64 = 1442695040888963407
	shuffleDrawShift         = 33
)

// shuffleSeed is a seed of the system's randomness.
func shuffleSeed() uint64 {
	var b [8]byte

	_, _ = rand.Read(b[:]) // crypto/rand's Read never fails.

	return binary.LittleEndian.Uint64(b[:])
}

// shuffle orders items as drawn from seed (Fisher and Yates, as
// Durstenfeld gives it): each order as likely, for a seed drawn at
// random.
func shuffle[T any](items []T, seed uint64) {
	state := seed

	for i := len(items) - 1; i >= 1; i-- {
		state = state*shuffleMultiplier + shuffleIncrement
		drawn := (state >> shuffleDrawShift) % len64(i+1)
		items[i], items[drawn] = items[drawn], items[i]
	}
}

// tried is why the server at an address was not kept.
type tried struct {
	at      string
	failure *Error
}

// Connect connects to the first server, of the hosts in the order the
// settings say, that can be reached, logs the user in and is of the role
// asked. It fails with a server's refusal not to be retried, SQLSTATE
// 08T01, as it told it, no host after it tried. Else, the round of the
// hosts made again while one refuses as its database is opened again or
// awaits its group's state, 08T02, and the connect timeout allows, with the one server's failure,
// if there was one; else with SQLSTATE 08001, saying why each was not
// kept, of the last one's SQLSTATE where that was a refusal of the user
// (class 28); or with SQLSTATE 28000 before any connection, for a channel
// binding required by a mechanism that binds none.
func (s *Settings) Connect(ctx context.Context) (*Conn, error) {
	// application_name is a connection attribute's value, refused past
	// its bounds before any connection.
	if len(s.ApplicationName) > maxAttributeValue {
		return nil, invalid(fmt.Sprintf("application_name is %d bytes, past an attribute value's %d",
			len(s.ApplicationName), maxAttributeValue))
	}

	began := time.Now()
	// The hosts that refused as one not to be made again in a later round
	// of this connect, 08T04.
	refused := newGoneSet()

	var wait time.Duration

	for {
		round := time.Now()

		c, all, err := s.round(ctx, refused)
		if c != nil || err != nil {
			return c, err
		}

		wait = pause(wait, time.Since(round))
		if !again(all, time.Since(began), wait, s.ConnectTimeout) {
			return nil, noneKept(all)
		}

		select {
		case <-ctx.Done():
			return nil, noneKept(all)
		case <-time.After(wait):
		}
	}
}

// round tries each host once, in the order the settings say: a
// connection kept, or why each was not; or a refusal not to be retried,
// or a failure of the settings' TLS.
func (s *Settings) round(ctx context.Context, refused *goneSet) (*Conn, []tried, error) {
	hosts := append([]Host(nil), s.Hosts...)
	if s.LoadBalance == LoadBalanceRandom {
		shuffle(hosts, shuffleSeed())
	}

	config, err := s.tlsConfigOf(hosts)
	if err != nil {
		return nil, nil, err
	}

	var all []tried

	for _, host := range hosts {
		for _, t := range s.targets(ctx, host, config) {
			c, failure := s.try(ctx, host, t, refused)
			if c == nil {
				c, failure = s.followed(ctx, failure, config, refused)
			}

			if c != nil {
				return c, nil, nil
			}

			if failure.SQLState == sqlstateNotRetried {
				return nil, nil, failure
			}

			all = append(all, tried{at: t.at, failure: failure})
		}
	}

	return nil, all, nil
}

// try connects to host at t: a connection, or why there is none. A server
// found gone, TBS01 or TBR04, is passed, its failure given, and never
// tried again, nor one whose connection said so after.
func (s *Settings) try(ctx context.Context, host Host, t hostTarget, refused *goneSet) (*Conn, *Error) {
	if t.failure != nil {
		return nil, t.failure
	}

	if failure, ok := s.gone.of(t.at); ok {
		return nil, failure
	}

	if failure, ok := refused.of(t.at); ok {
		return nil, failure
	}

	c, err := s.attempt(ctx, host, t.target)
	if err == nil {
		c.onGone = func(failure *Error) { s.gone.add(t.at, failure) }

		return c, nil
	}

	failure := asError(err)
	if isGone(failure) {
		s.gone.add(t.at, failure)
	}

	if failure.SQLState == sqlstateRangeNotAsked {
		refused.add(t.at, failure)
	}

	return nil, failure
}

// asError gives err as the driver's failure.
func asError(err error) *Error {
	if failure, ok := errors.AsType[*Error](err); ok {
		return failure
	}

	return &Error{SQLCode: sqlcodeConnection, SQLState: sqlstateConnectionFailure, Message: err.Error(), cause: err}
}

// noneKept is the failure of a connection none of all gave.
func noneKept(all []tried) *Error {
	if len(all) == 1 {
		return all[0].failure
	}

	state := sqlstateUnableToConnect
	if len(all) > 0 && strings.HasPrefix(all[len(all)-1].failure.SQLState, classAuthorization) {
		state = sqlstateInvalidAuthorization
	}

	reasons := make([]string, len(all))
	for i, t := range all {
		reasons[i] = t.at + ": " + t.failure.Message
	}

	message := "no server is named"
	if len(reasons) > 0 {
		message = "no server was kept: " + strings.Join(reasons, "; ")
	}

	return &Error{SQLCode: sqlcodeConnection, SQLState: state, Message: message}
}

// hostTarget is a target of a host, named; or why there is none.
type hostTarget struct {
	at      string
	target  Target
	failure *Error
}

// targets gives the targets of host, each named: its local socket, or
// each address its name resolves to, over TLS as config says, the
// server's certificate of the server name the settings give, else the
// host's.
func (s *Settings) targets(ctx context.Context, host Host, config *tls.Config) []hostTarget {
	if host.Path != "" {
		return []hostTarget{{at: host.Path, target: Local(host.Path)}}
	}

	port := strconv.Itoa(int(host.Port))

	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host.Name)
	if err != nil {
		return []hostTarget{{at: host.Name + ":" + port, failure: ioFailed("resolve the name", err)}}
	}

	server := host.Name
	if s.TLS.ServerName != "" {
		server = s.TLS.ServerName
	}

	targets := make([]hostTarget, len(ips))

	for i, ip := range ips {
		address := net.JoinHostPort(ip.String(), port)

		target := TCP(address)
		if config != nil {
			target = TLS(address, server, config)
		}

		targets[i] = hostTarget{at: host.Name + " (" + address + ")", target: target}
	}

	return targets
}

// attempt connects to host over target, logged in and of the role asked;
// under TLSPrefer, over plain TCP if TLS cannot be begun.
func (s *Settings) attempt(ctx context.Context, host Host, target Target) (*Conn, error) {
	opened, channel, used, err := s.open(ctx, target)
	if err != nil {
		return nil, err
	}

	mechanism, err := s.proof(host, used)
	if err != nil {
		_ = opened.Close() // The proof's failure is the one given.

		return nil, err
	}

	if used.IsPlainTCP() {
		if err := inTheClear(mechanism); err != nil {
			_ = opened.Close() // The mechanism's refusal is the one given.

			return nil, err
		}
	}

	offer := DefaultOffer()
	if s.ApplicationName != "" {
		offer = offer.WithAttribute(AttributeApplication, s.ApplicationName)
	}

	offer.Database, offer.Role = s.Database, s.Role
	if s.Range != 0 {
		offer = offer.WithRange(s.Range)
	}

	config := &Config{Timeouts: Timeouts{Connect: s.ConnectTimeout}, Offer: &offer}

	c, err := connectOpened(ctx, used, opened, channel, login{user: s.User, mechanism: mechanism, config: config})
	if err != nil {
		return nil, err
	}

	if err := s.ofRole(ctx, c); err != nil {
		_ = c.closeWithin(ctx) // A server not of the role asked is left.

		return nil, err
	}

	return c, nil
}

// open reaches target within the connect timeout: under TLSPrefer, a
// server reached whose TLS handshake fails is connected to again over
// plain TCP. It gives the stream, its TLS channel, and the target used.
func (s *Settings) open(ctx context.Context, target Target) (stream, *TLSChannel, Target, error) {
	if s.TLSMode != TLSPrefer || !target.IsTLS() {
		opened, channel, err := target.open(ctx, s.ConnectTimeout)

		return opened, channel, target, err
	}

	c, err := dialTCP(ctx, target.address, s.ConnectTimeout)
	if err != nil {
		return nil, nil, target, err
	}

	_ = c.SetDeadline(deadlineOf(s.ConnectTimeout)) // A TCP connection takes a deadline; the handshake is bounded by it.

	secured, err := secure(ctx, c, tlsServer{name: target.serverName, config: target.config})
	if err == nil {
		channel := channelOfState(secured.ConnectionState())

		return secured, &channel, target, nil
	}

	plain := TCP(target.address)
	opened, channel, err := plain.open(ctx, s.ConnectTimeout)

	return opened, channel, plain, err
}

// proof gives what proves the user at host over target: SCRAM of the
// password, if there is one; else the certificate named; else trust.
func (s *Settings) proof(host Host, target Target) (Mechanism, error) {
	var (
		mechanism Mechanism = Trust{}
		binds     bool
	)

	if password, ok := s.PasswordFor(host); ok {
		binding := s.BindingFor(true, target.IsTLS())
		mechanism, binds = NewScram(password).WithChannelBinding(binding).WithCache(s.KeyCache), true
	} else if s.TLS.Certificate != "" || s.TLS.Identity != nil {
		mechanism = Certificate{}
	}

	if s.BindingFor(binds, target.IsTLS()) == BindingRequire && (!binds || !target.IsTLS()) {
		return nil, &Error{
			SQLCode: sqlcodeConnection, SQLState: sqlstateInvalidAuthorization,
			Message: "channel binding is required: SCRAM over TLS alone binds one",
		}
	}

	return mechanism, nil
}

// ofRole refuses c if its server is not of the role the settings ask
// (SQLSTATE 08001).
func (s *Settings) ofRole(ctx context.Context, c *Conn) error {
	wanted := RoleReadWrite

	switch s.Target {
	case TargetAny:
		return nil
	case TargetReadOnly:
		wanted = RoleReadOnly
	case TargetReadWrite:
	}

	found, err := c.Role(ctx)
	if err != nil {
		return err
	}

	if found != wanted {
		return invalid("the server is " + found.String() + ", and " + wanted.String() + " is asked")
	}

	return nil
}

// tlsConfigOf is the TLS of hosts: none of local hosts alone, as a local
// socket uses no TLS, so they need no authority trusted, whatever the
// mode.
func (s *Settings) tlsConfigOf(hosts []Host) (*tls.Config, error) {
	// A range named may send the connection on to a node over TCP.
	if s.Range == 0 && !slices.ContainsFunc(hosts, func(h Host) bool { return h.Path == "" }) {
		return nil, nil //nolint:nilnil // No TLS is no configuration and no failure.
	}

	return s.tlsConfig()
}

// trusted is the authorities the settings trust, for a mode that verifies.
// None trusted is refused, saying how to trust one or to choose a weaker
// mode knowingly, as verify-full is the default and a first connection
// meets this [CLIENT TLS by mode].
func (s *Settings) trusted() (*x509.CertPool, error) {
	if s.TLS.Roots == "" && !s.TLS.SystemRoots {
		return nil, broken("no certificate authority is trusted, and tls_mode " + s.TLSMode.String() +
			" verifies the server's certificate: name the PEM file of the authority that signed it by tls_roots, " +
			"or trust the platform's by tls_system_roots, or choose a weaker tls_mode knowingly, as require, " +
			"which encrypts without verifying, or disable, which is plain TCP")
	}

	return Roots(s.TLS.Roots, s.TLS.SystemRoots)
}

// tlsConfig gives the TLS the settings' mode makes: none of TLSDisable.
// Under TLSPrefer and TLSRequire the server's certificate is not checked,
// but the handshake proves it holds its key; under TLSVerifyCA it is
// checked against the authorities trusted, not its name; under
// TLSVerifyFull, both. Each presents the client's certificate if one is
// named.
func (s *Settings) tlsConfig() (*tls.Config, error) {
	config, err := s.TLS.offer()
	if err != nil {
		return nil, err
	}

	switch s.TLSMode {
	case TLSDisable:
		return nil, nil //nolint:nilnil // No TLS is no configuration and no failure.
	case TLSPrefer, TLSRequire:
		// Prefer and require check no certificate, as turborel-client's.
		config.InsecureSkipVerify = true
	case TLSVerifyCA:
		roots, err := s.trusted()
		if err != nil {
			return nil, err
		}

		// verify-ca checks the chain itself, below, not the name.
		config.InsecureSkipVerify = true
		config.VerifyConnection = func(state tls.ConnectionState) error { return verifyChain(state, roots) }
	case TLSVerifyFull:
		roots, err := s.trusted()
		if err != nil {
			return nil, err
		}

		config.RootCAs = roots
	}

	if s.TLS.Identity != nil {
		config.Certificates = []tls.Certificate{s.TLS.Identity.pair}

		return config, nil
	}

	if s.TLS.Certificate != "" {
		if s.TLS.Key == "" {
			return nil, broken("a client certificate is presented with its key, and none is named")
		}

		identity, err := tls.LoadX509KeyPair(s.TLS.Certificate, s.TLS.Key)
		if err != nil {
			return nil, broken("cannot read " + s.TLS.Certificate + ": " + err.Error())
		}

		config.Certificates = []tls.Certificate{identity}
	}

	return config, nil
}

// verifyChain checks the server's certificate against roots, whatever
// name it is of.
func verifyChain(state tls.ConnectionState, roots *x509.CertPool) error {
	if len(state.PeerCertificates) == 0 {
		return errNoCertificate
	}

	intermediates := x509.NewCertPool()
	for _, c := range state.PeerCertificates[1:] {
		intermediates.AddCert(c)
	}

	_, err := state.PeerCertificates[0].Verify(x509.VerifyOptions{Roots: roots, Intermediates: intermediates})

	return err //nolint:wrapcheck // The handshake gives it, as crypto/tls gives its own.
}

// errNoCertificate is a server that presented no certificate.
var errNoCertificate = errors.New("the server presented no certificate")
