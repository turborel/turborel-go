package turborel

// A connection's frames [CLIENT What the server tells]: each request
// encoded and sent, compressed once compression is granted, and each
// reply read and decoded, a Notice or a Status before a statement's
// reply taken on the way. A connection failure loses the connection.

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"time"
)

// keptNotices is how many notices are kept with no handler set, the
// last ones, as turborel-client's KEPT_NOTICES.
const keptNotices = 64

// The SQLSTATE classes and the one state that say whether a failure ends
// its connection [PROTOCOL Error 'E'].
const (
	classConnection            = "08"
	classAuthorization         = "28"
	sqlstateConnectionNotExist = "08003"
)

// The status names the server tells [PROTOCOL Status 'T'], gap G2's
// among them.
const (
	StatusAuthorization  = "AUTHORIZATION"
	StatusSchema         = "SCHEMA"
	StatusReadOnly       = "READ_ONLY"
	StatusServerVersion  = "SERVER_VERSION"
	StatusServerReadOnly = "SERVER_READ_ONLY"
	StatusCatalog        = "CATALOG"
	StatusOwner          = "OWNER"
)

// send writes one request, compressed past the threshold once
// compression is granted, within the connection's wait.
func (c *Conn) send(req request) error {
	if c.lost != nil {
		return c.lost
	}

	c.leaveCopy(req)

	return c.sendEncoded(encodeRequest(req))
}

// sendEncoded writes requests already framed, compressed past the
// threshold once compression is granted, within the connection's wait.
func (c *Conn) sendEncoded(frames []byte) error {
	if c.lost != nil {
		return c.lost
	}

	if c.compressing {
		frames = compressFrames(frames, c.compressFrom)
	}

	_ = c.stream.SetDeadline(deadlineOf(c.step)) // A stream that takes no deadline is bounded by its maker.

	if _, err := c.stream.Write(frames); err != nil {
		if said := c.lastWord(); said != nil {
			return c.loseBy(said)
		}

		return c.loseBy(ioFailed(verbSend, err))
	}

	return nil
}

// lastWordWithin bounds the reading of a server's last reply once a write
// failed: the server keeps its side open after it, reading, for a second
// [PROTOCOL The end of a connection].
const lastWordWithin = time.Second

// lastWord reads, once a write failed, what the server sent before it
// closed: its last reply, an Error, read past any reply before it to the
// end of the stream, as the server ends every connection by its last
// reply, then the end, though the client had sent more [PROTOCOL The end
// of a connection]. nil if no Error came, as of a connection lost.
func (c *Conn) lastWord() *Error {
	_ = c.stream.SetDeadline(deadlineOf(lastWordWithin)) // A stream that takes no deadline is bounded by its maker.

	// Read to the end of the stream, or a connection lost, with no Error
	// before it.
	for kind, body, unread := readFrame(c.r, c.maxBody, c.compressing); unread == nil; kind, body, unread = readFrame(
		c.r, c.maxBody, c.compressing) {
		if rep, undecoded := decodeReply(kind, body); undecoded == nil {
			if said, ok := rep.(errorReply); ok {
				return said.failure
			}
		}
	}

	return nil
}

// receive gives the server's next reply, each Notice and Status before
// it taken, a compressed one inflated.
func (c *Conn) receive() (reply, error) {
	if c.lost != nil {
		return nil, c.lost
	}

	for {
		_ = c.stream.SetDeadline(deadlineOf(c.step)) // A stream that takes no deadline is bounded by its maker.

		kind, body, err := readFrame(c.r, c.maxBody, c.compressing)
		if err != nil {
			return nil, c.failed(err)
		}

		rep, err := decodeReply(kind, body)
		if err != nil {
			return nil, c.undecoded(kind, body, err)
		}

		if taken := c.took(rep); taken != nil {
			return taken, nil
		}
	}
}

// took takes rep, a Notice or a Status, as the session's, and a
// debugger's Event, kept until Wait reads it, as it never ends a
// request's replies [PROTOCOL Event 'W']; any other reply it gives, its
// end noted.
func (c *Conn) took(rep reply) reply {
	switch r := rep.(type) {
	case noticeReply:
		c.notice(r.notice)
	case statusReply:
		c.settings[r.name] = r.value
	case eventReply:
		c.events = append(c.events, r.event)
	default:
		return c.noted(rep)
	}

	return nil
}

// noted notes what a reply says of the session's transaction.
func (c *Conn) noted(rep reply) reply {
	was := c.active

	defer func() {
		if was && !c.active {
			c.transactionEnded()
		}
	}()

	switch r := rep.(type) {
	case completeReply:
		c.active = r.completion.Active
		done := r.completion
		c.last = &done

		if done.Committed {
			position := done.Position
			c.position = &position
		}
	case errorReply:
		c.active = r.failure.Active
		_ = c.failed(r.failure) // The failure is given with its reply; failed notes whether it lost the connection.
	case descriptionReply, rowsReply, suspendedReply, lobDataReply, lobLocatorReply:
		c.active = true
	}

	return rep
}

// notice hands a notice to the handler, or keeps it, the last 64.
func (c *Conn) notice(n Notice) {
	if c.handler != nil {
		c.handler(n)

		return
	}

	if len(c.notices) == keptNotices {
		c.notices = c.notices[1:]
	}

	c.notices = append(c.notices, n)
}

// SetNoticeHandler hands each notice from now on to handler, as it
// comes; nil, notices are kept, the last 64.
func (c *Conn) SetNoticeHandler(handler func(Notice)) { c.handler = handler }

// TakeNotices takes the notices kept.
func (c *Conn) TakeNotices() []Notice {
	taken := c.notices
	c.notices = nil

	return taken
}

