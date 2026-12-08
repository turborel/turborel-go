# Settings

[Contents](README.md)

## NAME

`Settings`, `Options`, `Settings.Connect`: connecting as settings from
outside the program say.

## SYNOPSIS

```go
type Options struct{ /* unexported */ }
func (o *Options) Set(key, value string) error
func (o Options) Get(key string) (string, bool)
func (o Options) Over(lower Options) Options
func (o Options) IsEmpty() bool
func OptionsFromURI(uri string) (Options, error)
func EnvironmentOptions(variable func(name string) (string, bool)) Options
func Service(file, name string) (Options, error)
func OptionKeys() []string
func EnvironmentVariables() [][2]string

type Host struct {
	Name string
	Port uint16
	Path string
}
type TLSFiles struct {
	Roots       string
	SystemRoots bool
	Certificate string
	Key          string
	ServerName   string
	LeastVersion uint16
	KeyExchange  []string
	Identity     *Identity
}
type Identity struct{ /* unexported */ }
func IdentityFromPEM(chain, key []byte) (*Identity, error)
func IdentityFromDER(chain [][]byte, key []byte) (*Identity, error)
type Settings struct {
	Hosts             []Host
	User              string
	Password          string
	HasPassword       bool
	TLSMode           TLSMode
	ChannelBinding    ChannelBinding
	HasChannelBinding bool
	ApplicationName   string
	ConnectTimeout    time.Duration
	Passfile          string
	Target            TargetRole
	LoadBalance       LoadBalance
	TLS               TLSFiles
	KeyCache          *KeyCache
	Database          string
	Role              string
	Range             uint64
}
func Resolve(explicit Options) (*Settings, error)
func ResolveIn(explicit Options, variable func(name string) (string, bool)) (*Settings, error)
func SettingsFromURI(uri string) (*Settings, error)
func (s *Settings) PasswordFor(host Host) (string, bool)
func (s *Settings) BindingFor(binds, overTLS bool) ChannelBinding
func (s *Settings) Connect(ctx context.Context) (*Conn, error)

type TLSMode uint8     // TLSVerifyFull, TLSPrefer, TLSDisable, TLSRequire, TLSVerifyCA
type TargetRole uint8  // TargetAny, TargetReadWrite, TargetReadOnly
type LoadBalance uint8 // LoadBalanceDisable, LoadBalanceRandom
type Role uint8        // RoleReadWrite, RoleReadOnly, RoleUnknown
func (c *Conn) Role(ctx context.Context) (Role, error)
```

## DESCRIPTION

`Resolve` lays the program's `Options` over a service's section, the
service named by them or by TURBOREL_SERVICE, over the environment, read
by `os.LookupEnv`, over the defaults; `ResolveIn` reads the environment
through the program's function. A variable set but empty gives nothing.
`Options.Set` refuses a name no setting has. `String` and `GoString` of
both never show the password.

`Settings.Connect` tries each host, in order or shuffled under
`LoadBalanceRandom`, each address its name resolves to, a host whose
`Path` is set being its Unix socket or named pipe. Over TCP it opens TLS
as `TLSMode` says, `TLSVerifyFull`, its zero value, unless the settings
name another, under `TLSPrefer` connecting again over plain TCP to
a server whose handshake fails. It proves a password, the settings' or
`PasswordFor`'s, by SCRAM with the channel binding `BindingFor` gives
and the settings' key cache; with none, the certificate `TLS.Certificate` names, else trust.
A certificate and key held in memory, as from the platform's keychain,
is presented as an `Identity`, set in `TLS.Identity` in place of the
files `tls_certificate` and `tls_key` name, and proves the user by
certificate as a file's does. `IdentityFromPEM` takes the chain, the
client's own certificate first, and the key, PKCS #8, PKCS #1 or SEC1,
as PEM, `IdentityFromDER` as DER; the program may wipe its own copies at
once. No setting, URI, service file or variable names one, and its string
shows its common name, never its key. A chain of none, a key that cannot
be read, or a key not the certificate's is refused, 08001. An identity
set anew is presented by the connections made after.

