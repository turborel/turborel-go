package turborel

import (
	"bytes"
	"context"
	"strconv"
	"sync/atomic"
	"testing"
)

// encodedString is s as the protocol writes a string.
func encodedString(s string) []byte {
	var w writer

	w.str(s)

	return w.buf
}

// sendingOn refuses a login with SQLSTATE 08T03, its detail address.
func sendingOn(address string) func(f *fake) {
	return func(f *fake) {
		f.expect(kindHello)
		f.reply(kindError, func(w *writer) {
			w.failure(&Error{
				SQLCode: sqlcodeConnection, SQLState: sqlstateRangeElsewhere, Message: "sent on",
				Diagnostics: &Diagnostics{Detail: address},
			})
		})
	}
}

// TestRangeAsked asks for range in every Hello, and names the range the
// settings name.
//
// Verifies: [PROTOCOL Capabilities] every Hello asks for the capability
// range, whether or not the settings name a range; [CLIENT Where settings
// come from] the setting range, a whole number from 1, given too by
// TURBOREL_RANGE, is sent as Hello's attribute range, in place of any
// attribute of that name, and anything else is refused, SQLSTATE 08001
// (Turborel's RULES.md D3610, D3619).
func TestRangeAsked(t *testing.T) {
	t.Parallel()

	hellos := make(chan []byte, 2)
	hello := func(f *fake) {
		hellos <- f.expect(kindHello)
		f.ready()
	}

	for _, r := range []uint64{0, 3} {
		s := localSettings(listen(t, func(f *fake) { hello(f) }))
		s.TLSMode, s.Range = TLSDisable, r

		c, err := s.Connect(context.Background())
		if err != nil {
			t.Fatal(err)
		}

		_ = c.Close()

		body := <-hellos
		names := bytes.Count(body, encodedString(AttributeRange))

		if r == 0 && names != 1 || r == 3 && (names != 2 || !bytes.Contains(body, encodedString("3"))) {
			t.Errorf("range %d: Hello %x", r, body)
		}
	}

	o := DefaultOffer().WithAttribute(AttributeRange, "9").WithRange(4).WithRange(5)
	if len(o.Attributes) != 1 || o.Attributes[0].Value != "5" || len(o.Capabilities) != len(DefaultOffer().Capabilities) {
		t.Errorf("offer %+v", o)
	}

	for _, text := range []string{"0", "-1", "x", ""} {
		_, err := ResolveIn(optionsOf(t, OptionUser, "ann", OptionRange, text), environment())
		assertState(t, err, sqlstateUnableToConnect)
	}

	s, err := ResolveIn(optionsOf(t, OptionUser, "ann"), environment("TURBOREL_RANGE", "7"))
	if err != nil || s.Range != 7 {
		t.Errorf("TURBOREL_RANGE gave %v, %v", s, err)
	}
}

// TestRangeSentOn follows a refusal that sends the connection on.
//
// Verifies: [CLIENT Several servers] a refusal of SQLSTATE 08T03 whose
// detail is a host and a port, an IPv6 address in brackets, is connected
// to next, at once, with the same settings, as far as three times in a
// row; an 08T03 of no detail, an address of no port or an empty host, or
// a fourth, is a refusal like any other; decided by SQLSTATE alone
// (Turborel's RULES.md D3610).
func TestRangeSentOn(t *testing.T) {
	t.Parallel()

	writer := listen(t, greeted(nil))
	s := localSettings(listen(t, sendingOn("127.0.0.1:"+strconv.Itoa(int(writer)))))
	s.TLSMode = TLSDisable

	c, err := s.Connect(context.Background())
	if err != nil {
		t.Fatalf("sent on: %v", err)
	}

	_ = c.Close()

	var fifth atomic.Bool

	next := listen(t, func(*fake) { fifth.Store(true) })
	for range 4 {
		next = listen(t, sendingOn("127.0.0.1:"+strconv.Itoa(int(next))))
	}

	chain := localSettings(next)
	chain.TLSMode = TLSDisable

	_, err = chain.Connect(context.Background())
	if assertState(t, err, sqlstateRangeElsewhere); fifth.Load() {
		t.Error("a fourth 08T03 was followed")
	}

	for address, want := range map[string]Host{
		"w1:7422": {Name: "w1", Port: 7422}, "[::1]:7500": {Name: "::1", Port: 7500},
		"w1": {}, ":7422": {}, "w1:x": {}, "[]:1": {},
	} {
		got, ok := hostOfAddress(address)
		if got != want || ok != (want.Name != "") {
			t.Errorf("%q gave %v, %v", address, got, ok)
		}
	}

	for _, failure := range []*Error{
		{SQLState: sqlstateRangeElsewhere},
		{SQLState: sqlstateRangeElsewhere, Diagnostics: &Diagnostics{}},
		{SQLState: sqlstateConnectionRejected, Diagnostics: &Diagnostics{Detail: "w1:7422"}},
	} {
		if _, ok := sentOn(failure); ok {
			t.Errorf("%v sent the connection on", failure)
		}
	}
}

// TestRangeNotAsked passes a server refusing as range was not asked, and
// never tries it again in a later round.
//
// Verifies: [CLIENT Several servers] SQLSTATE 08T04 is given as the server
// told it, passed for the next host, and never made again in a later
// round of the same connect.
func TestRangeNotAsked(t *testing.T) {
	t.Parallel()

	var made atomic.Int32

	notAsked := listen(t, func(f *fake) {
		made.Add(1)
		rejected(sqlstateRangeNotAsked)(f)
	}, func(f *fake) {
		made.Add(1)
		greeted(nil)(f)
	})
	reopened, _ := reopening(t, 1)
	s := localSettings(notAsked, reopened)
	s.TLSMode = TLSDisable

	c, err := s.Connect(context.Background())
	if err != nil || made.Load() != 1 {
		t.Fatalf("after %d tries of the server refusing 08T04: %v", made.Load(), err)
	}

	_ = c.Close()

	alone := localSettings(listen(t, rejected(sqlstateRangeNotAsked)))
	alone.TLSMode = TLSDisable

	_, err = alone.Connect(context.Background())
	assertState(t, err, sqlstateRangeNotAsked)
}
