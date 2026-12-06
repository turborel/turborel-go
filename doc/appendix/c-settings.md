# Appendix C: Settings

[Contents](README.md)

Each setting has one name in the program's `Options`, a connection URI's
query and the service file; fourteen are read from the environment too. A
setting none of the layers gives takes its default. `Option` constants
name each, as `OptionTLSMode`.

| Setting | Variable | What it says | Default |
|---|---|---|---|
| `host` | TURBOREL_HOST | The servers, comma-separated, each `name`, `name:port`, `[IPv6]`, `[IPv6]:port`, or a path beginning `/` or `\`, a Unix socket or named pipe | `localhost` |
| `port` | TURBOREL_PORT | One port for every host, or one each in order | 7422 |
| `user` | TURBOREL_USER | Who connects | none: it must be given |
| `password` | TURBOREL_PASSWORD | The user's password | the password file's |
| `tls_mode` | TURBOREL_TLS_MODE | `disable`, `prefer`, `require`, `verify-ca` or `verify-full` | `verify-full` |
| `channel_binding` | | `disable`, `prefer` or `require` | `require` for SCRAM over TLS that `verify-ca` or `verify-full` verifies, else `prefer` |
| `application_name` | TURBOREL_APPLICATION_NAME | The program's name, sent as the connection attribute `application`, at most 1024 bytes, longer refused with 08001 before any connection | none |
| `connect_timeout` | TURBOREL_CONNECT_TIMEOUT | Whole seconds each step of connecting waits, 0 for no limit | 30 |
| `service` | TURBOREL_SERVICE | The service file's section to read | none |
| `service_file` | TURBOREL_SERVICE_FILE | The service file | `~/.turborel_service.conf` |
| `passfile` | TURBOREL_PASSFILE | The password file | `~/.turborel_pass` |
| `target` | | `any`, `read-write` or `read-only` | `any` |
| `load_balance` | | `disable` or `random` | `disable` |
| `tls_roots` | TURBOREL_TLS_ROOTS | A PEM file of the authorities trusted | none |
| `tls_system_roots` | | `true` to trust the platform's authorities too | `false` |
| `tls_certificate` | | A PEM file of the client's certificate chain, presented | none |
| `tls_key` | | A PEM file of its private key | none |
| `server_name` | | The name the server's certificate is checked against | the host's |
| `database` | TURBOREL_DATABASE | The database, of those the server serves, an identifier *(extension)*; a URI's path names it too | none, the server's default |
| `tls_least_version` | | `1.2` or `1.3`, the least version of TLS taken | `1.3` |
| `tls_key_exchange` | | The key exchange groups offered, by commas, in order, as SERVER.TLS_KEY_EXCHANGE names them in any case; crypto/tls offers X25519MLKEM768, X25519, SECP256R1 and SECP384R1, and leaves the others out | `X25519MLKEM768,X25519,SECP256R1,SECP384R1` |
| `range` | TURBOREL_RANGE | The range of a cluster the connection is for, a whole number from 1, sent as Hello's attribute `range`; a node that does not write it sends the connection on, and a server that is no node of a cluster refuses it, 08004 *(extension)* | none |
| `role` | TURBOREL_ROLE | The role the session sets as it signs in, as SET ROLE of it would *(extension)* | none, the user's default role |

A word, a number or a path that cannot be read is refused with SQLCODE
-919, SQLSTATE 08001. A service file's section cannot set `service` or
`service_file`.

## A pool's settings

A pool's settings are the fields of its `PoolConfig`, which
`DefaultPoolConfig` gives.

| Field | What it says | Default |
|---|---|---|
| `Max` | The most connections made at once, handed out and idle | 10 |
| `MaxIdle` | The most kept idle | 10 |
| `IdleTimeout` | How long one may stay idle; 0, as long as it lives | 10 minutes |
| `MaxLifetime` | How long one lives from when it was made; 0, without limit | 1 hour |
| `Wait` | How long `Get` waits for one to come back | 30 seconds |
| `Check` | Whether an idle connection is checked to answer before it is handed out | yes |
| `Reset` | Statements run, after the pool's own, as each connection comes back | none |