// failed gives err, the connection lost if it ends it: a connection
// failure, an Error of class 08 but 08003, or of class 28 as the
// connection is made [PROTOCOL Error 'E'].
func (c *Conn) failed(err error) error {
	var failure *Error
	if errors.As(err, &failure) && endsConnection(failure) {
		c.lost = failure

		if isGone(failure) && c.onGone != nil {
			c.onGone(failure)
		}
	}

	return err
}

// endsConnection says whether failure ends the connection it came on: one
// of class 08 but 08003; of class 28 and SQLCODE -919, as a login refused
// or the session's user dropped, 28000 (turborel#121), but 28T02; and a
// server gone, TBS01 or TBR04, which serves the connection nothing more.
func endsConnection(failure *Error) bool {
	if isGone(failure) {
		return true
	}

	// A statement's 28T02, of a cluster node's certificate bound to other
	// ranges, keeps the session though its SQLCODE is -919: decided by
	// its SQLSTATE, as turborel-client does not yet (turborel#120).
	connecting := failure.SQLCode == sqlcodeConnection && strings.HasPrefix(failure.SQLState, classAuthorization) &&
		failure.SQLState != sqlstateOtherRanges
	another := failure.SQLState == sqlstateConnectionNotExist

	return strings.HasPrefix(failure.SQLState, classConnection) && !another || connecting
}

// lose loses the connection, for a connection failure of message.
func (c *Conn) lose(message string) *Error {
	return c.loseBy(broken(message))
}

// loseBy loses the connection, for failure.
func (c *Conn) loseBy(failure *Error) *Error {
	c.lost = failure

	return failure
}

// Close ends the connection, never committing [CLIENT Connecting]. With
// a transaction open it rolls it back first, whatever
// SESSION.COMMIT_AT_END says, then terminates the session, as Terminate
// does. A ROLLBACK refused with the transaction still open is not
// followed by Terminate, which would commit it: the stream is closed, the
// server rolling back a session whose connection ends otherwise, and
// Close gives the ROLLBACK's failure. A connection lost, before the
// ROLLBACK or by it, is closed with no failure given.
func (c *Conn) Close() error {
	return c.closeWithin(context.Background())
}

// closeWithin is Close, its ROLLBACK cancelled as ctx is done.
func (c *Conn) closeWithin(ctx context.Context) error {
	var refused error

	if c.lost == nil && c.active {
		_, refused = c.Query(ctx, rollbackStatement)
	}

	if c.lost == nil && !c.active {
		return c.Terminate()
	}

	if c.lost == nil {
		c.lost = broken("the connection was closed, its transaction left to the server to roll back")
	} else {
		refused = nil // A connection lost: the server rolls its session back.
	}

	if err := c.stream.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		return ioFailed("close", err)
	}

	return refused
}

// Terminate ends the session, its transaction as SESSION.COMMIT_AT_END
// says, once the server has closed the connection [CLIENT Connecting]. It
// reads the server's replies a frame at a time until the close, past any
// Notice or Status, and gives an Error's failure: a commit that fails as
// the session ends, the transaction rolled back. On a stream that takes
// deadlines it waits at most the read timeout, else 60 seconds; on one
// that takes none, as its maker set it.
func (c *Conn) Terminate() error {
	defer func() { _ = c.stream.Close() }() // The connection ends whatever Terminate meets.

	if err := c.send(terminateRequest{}); err != nil {
		return err
	}

	within := c.timeouts.Read
	if within <= 0 {
		within = terminateWithin
	}

	_ = c.stream.SetDeadline(deadlineOf(within)) // A stream that takes no deadline is bounded by its maker.
	c.lost = broken("the session was terminated")

	for {
		if _, err := c.r.Peek(1); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}

			return ioFailed(verbReceive, err)
		}

		if err := c.terminating(); !errors.Is(err, errTerminating) {
			return err
		}
	}
}

// errTerminating is a reply read past as the session ends.
var errTerminating = errors.New("a reply read past as the session ends")

// terminating reads a reply after Terminate: an Error is the session's
// end failing; a Notice, a Status, a Pong or a debugger's Event is read
// past
// (errTerminating); any other is out of place.
func (c *Conn) terminating() error {
	kind, body, err := readFrame(c.r, c.maxBody, c.compressing)
	if err != nil {
		return err
	}

	rep, err := decodeReply(kind, body)
	if err != nil {
		return err
	}

	switch r := rep.(type) {
	case errorReply:
		return r.failure
	case noticeReply, statusReply, pongReply, eventReply:
		return errTerminating
	default:
		return broken("the server answered Terminate")
	}
}

// Ping asks whether the server and the connection are alive, with no
// statement run: a Ping, answered by Pong from the connection's own
// task, so it answers while every worker is busy [PROTOCOL Ping 'G']. It
// needs `ping` granted, and fails before sending anything if it was not.
func (c *Conn) Ping(ctx context.Context) error {
	if err := c.needs(CapabilityPing); err != nil {
		return err
	}

	defer c.watch(ctx)()

	if err := c.send(pingRequest{}); err != nil {
		return withCause(err, ctx.Err())
	}

	rep, err := c.receive()
	if err != nil {
		return withCause(err, ctx.Err())
	}

	switch r := rep.(type) {
	case pongReply:
		return nil
	case errorReply:
		return r.failure
	default:
		return c.lose("the server answered Ping with another reply")
	}
}

// watch gives up the connection's waits once ctx is done, the
// connection then lost; the function it gives stops the watch.
func (c *Conn) watch(ctx context.Context) func() {
	stop := context.AfterFunc(ctx, func() {
		_ = c.stream.SetDeadline(time.Now()) // A stream that takes no deadline is closed instead.
		_ = c.stream.Close()
	})

	return func() { stop() }
}
