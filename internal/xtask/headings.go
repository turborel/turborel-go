package main

// The headings a test or a comment may cite (RULES.md D6, R-TRACE-1,
// R-TRACE-2), every heading of the three documents, their titles among
// them, as Turborel's main branch has them at commit 6ed0dbdf. A citation of a
// heading not listed fails `verify`, so none is guessed; a change to
// the spec's headings changes these lists in the same commit.

// protocolHeadings are the headings of doc/client/05-protocol.md, The
// Native Protocol, cited as `[PROTOCOL Frames]`.
const protocolHeadings = `The Native Protocol
Frames
Compressed frames
Values and fields
Data types
Values
JSON values
Composite fields
The tail
Opening a connection
A refusal before Hello
A refusal not to be retried
Mechanisms
Capabilities
The end of a connection
Requests
Hello 'H'
Answer 'A'
Query 'Q'
Prepare 'P'
Execute 'E'
Fetch 'F'
Close 'C'
Deallocate 'D'
Lob 'L'
Cancel 'Z'
Terminate 'X'
Describe 'Y'
Ping 'G'
Reset 'W'
ChangeUser 'U'
CopyIn 'I'
CopyData 'J'
CopyColumns 'O'
CopyEnd 'N'
Debug 'V'
Replies
Challenge 'C'
Ready 'R'
Prepared 'P'
Parameter modes
Description 'D'
Declared types
Rows 'B'
Suspended 'S'
Complete 'K'
Error 'E'
Notice 'N'
Status 'T'
Pong 'G'
Debugged 'V'
Event 'W'
Conversations
Errors and notices
Sample frames
A worked example
See also`

// clientHeadings are the headings of doc/client/03-library.md, The
// Client Library, and doc/client/04-library-connections.md, Connection
// Settings, Pipelines and Pools, cited as `[CLIENT Pipelines]`; See also
// is in both.
const clientHeadings = `The Client Library
Connecting
Timeouts
Running statements
Prepared statements
Large objects
XML values
UUIDs
Importing
What a connection asks for
What the server tells
Controlling the session
Debugging routines
Copying and exporting
The SQL-agent
See also
Connection Settings, Pipelines and Pools
Connecting by settings
Where settings come from
The connection URI
The service file
The password file
Several servers
TLS by mode
Versions and key exchange
A certificate held in memory
What the certificate says
Replacing credentials
Pipelines
Pools
The SCRAM key cache
Transactions over ranges`