Over TLS it takes TLS 1.3 alone, unless `tls_least_version` is `1.2`,
and offers the key exchange groups of `tls_key_exchange` in its order,
the hybrid X25519MLKEM768 first by default. crypto/tls offers
X25519MLKEM768, X25519, SECP256R1 and SECP384R1; of the server's other
groups, SECP256R1MLKEM768, MLKEM768 and MLKEM1024, none is offered, so a
list of those alone is refused. It asks for every capability but compression and, if named, the
connection attribute `application`, and names the `Database` and the
`Role`, as Hello's tags 21 and 22. A URI's path names the database,
percent-decoded; empty or `/` alone names none, and a path of two
segments is refused. A database the server does not serve is refused,
08004, before the user is proved, and the next server tried; a role that
is none or granted neither to the user nor to PUBLIC, 0P000. It keeps a server of the role
`Target` asks: `Conn.Role` reads SERVER_READ_ONLY, or of a server that
does not tell it, runs `RoleQuery` as its own transaction, a server
with no INFORMATION_SCHEMA.REPLICAS taking changes.

## ERRORS

| SQLSTATE | When |
|---|---|
| 08001 | SQLCODE -919: a setting that cannot be read, as an `application_name` longer than 1024 bytes, refused before any connection, a `range` not a whole number from 1, a TLS version not 1.2 or 1.3, or a key exchange list of no group, a name no group has, a group twice, or none crypto/tls offers; a service file unread, malformed, or without the section; no user; no server kept, the message naming each address and why |
| 28000 | SQLCODE -919: channel binding required by a connection that cannot bind; a password over plain TCP; the last server tried refused the user |
| 08T02 | SQLCODE -919: of one address, the server's database still opened again in place, or a replica's database made anew or whose log was lost still awaiting its group's state, when the rounds the connect timeout allows have ended; `DBConnector` gives it wrapping `driver.ErrBadConn` |
| 0P000 | The role named is none, or granted neither to the user nor to PUBLIC; no connection is made |
| 08006 | SQLCODE -919: a TLS file that cannot be read; verify-ca or verify-full with no authority trusted, saying to name `tls_roots` or `tls_system_roots`, or a weaker mode knowingly; a handshake that fails, of a certificate that does not verify saying to trust its authority by `tls_roots` or name a weaker mode knowingly, and of a server offering no TLS to offer it or name `disable` or `prefer` knowingly; a client certificate with no key |

Of one address tried, its own failure is given. A round of the hosts
that kept none, one refusing with 08T02 as its database is opened again
in place, or as a replica's database made anew or whose log was lost
awaits its group's state, is made again after a wait, each wait twice the one before and
at least as long as the round took and 1 ms, while the wait ends within
`ConnectTimeout` from the first round; with a `ConnectTimeout` of 0, no
round is made again. A context done ends the waiting with the round's
failure. A server that answers TBS01 or TBR04 is gone: the
settings pass it for the next host from then on, a pool's next
connection too, giving its failure where it is the only one. A login
refused with 53100, the database waiting for room under its
STORAGE.MAX_BYTES, passes to the next host and makes no round again.
Each connection asks for `range`, and with `Range` set names it, as
Hello's attribute `range`. A refusal of 08T03 whose detail is a host and
a port, an IPv6 address in brackets, is connected to next, at once, TLS
verifying the certificate for that host, as far as three times in a
row; one of no detail or no port, or a fourth, is a refusal like any
other. A node of a cluster takes a connection that names no range and
no database into its default range; a node of several ranges and no
default refuses it with 08T05, which is passed for the next host as any
refusal is. A range is a database named `RANGE_` and its number, which
`Database` may name in place of `Range` (Turborel's RULES.md D3610,
D3619).

## EXAMPLES

The examples of [Settings](../user/09-settings.md).

## STANDARD

[CLIENT Where settings come from], [CLIENT The connection URI], [CLIENT The service file], [CLIENT The password file], [CLIENT Several servers], [CLIENT TLS by mode], [CLIENT Versions and key exchange], [CLIENT A certificate held in memory] and [CLIENT The SCRAM key cache] of [Connection Settings, Pipelines and Pools](https://github.com/turborel/turborel/blob/main/doc/client/04-library-connections.md).

## SEE ALSO

[Appendix C](../appendix/c-settings.md), [Connections](21-connections.md), [Pools](28-pools.md).
