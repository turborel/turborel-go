# Connections

[Contents](README.md)

## NAME

`Conn`: a connection to a server, a session of the server's.

## SYNOPSIS

```go
func Connect(ctx context.Context, address, user string, mechanism Mechanism) (*Conn, error)
func ConnectLocal(ctx context.Context, path, user string, mechanism Mechanism) (*Conn, error)
func ConnectTo(ctx context.Context, target Target, user string, mechanism Mechanism, config *Config) (*Conn, error)
func Open(ctx context.Context, s io.ReadWriteCloser, user string, mechanism Mechanism, config *Config) (*Conn, error)

func TCP(address string) Target
func Local(path string) Target
func TLS(address, serverName string, config *tls.Config) Target

type Config struct {
	Timeouts Timeouts
	Offer    *Offer
}
type Timeouts struct{ Connect, Read time.Duration }
type Offer struct {
	Capabilities []string
	Attributes   []Attribute
	CompressFrom int
	Database     string
	Role         string
}
func DefaultConfig() *Config
func DefaultTimeouts() Timeouts
func DefaultOffer() Offer
func NoOffer() Offer
func (o Offer) Compressed() Offer
func (o Offer) WithAttribute(name, value string) Offer
func (o Offer) WithRange(r uint64) Offer

type Mechanism interface {
	Name() string
	Initial() []byte
	Answer(challenge []byte) ([]byte, error)
}
type Trust struct{}
type Password string
type Certificate struct{}
func NewScram(password string) *Scram
func (s *Scram) InTheClear() *Scram
func (s *Scram) WithChannelBinding(binding ChannelBinding) *Scram
func (s *Scram) WithCache(cache *KeyCache) *Scram
func NewKeyCache() *KeyCache
func ChannelOf(conn *tls.Conn) TLSChannel

func Trusting(roots string) (*tls.Config, error)
func Presenting(roots, chain, key string) (*tls.Config, error)
func Roots(file string, platform bool) (*x509.CertPool, error)

func (c *Conn) Authorization() string
func (c *Conn) Server() string
func (c *Conn) Granted(name string) bool
func (c *Conn) GrantedCapabilities() []string
func (c *Conn) Setting(name string) (string, bool)
func (c *Conn) Settings() map[string]string
func (c *Conn) InTransaction() bool
func (c *Conn) SetReadTimeout(within time.Duration)
func (c *Conn) SetMaxBody(n uint32)
func (c *Conn) Ping(ctx context.Context) error
func (c *Conn) Canceller() (*Canceller, bool)
func (k *Canceller) Cancel(ctx context.Context) error
func (k *Canceller) CancelWithin(ctx context.Context, within time.Duration) error
func (c *Conn) Terminate() error
func (c *Conn) Close() error
```

## DESCRIPTION

A connection is made to a `Target` as a user, proved by a `Mechanism`,
and is then a session of the server's: Hello, the mechanism's exchange,
then Ready, which names the session's authorization identifier, the
capabilities granted and the server's product. A Notice before Ready, as
01T03 of the user's default role passed over, is kept as any notice is. `Connect` and
`ConnectLocal` make one as `DefaultConfig` says, whose `DefaultOffer`
asks for every capability but compression, `range` among them, and
`WithRange` names the range of a cluster a connection is for, as the
attribute `range` *(extension)*; `ConnectTo` takes a
`Config` of its own, and `Open` a stream the program made, whose privacy
and binding the program answers for.

`Trusting` and `Presenting` make TLS configurations that take TLS 1.3
alone, as a connection by settings does by default; a program lowers
`MinVersion` for a server of TLS 1.2 alone. Over TLS, a `BindingMechanism`, as `Scram`, is bound to the connection
before its first bytes: by `tls-exporter` over TLS 1.3, by the server's
certificate over TLS 1.2. A program opening a TLS stream of its own
binds it by `ChannelOf` first. A `KeyCache` given to `Scram` keeps the
keys a password derived, at most 64, so a later login of the same salt
and iterations skips the derivation; it finds an entry by a tag of the
password under a secret of its own, so it holds no password.

An `Offer` names the `Database`, of those the server serves, and the
`Role` the session sets as it signs in, over the user's default role;
empty, the server's default database and the user's default role. A
database the server does not serve is refused before the user is proved
(08004); a role that is none or not granted refuses the login (0P000).

`Setting` gives a session setting as the server last told it, with no
round trip, and the server's status: AUTHORIZATION, SCHEMA, READ_ONLY,
SERVER_VERSION, SERVER_READ_ONLY, CATALOG and OWNER. `Ping` asks whether
the server and the connection are alive, with `ping` granted. A context
done while a call waits gives the call up, the connection lost.

A server ends every connection the same way: its last reply, then the
end of the stream, reading for a while what the client still sends. A
write that fails as the server has closed reads that last reply, past
any before it, and gives the server's Error, not 08006, with requests
pipelined behind the one refused; each call after fails by that Error.

