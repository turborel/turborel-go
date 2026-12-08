# Settings

[Contents](README.md)

A program need not name a server in its code. `Settings` say where the
servers are, as whom to connect, how, and what a server must be, and
`Settings.Connect` connects as they say. They are read from layers, each
setting taken from the first layer that has it: the program's own
`Options`, or a `turborel://` URI; then a section of the service file;
then the environment's TURBOREL_ variables; then the defaults.
[Appendix C](../appendix/c-settings.md) lists every setting.

```go
uri := "turborel://ANN:ann%27s%20secret@127.0.0.1:17433/?tls_mode=verify-full" +
	"&tls_roots=" + dir + "/certs/ca.pem&server_name=localhost&application_name=payroll"
settings, err := turborel.SettingsFromURI(uri)
if err != nil {
	return err
}
fmt.Println(settings)
conn, err := settings.Connect(ctx)
if err != nil {
	return err
}
role, _ := conn.Role(ctx)
fmt.Println(conn.Authorization(), role)
// Settings{hosts: 127.0.0.1:17433, user: ANN, tls_mode: verify-full, target: any, ..}
// ANN read-write
```

A URI's user, password, hosts and values are percent-encoded, so a host
`%2Frun%2Fturborel.sock` names a Unix socket, and an IPv6 address is
written in brackets. Its path names the database, as the setting
`database` does, `/sales` being SALES; the setting `role` names the role
the session sets as it signs in. Settings never show the password.

## The service file and the password file

A service file holds sections, each `[name]` on a line of its own, then
lines `setting = value`; a line beginning with `#` is a comment. The
setting `service` names the section; `service_file` the file, else
`~/.turborel_service.conf`.

A password file, `~/.turborel_pass` unless `passfile` names another,
holds lines `host:port:user:password`, `*` matching anything and `\`
taking the character after it as it is. The password of the first line
that matches the server and user is proved, unless the settings give
one. The driver reads it only if it is a regular file; it should be
readable by its owner alone.

```go
services := dir + "/services.conf"
os.WriteFile(services, []byte("[payroll]\nhost = 127.0.0.1:1, 127.0.0.1:17433\ntls_mode = require\n"), 0o600)
passfile := dir + "/pass"
os.WriteFile(passfile, []byte("127.0.0.1:17433:ANN:ann's secret\n"), 0o600)
var options turborel.Options
options.Set(turborel.OptionService, "payroll")
options.Set(turborel.OptionServiceFile, services)
options.Set(turborel.OptionPassfile, passfile)
options.Set(turborel.OptionUser, "ANN")
settings, err = turborel.Resolve(options)
if err != nil {
	return err
}
fmt.Println(settings.Hosts)
conn, err = settings.Connect(ctx)
fmt.Println(err)
// [127.0.0.1:1 127.0.0.1:17433]
// <nil>
```

## Several servers

The hosts are tried in the order given, or with `load_balance=random`
in an order chosen at random for each connection, and each address a
name resolves to in turn, each step within the connect timeout. A
server that cannot be reached, refuses the user, or is not of the role
`target` asks is passed for the next: `read-write` takes a server alone
or its group's primary, `read-only` a replica following its group. With
none kept, the failure names each address and why.

A server whose database is being opened again in place, as a replica's
node starts, is deposed or takes over, refuses a login with SQLSTATE
08T02 until it is open; so does a replica's server whose database was
made anew, or whose log was lost, until its group's state is installed.
A round of the hosts that kept none, one of them
refusing so, is made again after a wait, while the wait ends within the
connect timeout from the first round. Each wait is twice the one before,
and at least as long as the round took, so a single host is reached once
its database is open. With `connect_timeout=0`, no limit, no round is
made again. A refusal of 08T01 ends the connecting at once. A server
that answers TBS01, its store taken by a newer opener, or TBR04, a
member removed from its replica group, is gone: its connection is lost,
and the settings pass it for the next host from then on, a pool's next
connection too, never connecting to it again on their own. A login
refused with 53100, as the database waits for room under its
STORAGE.MAX_BYTES, passes to the next host too, and is no reason to make
the round again, as that wait lasts until an operator raises the limit
or frees files.

Every connection asks for the capability `range`. Settings that name a
`range`, a whole number from 1, or TURBOREL_RANGE, send it as the
connection opens, as the range of a cluster the connection is for. A
node of the cluster that does not write that range refuses with 08T03
and the address of the node that does, which is connected to at once,
as far as three times in a row, before the next host; a server that is
no node of a cluster refuses it with 08004. Each range is a database of
its own on a compute node or follower, named `RANGE_` and its number,
so a connection may name it as its database instead, as
`turborel://app@follower1:7422/RANGE_1`. One that names no range and no
database enters the node's default range, CLUSTER.DEFAULT_RANGE, or the
node's only range; a node of several ranges and no default refuses it
with 08T05, its message naming the ranges the node serves, and the next
host is tried as for any refusal (Turborel's RULES.md D3610, D3619).

```go
options.Set(turborel.OptionTarget, "read-only")
settings, _ = turborel.Resolve(options)
_, err = settings.Connect(ctx)
fmt.Println(err)
// SQLCODE -919 (SQLSTATE 08001): no server was kept: 127.0.0.1 (127.0.0.1:1): cannot connect: dial tcp 127.0.0.1:1: connect: connection refused; 127.0.0.1 (127.0.0.1:17433): the server is read-write, and read-only is asked
```

## TLS and channel binding

`tls_mode` says how a connection over TCP uses TLS: `disable`, never;
`prefer`, TLS if the server takes it, else plain TCP; `require`, TLS or
no connection; `verify-ca`, the server's certificate signed by an
authority `tls_roots` or `tls_system_roots` trusts; `verify-full`, the
default, of the server's name too, `server_name`'s if given. Under
`prefer` and `require` the certificate is not checked, so they keep out
an eavesdropper but not a server in the middle. A Unix socket or named
pipe is private, and uses no TLS whatever the mode, so settings of such
alone trust no authority.

So by default a client refuses a server whose certificate does not
verify for its name, and one that offers no TLS. Each refusal says why
and what to do: trust the server's authority by `tls_roots`, or
TURBOREL_TLS_ROOTS, or name a weaker mode knowingly. A test, or a server
on a network the operator trusts, names `disable`, `prefer` or
`require`. `turboreld --dir DB tls init` gives a server a certificate
the default verifies.

```go
settings, _ := turborel.SettingsFromURI("turborel://ANN@127.0.0.1:17433/")
_, err = settings.Connect(ctx)
fmt.Println(err)
// SQLCODE -919 (SQLSTATE 08006): no certificate authority is trusted, and tls_mode verify-full verifies the server's certificate: name the PEM file of the authority that signed it by tls_roots, or trust the platform's by tls_system_roots, or choose a weaker tls_mode knowingly, as require, which encrypts without verifying, or disable, which is plain TCP
```

A password is proved by SCRAM-SHA-256, bound to the TLS channel unless
`channel_binding=disable`. Named by none, `channel_binding` is `require`
for SCRAM over TLS that `verify-ca` or `verify-full` verifies, so a
server in the middle that offers SCRAM unbound is refused, and `prefer`
elsewhere; `Settings.BindingFor` gives the one a connection takes.
`channel_binding=require` refuses, before it proves anything, a
connection that cannot bind. A password over plain
TCP is refused before it is sent. With no password, a client certificate
named by `tls_certificate` and `tls_key` proves the user, else trust.
Every connection the same settings make shares one SCRAM key cache, so
a connection again skips deriving the password's keys.
