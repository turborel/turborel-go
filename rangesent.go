package turborel

// A connection a node of a cluster sends on to the node that writes its
// range [CLIENT Several servers] *(extension)*, Turborel's RULES.md D3610:
// the node refuses it with SQLSTATE 08T03, the address of the writer the
// Error's detail, a host and a port, an IPv6 address in brackets. It is
// connected to next, at once, as far as three times in a row.

import (
	"context"
	"crypto/tls"
	"strconv"
	"strings"
)

// The SQLSTATEs of a cluster's ranges.
const (
	// sqlstateRangeElsewhere sends a connection on to the node that
	// writes its range, named by the Error's detail.
	sqlstateRangeElsewhere = "08T03"
	// sqlstateRangeNotAsked refuses a Hello that did not ask for range,
	// of a range that keeps bounds: not made again in a later round.
	sqlstateRangeNotAsked = "08T04"
)

// sends is the most times one host's connection is sent on to another
// node.
const sends = 3

// sentOn gives the host failure sends the connection on to, if it is a
// refusal of SQLSTATE 08T03 naming one: by its SQLSTATE alone.
func sentOn(failure *Error) (Host, bool) {
	if failure.SQLState != sqlstateRangeElsewhere || failure.Diagnostics == nil {
		return Host{}, false
	}

	return hostOfAddress(failure.Diagnostics.Detail)
}

// hostOfAddress gives the host of address, a name or an address and a
// port, an IPv6 address in brackets, if it is one.
func hostOfAddress(address string) (Host, bool) {
	cut := strings.LastIndexByte(address, ':')
	if cut < 0 {
		return Host{}, false
	}

	port, err := strconv.ParseUint(address[cut+1:], decimalRadix, 16)
	if err != nil {
		return Host{}, false
	}

	name := address[:cut]
	if bare, ok := strings.CutPrefix(name, "["); ok {
		if inner, ok := strings.CutSuffix(bare, "]"); ok {
			name = inner
		}
	}

	if name == "" {
		return Host{}, false
	}

	return Host{Name: name, Port: uint16(port)}, true
}

// followed connects to the node failure sends the connection on to, and
// to the node that one sends it on to, as far as sends times; else the
// last failure. The node is reached as a host of the settings is, TLS
// verifying the certificate for its name.
func (s *Settings) followed(ctx context.Context, failure *Error, config *tls.Config, refused *goneSet) (*Conn, *Error) {
	for range sends {
		host, ok := sentOn(failure)
		if !ok {
			return nil, failure
		}

		for _, t := range s.targets(ctx, host, config) {
			c, next := s.try(ctx, host, t, refused)
			if c != nil {
				return c, nil
			}

			failure = next
		}
	}

	return nil, failure
}

// readRange reads range, if set, into into: a whole number from 1, else
// refused, SQLSTATE 08001.
func readRange(o Options, into *uint64) error {
	text, ok := o.Get(OptionRange)
	if !ok {
		return nil
	}

	n, err := strconv.ParseUint(strings.TrimSpace(text), decimalRadix, 64)
	if err != nil || n == 0 {
		return invalid(OptionRange + " is " + text + ", not a range, a whole number from 1")
	}

	*into = n

	return nil
}