Each wait is bounded by a deadline set as it begins, from a monotonic
clock. A read, a write or a connect a signal interrupts is made again
by Go's runtime, no failure of the connection, with the time left of
that deadline, never the whole timeout again.

`Terminate` ends the session as SESSION.COMMIT_AT_END says, reading the
server's replies until it closes, past a Notice or Status, an Error's
failure given; on a stream that takes deadlines, `Open`'s too, it waits
at most the read timeout, else 60 seconds, and on one that takes none,
as its maker set it. `Close` ends the connection: with a transaction
open, it sends ROLLBACK first, whatever SESSION.COMMIT_AT_END says, so
closing never commits, then terminates the session as `Terminate` does.
A ROLLBACK refused with the transaction still open is followed by no
Terminate, which would commit it: the stream is closed, the server
rolling back a session whose connection ends without Terminate, and
`Close` gives the ROLLBACK's failure. A connection lost is closed with
no failure. A pool closes the connections it does not keep so. A `Canceller` cancels the statement the connection runs, from
another goroutine. Neither a `Password`, a `Scram` nor a `Canceller`
shows its secret in its string.

## ERRORS

| SQLSTATE | When |
|---|---|
| 28000 | A password or SCRAM over plain TCP, refused before connecting; credentials the server refused, as a wrong password; the server's SCRAM signature false |
| 08004 | The server refused the connection, to be made again: `Settings.Connect` tries the next server. One refused before Hello, as past SERVER.MAX_CONNECTIONS, is read and given though Hello could not be written |
| 08T01 | SQLCODE -919: the connection refused while the database is held REFUSED, at login or in reply to the next request, given whole; never retried, no next server tried, and `database/sql` given it without `driver.ErrBadConn` |
| 08007 | SQLCODE -922: a commit in doubt, its outcome unknown; the connection lost, the COMMIT never sent again nor the transaction replayed, and `database/sql` given it without `driver.ErrBadConn`, then and after, so the program decides |
| 53100 | A login refused while the database waits for room under its STORAGE.MAX_BYTES: `Settings.Connect` passes to the next host, and makes no round of the hosts again for it, as the wait lasts until an operator raises the limit or frees files; a statement's 53100 keeps the connection |
| 28T02 | SQLCODE -104: a statement on a compute node whose certificate binds it to other ranges; given whole, never retried, the connection kept, as a statement's class 28 of an SQLCODE other than -919 keeps it (Turborel's RULES.md D3720) |
| TBS01, TBR04 | SQLCODE -917: the connection's database is on a store a newer opener took, TBS01, or its server a member removed from its replica group, TBR04, and serves nothing more, reads included, until it is stopped; the connection is lost, `database/sql` given `driver.ErrBadConn` after, and the settings that made it pass that server for the next host, never connecting to it again on their own, a login refused so too |
| 08T03 | SQLCODE -919: the node of a cluster that took the connection does not write the range it names; its detail is the host and port of the node that does, which `Settings.Connect` connects to next, at once, as far as three times in a row *(extension)* |
| 08T05 | SQLCODE -919: the node of a cluster that took the connection serves several ranges and has no default range, CLUSTER.DEFAULT_RANGE, and the connection names no range and no database; its message names the ranges the node serves, and `Settings.Connect` tries the next host as for any refusal *(extension)* |
| 08T02 | SQLCODE -919: a login refused while the database is opened again in place, as a replica's node starts, is deposed or takes over, or while a replica's database made anew, or whose log was lost, awaits its group's state; it passes once the database is open or the state is installed, and `Settings.Connect` makes its round of the hosts again within the connect timeout |
| 08006 | SQLCODE -919: the server could not be reached, the TLS handshake failed, a wait ran out, a reply was malformed or too long, a capability not granted was needed, or the connection was lost before |
| 08001 | SQLCODE -919, before anything is sent: an offer of more than 32 attributes, or of one whose name is not 1 to 64 bytes or whose value is longer than 1024 |
| TB910 | SQLCODE -910: a TLS target with no TLS configuration, or a target of no kind |
| 40002 | The commit Terminate made failed, as of a deferred constraint not satisfied |

## EXAMPLES

The examples of [Connecting](../user/02-connecting.md).

## STANDARD

[PROTOCOL Opening a connection], [PROTOCOL Mechanisms], [PROTOCOL Capabilities], [PROTOCOL Cancel 'Z'], [PROTOCOL Terminate 'X'] and [PROTOCOL Ping 'G'] of [The Native Protocol](https://github.com/turborel/turborel/blob/main/doc/client/05-protocol.md); [CLIENT Connecting] and [CLIENT Timeouts] of [The Client Library](https://github.com/turborel/turborel/blob/main/doc/client/03-library.md).

## SEE ALSO

[Settings](26-settings.md), [Errors](30-errors.md).
