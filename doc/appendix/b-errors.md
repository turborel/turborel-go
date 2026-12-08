# Appendix B: Errors

[Contents](README.md)

Every failure reaches a program as a `*turborel.Error`, whose SQLCODE
and SQLSTATE say what it is. Turborel's own [Appendix
A](https://github.com/turborel/turborel/blob/main/doc/appendix/a-sqlstate.md)
lists every SQLSTATE the server sends; this one lists the classes as
the driver meets them, and the failures it finds itself.

## The classes

| Class | What | The connection |
|---|---|---|
| 00, 01, 02 | Success, a warning, no data: a completion, not a failure; a warning is a condition or a notice, as 01T03, the user's default role passed over as the session began | goes on |
| 08 | A connection exception: 08004, a login the server rejected to be made again, so connect again, or a connection refused before Hello, as past SERVER.MAX_CONNECTIONS; 08T02, a login refused while the database is opened again in place, or while a replica's database made anew, or whose log was lost, awaits its group's state, which `Settings.Connect` makes again within its connect timeout; 08006, a connection lost, as a session of an earlier service; 08007, SQLCODE -922, a commit in doubt, its outcome unknown, given whole and never retried, replayed or given as ErrBadConn, so the program decides; 08T01, a connection refused while the database is held REFUSED, never retried, no next server tried, not ErrBadConn; 08T03, sent on to the node of a cluster that writes the range the connection names, its detail that node's address, which `Settings.Connect` connects to next, as far as three times in a row; 08T05, a node of several ranges and no default range refusing a connection that names no range and no database, its message naming the ranges it serves, passed for the next host as any refusal | lost, but of 08003 |
| 22, 23 | A data exception; a constraint violated | goes on |
| 24, 26 | A cursor's state; a prepared statement of no such number | goes on |
| 28 | Credentials refused, as a login or ChangeUser is, or the session's user dropped, 28000, with SQLCODE -919 ([The Native Protocol](https://github.com/turborel/turborel/blob/main/doc/client/05-protocol.md), Error 'E'); a statement's class 28, of another SQLCODE, as 28T02, SQLCODE -104, a statement on a compute node whose certificate binds it to other ranges, given whole and never retried, as a certificate does not change by itself, or the 28000 of SET SESSION AUTHORIZATION | lost with SQLCODE -919; of another SQLCODE goes on (Turborel's RULES.md D3720) |
| 53 | Insufficient resources: 53100, disk full or past STORAGE.MAX_BYTES; a login refused so, as the database waits for room, passes to the next host and is no reason to make a round of the hosts again | of a statement goes on |
| 25 | An invalid transaction state: 25000, 25001 of SET ROLE in an active transaction, 25006 of a change in a read-only one, 25007 of a transaction over ranges whose branch on another range would change both definitions and rows | goes on, the transaction active as the Error's `Active` says |
| 40 | A transaction rolled back: 40000, 40001 a serialization failure, 40002 a commit that failed; `database/sql` has no class of its own for them, so a program tells them by the SQLSTATE | goes on, no transaction active, nothing run again |
| 42 | A syntax error or access rule violation, as a breakpoint in a routine the user holds no DEBUG on | goes on |
| TB | Turborel's own: TB920, a statement cancelled; TBR01, a replica behind; TBD01, a debugger's action its state does not allow; TB911, a conflict with another transaction, the statement undone and the transaction going on; TB918, a memory budget, frame, iteration or statement limit spent; TB910, TB912, TB914, TB915 and TB916 as the server sends them: each given whole, never as class 08, and never run again | goes on, the transaction active as the Error's `Active` says |
| TBS01, TBR04 | SQLCODE -917: a database whose store a newer opener took, TBS01, or a member removed from its replica group, TBR04, either serving nothing more, reads included, until it is stopped | lost: never used again, `database/sql` given ErrBadConn after; the settings that made it pass that server for the next host, a pool's next connection too, and never connect to it again |

## Failures the driver finds itself

The driver fails as turborel-client fails the same case, and, where
that client has no such case, as every turborel driver does.

| SQLCODE | SQLSTATE | When |
|---|---|---|
| -919 | 08006 | A reply malformed, cut short, with bytes after its last field or of a kind no reply has, or longer than the longest taken; a wait run out; a capability not granted, the connection kept; the server gone; a TLS handshake failed; an export of no query, or whose write fails; input to ReadNative that is not native rows; more than 32 connection or query attributes, or one of a name not 1 to 64 bytes or a value of more than 1024, refused before anything is sent, the connection kept, as the server would fail the connection |
| -919 | 28000 | A password or SCRAM refused over plain TCP before connecting; SCRAM's exchange refused, as of a server not proving it knows the user's verifier |
| -910 | TB910 | The program's misuse that turborel-client has no case of: a row sent to a copy ended, or a copy finished twice; a delimiter that is not one ASCII character other than a quote or a line break; a TLS target with no TLS configuration, or a target of no kind |
| -900 | 0A000 | Past turborel's limits: a JSON value nested deeper than 128, or stored in more than 256 MiB, given to NewJSON or JSONOf, or in a reply, which fails its request alone |
| -916 | TB916 | A reply value the driver cannot take, in a frame read whole: damaged JSON, a truth or units byte other than 0 or 1, a malformed condition in a Complete, value tags 18 and 19. Its request fails, the rest of its replies are read past, and the connection goes on |
| -301 | 22000 | Input an import cannot read, or that it refuses before SQL does: the cause of an ImportError of the source's input, and a SourceError |
| -301 | 22003 | A number the protocol cannot carry, given to NewDecimal, NewDecFloat or NewInterval; text that is no UUID |
| -301 | 22032 | A JSON value that is not one, given to JSONOf |
| -301 | 2200N | Text that is no XML content, given to an XML value's Nodes |
| -301 | 22001 | A string an import assigns to a character string column, of more than spaces beyond its length |
