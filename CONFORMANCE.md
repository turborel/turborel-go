# Conformance

What turborel-go implements of Turborel's native protocol, version 1, and
of turborel-client's features, row by row. This is the parity matrix
every Turborel driver keeps: the same rows, with the same IDs, in the
same order, so one driver is checked against another and each against
turborel-client. A driver is done when every row is.

The rows come from three of Turborel's documents, in their order: the
protocol, `doc/client/05-protocol.md`; the client library,
`doc/client/03-library.md`; and its settings, pipelines and pools,
`doc/client/04-library-connections.md`. Each section here is one of
theirs, and each row cites its heading as the tests cite it (RULES.md
D6). The headings are those of Turborel's main at the commit the driver
pins its copied headings to. Last come
the rows of this driver's standard API (RULES.md D2).

**Done** means the driver's code for the row exists and is tested by
tests that cite the row's section (RULES.md R-TRACE-4). **Not yet**
means it is not. A row changes in the commit that implements it. A
driver built over another, as turborel-cpp is over turborel-c, marks a
row of the codec (the P-FRAME, P-ZFRAME, P-FIELD, P-TYPE, P-VAL, P-JSON,
P-COMP and P-TAIL rows) **done by turborel-c** once the release of it the
driver builds with marks the row done, and any other row done once its
own API gives it and its own tests show it.

An ID never changes and is never reused; a row added later takes the
next free number of its section. Rows of a data type, a value or a tail
field are numbered by their tag, and the other rows of those sections
from 100. [TODO.md](TODO.md) gives the milestone of each row.

Contents: [Where the page and the code differ](#where-the-page-and-the-code-differ) ·
[Summary](#summary) · [The protocol](#the-protocol) ·
[The client library](#the-client-library) ·
[Settings, pipelines and pools](#settings-pipelines-and-pools) ·
[The standard API](#the-standard-api)

---

## Where the page and the code differ

Where The Native Protocol and turborel-protocol's code differ, the code
is right, and the rows follow it. At e4f08f77 the page left out three
things the code does. All three are on the page now, and no gap is open:

| Gap | The code | Rows |
|---|---|---|
| G1 | Resolved on the page at 1c4187e4 (its Data types and Values tables). UUID is type tag 27, with no parameters, and value tag 27, whose body is bytes: a `u32` count of 16, then the 16 octets (Turborel's RULES.md D184, `protocol/src/fields.rs`) | P-TYPE-27, P-VAL-27 |
| G2 | Resolved on the page at b40bd830. Besides AUTHORIZATION, SCHEMA, READ_ONLY and SERVER_VERSION, the server tells SERVER_READ_ONLY (YES or NO, how a client tells a replica from a primary), CATALOG and OWNER (YES or NO) (`server/src/native/status.rs`) | P-STATUS-7 to P-STATUS-9 |
| G3 | Resolved on the page at b40bd830 (its section JSON values). A JSON value, tag 25, carries the binary tree of Turborel's RULES.md D89 (`src/json/binary.rs`, `src/json/binary/write.rs`) | P-VAL-25, the P-JSON rows |

---

## Summary

The same in every driver; the status of each row is in its table.

| Part | Rows |
|---|---|
| The protocol | 317 |
| The client library | 113 |
| Settings, pipelines and pools | 98 |
| All but the standard API | 528 |

---

## The protocol

From `doc/client/05-protocol.md`, The Native Protocol.

### The page's opening

| ID | Row | Citation | Status |
|---|---|---|---|
| P-INTRO-1 | TCP, on port 7422 unless told another | `[PROTOCOL The Native Protocol]` | done |
| P-INTRO-2 | A Unix socket, or a named pipe, where the operator asks | `[PROTOCOL The Native Protocol]` | done |
| P-INTRO-3 | TLS begun on the same port, the server telling it by the handshake's first byte, 22 | `[PROTOCOL The Native Protocol]` | done |
| P-INTRO-4 | Version 1, grown by capabilities alone; a client that asks for none sees the first form, byte for byte | `[PROTOCOL The Native Protocol]` | done |

### Frames

| ID | Row | Citation | Status |
|---|---|---|---|
| P-FRAME-1 | The header: kind `u8`, then the body's length `u32` little-endian, the header not counted; written and read | `[PROTOCOL Frames]` | done |
| P-FRAME-2 | A kind read in the direction it travels: `C` from a client is Close, from the server Challenge | `[PROTOCOL Frames]` | done |
| P-FRAME-3 | A kind the reader does not know fails the connection (SQLCODE -919, SQLSTATE 08006) | `[PROTOCOL Frames]` | done |
| P-FRAME-4 | A body cut short fails the connection | `[PROTOCOL Frames]` | done |
| P-FRAME-5 | Bytes left over after a message's last field fail the connection | `[PROTOCOL Frames]` | done |
| P-FRAME-6 | Replies taken up to 16 MiB of body unless the program says otherwise; a longer one fails the connection | `[PROTOCOL Frames]` | done |

### Compressed frames

| ID | Row | Citation | Status |
|---|---|---|---|
| P-ZFRAME-1 | A frame sent compressed as kind `z`, once `compression` is granted: the held frame's kind, its body's length, a zlib stream of the body | `[PROTOCOL Compressed frames]` | done |
| P-ZFRAME-2 | A threshold of the client's own for compressing, a frame sent as it is where compressing would not shorten it | `[PROTOCOL Compressed frames]` | done |
| P-ZFRAME-3 | A `z` frame received inflated to at most its `length`, itself at most the longest body taken | `[PROTOCOL Compressed frames]` | done |
| P-ZFRAME-4 | A `z` frame holding another `z` frame fails the connection | `[PROTOCOL Compressed frames]` | done |
| P-ZFRAME-5 | A `z` frame that inflates to another length fails the connection | `[PROTOCOL Compressed frames]` | done |
| P-ZFRAME-6 | A `z` frame received when `compression` was not granted fails the connection | `[PROTOCOL Compressed frames]` | done |

### Values and fields

| ID | Row | Citation | Status |
|---|---|---|---|
| P-FIELD-1 | `u8`, `u32` and `u64`, least significant byte first | `[PROTOCOL Values and fields]` | done |
| P-FIELD-2 | `i32 as u32` and `i64 as u64`, a signed number's bits in an unsigned field of its size | `[PROTOCOL Values and fields]` | done |
| P-FIELD-3 | `i128`, 16 bytes, two's complement, least significant first | `[PROTOCOL Values and fields]` | done |
| P-FIELD-4 | flag: `u8`, 0 or 1; any other byte fails the connection | `[PROTOCOL Values and fields]` | done |
| P-FIELD-5 | string: its length in bytes, `u32`, then its UTF-8 | `[PROTOCOL Values and fields]` | done |
| P-FIELD-6 | bytes: its length, `u32`, then the bytes | `[PROTOCOL Values and fields]` | done |
| P-FIELD-7 | list: its count, `u32`, then each item; strings, a list of strings | `[PROTOCOL Values and fields]` | done |
| P-FIELD-8 | key: 16 bytes, with no length before them | `[PROTOCOL Values and fields]` | done |
| P-FIELD-9 | A count larger than what follows fails as the body runs out, reserving no memory for it | `[PROTOCOL Values and fields]` | done |
| P-FIELD-10 | A value whose body its reader cannot take leaves its frame read whole and the stream in step: the request fails with the value's error, not of class 08, after the rest of its replies are read past to the last; a malformed frame loses the connection (08006) | `[PROTOCOL Values and fields]` | done |

### Data types

| ID | Row | Citation | Status |
|---|---|---|---|
| P-TYPE-1 | 1 CHARACTER: length `u32`, units `u8` (0 characters, 1 octets) | `[PROTOCOL Data types]` | done |
| P-TYPE-2 | 2 exact numeric: precision `u32`, scale `u32` | `[PROTOCOL Data types]` | done |
| P-TYPE-3 | 3 approximate numeric: precision `u32` | `[PROTOCOL Data types]` | done |
| P-TYPE-4 | 4 a plug-in's type: its name, its parameters as a list of `u32` | `[PROTOCOL Data types]` | done |
| P-TYPE-5 | 5 CHARACTER VARYING: length `u32`, units `u8` | `[PROTOCOL Data types]` | done |
| P-TYPE-6 | 6 BINARY: length `u32` | `[PROTOCOL Data types]` | done |
| P-TYPE-7 | 7 BINARY VARYING: length `u32` | `[PROTOCOL Data types]` | done |
| P-TYPE-8 | 8 DATE: precision `u32` | `[PROTOCOL Data types]` | done |
| P-TYPE-9 | 9 TIME: precision `u32` | `[PROTOCOL Data types]` | done |
| P-TYPE-10 | 10 TIME WITH TIME ZONE: precision `u32` | `[PROTOCOL Data types]` | done |
| P-TYPE-11 | 11 TIMESTAMP: precision `u32` | `[PROTOCOL Data types]` | done |
| P-TYPE-12 | 12 TIMESTAMP WITH TIME ZONE: precision `u32` | `[PROTOCOL Data types]` | done |
| P-TYPE-13 | 13 INTERVAL: start field, end field, leading precision, fractional precision, each `u32`; fields 0 YEAR, 1 MONTH, 2 DAY, 3 HOUR, 4 MINUTE, 5 SECOND | `[PROTOCOL Data types]` | done |
| P-TYPE-14 | 14 BOOLEAN: nothing | `[PROTOCOL Data types]` | done |
| P-TYPE-15 | 15 DECFLOAT: precision `u32` | `[PROTOCOL Data types]` | done |
| P-TYPE-16 | 16 array: maximum cardinality `u32`, then the element type | `[PROTOCOL Data types]` | done |
| P-TYPE-17 | 17 row: a list of each field's name, then its type | `[PROTOCOL Data types]` | done |
| P-TYPE-18 | 18 CHARACTER LARGE OBJECT: length `u64`, units `u8` | `[PROTOCOL Data types]` | done |
| P-TYPE-19 | 19 BINARY LARGE OBJECT: length `u64`, units `u8` | `[PROTOCOL Data types]` | done |
| P-TYPE-22 | 22 multiset: the element type | `[PROTOCOL Data types]` | done |
| P-TYPE-23 | 23 structured type: its schema and name; its proper supertypes, each schema and name | `[PROTOCOL Data types]` | done |
| P-TYPE-24 | 24 reference type: the referenced type's names; scoped `u8`, and if 1 the scope's schema and name | `[PROTOCOL Data types]` | done |
| P-TYPE-25 | 25 JSON: nothing | `[PROTOCOL Data types]` | done |
| P-TYPE-26 | 26 XML: primary modifier `u8` (DOCUMENT, CONTENT, SEQUENCE), secondary `u8` (UNTYPED, ANY, XMLSCHEMA); of XMLSCHEMA, the schema's schema and name, its namespace and its element | `[PROTOCOL Data types]` | done |
| P-TYPE-27 | 27 UUID: nothing | `[PROTOCOL Data types]` | done |
| P-TYPE-100 | A distinct type written as its source type | `[PROTOCOL Data types]` | done |
| P-TYPE-101 | A plug-in's type the client does not have read by its name, its values shown by their text | `[PROTOCOL Data types]` | done |

### Values

| ID | Row | Citation | Status |
|---|---|---|---|
| P-VAL-0 | 0 null: nothing | `[PROTOCOL Values]` | done |
| P-VAL-1 | 1 character string: string, of a CHARACTER or a CHARACTER VARYING column alike | `[PROTOCOL Values]` | done |
| P-VAL-2 | 2 exact number: units `i128`, then scale `u32`, units divided by ten to the scale; at the limits of `i128` and of scale | `[PROTOCOL Values]` | done |
| P-VAL-3 | 3 approximate number: an IEEE 754 double's bits, `u64`; NaN and -0.0 kept | `[PROTOCOL Values]` | done |
| P-VAL-4 | 4 a plug-in's value: its type's name, its text, its bytes | `[PROTOCOL Values]` | done |
| P-VAL-6 | 6 binary string: bytes | `[PROTOCOL Values]` | done |
| P-VAL-8 | 8 date, written as a timestamp | `[PROTOCOL Values]` | done |
| P-VAL-9 | 9 time, written as a timestamp | `[PROTOCOL Values]` | done |
| P-VAL-11 | 11 timestamp: zoned `u8`; precision `u8`; the displacement in minutes, an `i16` in the low half of a `u32`, -12:59 to +14:00; the instant, microseconds in UTC, `i64 as u64` | `[PROTOCOL Values]` | done |
| P-VAL-13 | 13 interval: its qualifier as the INTERVAL type writes it, then units `i128`, months or microseconds; every qualifier | `[PROTOCOL Values]` | done |
| P-VAL-14 | 14 truth value: `u8`, 0 false, 1 true; unknown as null | `[PROTOCOL Values]` | done |
| P-VAL-15 | 15 decimal floating point: coefficient `i128`, then exponent `i32 as u32` | `[PROTOCOL Values]` | done |
| P-VAL-16 | 16 array: a list of values, nested | `[PROTOCOL Values]` | done |
| P-VAL-17 | 17 row: a list of values, one for each field | `[PROTOCOL Values]` | done |
| P-VAL-20 | 20 large object, whole: kind `u8` (0 character, 1 binary), then its octets | `[PROTOCOL Values]` | done |
| P-VAL-21 | 21 large object, by locator: kind `u8`, locator `u32`, its octets `u64`, its characters `u64` | `[PROTOCOL Values]` | done |
| P-VAL-22 | 22 multiset: a list of values, in no set order | `[PROTOCOL Values]` | done |
| P-VAL-23 | 23 structured value: its most specific type's schema and name, then its attributes | `[PROTOCOL Values]` | done |
| P-VAL-24 | 24 reference: bytes | `[PROTOCOL Values]` | done |
| P-VAL-25 | 25 JSON: bytes, the binary tree of Turborel's RULES.md D89, read to the language's JSON value or text and written from one; its nodes are the P-JSON rows | `[PROTOCOL Values]` | done |
| P-VAL-26 | 26 XML: its serialization as CONTENT, string | `[PROTOCOL Values]` | done |
| P-VAL-27 | 27 UUID: bytes, a count of 16, then the 16 octets | `[PROTOCOL Values]` | done |
| P-VAL-100 | A value's tag says how it is written, not its column's type: CHARACTER VARYING written with tag 1 | `[PROTOCOL Values]` | done |
| P-VAL-101 | A datetime's zoned byte 1 for a type WITH TIME ZONE; without a zone, the displacement the value is shown in | `[PROTOCOL Values]` | done |
| P-VAL-102 | A large object of at most SERVER.LOB_INLINE_BYTES, 64 KiB by default, read whole; a longer one by its locator, valid until its transaction ends | `[PROTOCOL Values]` | done |
| P-VAL-103 | A large object sent whole, or as a locator the client made with Lob requests | `[PROTOCOL Values]` | done |
| P-TAG-18 | No value has tag 18 or 19, the large object types' tags; a value of either tag fails the connection, as a large object's value is tag 20 or 21 | `[PROTOCOL Values]` | done |

### JSON values

The page's section JSON values, from b40bd830, sets these rows out;
they follow Turborel's RULES.md D89 and `src/json/binary.rs`.

| ID | Row | Citation | Status |
|---|---|---|---|
| P-JSON-0 | Node 0 null | `[PROTOCOL Values]` | done |
| P-JSON-1 | Node 1 false | `[PROTOCOL Values]` | done |
| P-JSON-2 | Node 2 true | `[PROTOCOL Values]` | done |
| P-JSON-3 | Node 3 integer: `i64` | `[PROTOCOL Values]` | done |
| P-JSON-4 | Node 4 decimal: units `i64`, scale `u8` | `[PROTOCOL Values]` | done |
| P-JSON-5 | Node 5 wide decimal: units `i128`, scale `u32` | `[PROTOCOL Values]` | done |
| P-JSON-6 | Node 6 decimal floating point: coefficient `i128`, exponent `i32` | `[PROTOCOL Values]` | done |
| P-JSON-7 | Node 7 approximate: `f64` bits | `[PROTOCOL Values]` | done |
| P-JSON-8 | Node 8 string: octets `u32`, UTF-8 | `[PROTOCOL Values]` | done |
| P-JSON-9 | Node 9 datetime: moment `u8` (date, time, timestamp), UTC `i64`, zone minutes `i16`, zoned `u8`, precision `u8` | `[PROTOCOL Values]` | done |
| P-JSON-10 | Node 10 array: count `u32`, size `u32`, an offset `u32` of each element, the elements | `[PROTOCOL Values]` | done |
| P-JSON-11 | Node 11 object: count `u32`, size `u32`, an offset `u32` of each member in key order, the members in written order, each key and value | `[PROTOCOL Values]` | done |
| P-JSON-100 | A document: a version octet, 1, then its root node; another version refused | `[PROTOCOL Values]` | done |
| P-JSON-101 | An object's directory sorted by key octets, members of one key in written order; written order kept | `[PROTOCOL Values]` | done |
| P-JSON-102 | Limits: arrays and objects nest at most 128 deep, a document is at most 256 MiB; a damaged document or another version refused (SQLCODE -916 at the server) | `[PROTOCOL Values]` | done |
| P-JSON-103 | An exact number written in the narrowest of its three nodes, and a decimal keeping the scale it was written with: 1.50 is units 150, scale 2 | `[PROTOCOL Values]` | done |

### Declared types

| ID | Row | Citation | Status |
|---|---|---|---|
| P-DECL-1 | Granted `declared-types`, a Prepared or Description of one column or more ends with tail 19, in the columns' order; not granted, the columns alone, byte for byte as before | `[PROTOCOL Declared types]` | done |
| P-DECL-2 | Each column's name as the Information Schema's DATA_TYPE gives it, and its whole type as SQL writes it | `[PROTOCOL Declared types]` | done |
| P-DECL-3 | The page's table: SMALLINT, INTEGER, BIGINT, DECIMAL(9,2), NUMERIC(5) as NUMERIC(5,0), REAL, DOUBLE PRECISION, FLOAT(20) as FLOAT(24), a distinct type as USER-DEFINED with its name, INTEGER ARRAY[3] as ARRAY | `[PROTOCOL Declared types]` | done |
| P-DECL-4 | Values written by their own tags whether or not it is granted; the tag tells how to read a value, the declared type what the column shows | `[PROTOCOL Declared types]` | done |

### Parameter modes

| ID | Row | Citation | Status |
|---|---|---|---|
| P-CALLED-1 | Granted `parameter-modes`, a Prepared of a CALL of an SQL-invoked procedure ends with tail 20: the procedure's specific schema and name, then every ? in written order, OUT ones too; not granted, no tail 20 | `[PROTOCOL Parameter modes]` | done |
| P-CALLED-2 | Each ? carries its parameter's mode (1 IN, 2 INOUT, 4 OUT), its ordinal position from 1, and its type; several ? of one IN argument each carry that parameter's mode and position | `[PROTOCOL Parameter modes]` | done |
| P-CALLED-3 | A Prepared of another statement, or of a procedure written in Rust, has no tail 20, and each of its parameters is IN | `[PROTOCOL Parameter modes]` | done |
| P-CALLED-4 | A mode of another code, or a position of 0, fails the connection (SQLCODE -919, SQLSTATE 08006) | `[PROTOCOL Parameter modes]` | done |

### Debugger

| ID | Row | Citation | Status |
|---|---|---|---|
| P-DEBUG-1 | Granted `debugger` *(extension)*, Debug 'V' is sent: identify, attach a connection ID u64, detach, break (kind, schema, name, line, optional condition), clear a number, breakpoints, resume a pause's number u64 then an action, interrupt, stack, text (kind, schema, name) | `[PROTOCOL Debug 'V']` | done |
| P-DEBUG-2 | Debugged 'V' read: a connection ID, a breakpoint, a count of breakpoints, a stack (paused flag, then the pause), or a text (schema, specific name, text); Attach, Detach, Clear, Resume and Interrupt answered by a Complete | `[PROTOCOL Debug 'V']` | done |
| P-DEBUG-3 | Event 'W' read wherever a reply is read, only between requests and never ending one: paused (pause number u64, reason, breakpoint number, failed flag and error, frames outermost first), timed out, cancelled, ended | `[PROTOCOL Debug 'V']` | done |
| P-DEBUG-4 | A frame read whole: origin (kind, schema, specific name, schema, name) if it has one, visible flag, place, line and column if given, parameters and variables (name, type as SQL writes it, value), cursors (name, open flag, query) | `[PROTOCOL Debug 'V']` | done |
| P-DEBUG-5 | Refusals keep the session: an ID not seen 08003; a breakpoint in a routine without DEBUG 42000 (SQLCODE -104); an action the target's state does not allow TBD01 (SQLCODE -910) | `[PROTOCOL Debug 'V']` | done |
| P-DEBUG-6 | The 21 debugger samples of the sample-frames file decoded and encoded to what their meanings say | `[PROTOCOL Debug 'V']` | done |
| P-DEBUG-7 | Resume names the pause it answers, the number its Event and its stack give; a Resume of another pause, or a second Resume of one, refused with TBD01, nothing changed | `[PROTOCOL Debug 'V']` | done |
| P-DEBUG-8 | A pause numbered from 1; a breakpoint's condition judged by the target where it is hit, nothing paused or told where it is false; one that cannot be judged pauses with failed set to its error's text, SQLCODE and SQLSTATE first | `[PROTOCOL Debug 'V']` | done |
| P-DEBUG-9 | Text (sub-kind 9) names a routine or trigger as Break does, answered by Debugged text (sub-kind 4) with its specific name and the whole text of its definition, as ROUTINES.ROUTINE_TEXT shows it; a breakpoint's line and a frame's place count in it; refused with 42000 (SQLCODE -104) without DEBUG | `[PROTOCOL Debug 'V']` | done |
| P-DEBUG-10 | Detach lets a paused target go before it is answered, so another connection may attach at once; a debugger its target's end detached may send Detach once more, and it succeeds | `[PROTOCOL Debug 'V']` | done |

### Composite fields

| ID | Row | Citation | Status |
|---|---|---|---|
| P-COMP-1 | row: a list of values | `[PROTOCOL Composite fields]` | done |
| P-COMP-2 | column: named flag; its name, if named; data type; not null flag | `[PROTOCOL Composite fields]` | done |
| P-COMP-3 | parameter: varying flag, 1 where the server gives CHARACTER VARYING of the longest length; data type | `[PROTOCOL Composite fields]` | done |
| P-COMP-4 | failure: SQLCODE `i32 as u32`; SQLSTATE, 5 characters; message; cited flag and the rule; placed flag and the position, in characters; active flag; tail 7 to 15 | `[PROTOCOL Composite fields]` | done |

### The tail

| ID | Row | Citation | Status |
|---|---|---|---|
| P-TAIL-1 | 1 attributes, on Hello, Query and Execute: a count, then each name and value | `[PROTOCOL The tail]` | done |
| P-TAIL-2 | 2 multi, on Query | `[PROTOCOL The tail]` | done |
| P-TAIL-3 | 3 cursor, `u32`, on Execute, Fetch and Close | `[PROTOCOL The tail]` | done |
| P-TAIL-4 | 4 position, `u64`, on Complete | `[PROTOCOL The tail]` | done |
| P-TAIL-5 | 5 more, on Complete | `[PROTOCOL The tail]` | done |
| P-TAIL-6 | 6 rows, `u64`, on Complete | `[PROTOCOL The tail]` | done |
| P-TAIL-7 | 7 severity, on a failure and Notice | `[PROTOCOL The tail]` | done |
| P-TAIL-8 | 8 detail, on a failure and Notice | `[PROTOCOL The tail]` | done |
| P-TAIL-9 | 9 hint, on a failure and Notice | `[PROTOCOL The tail]` | done |
| P-TAIL-10 | 10 context, on a failure and Notice | `[PROTOCOL The tail]` | done |
| P-TAIL-11 | 11 schema, on a failure and Notice | `[PROTOCOL The tail]` | done |
| P-TAIL-12 | 12 table, on a failure and Notice | `[PROTOCOL The tail]` | done |
| P-TAIL-13 | 13 column, on a failure and Notice | `[PROTOCOL The tail]` | done |
| P-TAIL-14 | 14 data type, on a failure and Notice | `[PROTOCOL The tail]` | done |
| P-TAIL-15 | 15 constraint, on a failure and Notice | `[PROTOCOL The tail]` | done |
| P-TAIL-16 | 16 generated, a list of strings, on Complete | `[PROTOCOL The tail]` | done |
| P-TAIL-17 | 17 conditions, a list of failures as bytes, on Complete | `[PROTOCOL The tail]` | done |
| P-TAIL-18 | 18 time, total, queued and locks, each `u64`, on Complete | `[PROTOCOL The tail]` | done |
| P-TAIL-19 | 19 declared: a count `u32`, then each column's type name and its type as SQL writes it, strings, on Prepared and Description | `[PROTOCOL The tail]` | done |
| P-TAIL-21 | 21 database, a string, on Hello | `[PROTOCOL The tail]` | done |
| P-TAIL-22 | 22 role, a string, on Hello and ChangeUser | `[PROTOCOL The tail]` | done |
| P-TAIL-23 | 23 scroll, nothing, on Execute | `[PROTOCOL The tail]` | done |
| P-TAIL-24 | 24 orientation, a byte, then of 4 and 5 an `i64 as u64`, on Fetch | `[PROTOCOL The tail]` | done |
| P-TAIL-100 | Tags in increasing order; a tag the message does not take, or one not past the last, fails the connection | `[PROTOCOL The tail]` | done |
| P-TAIL-101 | A field written only where its capability was granted; a message with an empty tail is its first form exactly | `[PROTOCOL The tail]` | done |
| P-TAIL-102 | At most 32 attributes, a name of 1 to 64 bytes, a value of at most 1024; more fails the connection | `[PROTOCOL The tail]` | done |

### Opening a connection

| ID | Row | Citation | Status |
|---|---|---|---|
| P-OPEN-1 | A connection's first message is Hello, or Cancel | `[PROTOCOL Opening a connection]` | done |
| P-OPEN-2 | Challenge and Answer, step by step, until the server accepts or refuses | `[PROTOCOL Opening a connection]` | done |
| P-OPEN-3 | Refused: an Error, and the server closes | `[PROTOCOL Opening a connection]` | done |
| P-OPEN-4 | Accepted: a Status for each session setting, with `status`, then Ready | `[PROTOCOL Opening a connection]` | done |
| P-OPEN-5 | The capabilities granted read from Ready, those asked for that the server has, in the table's order | `[PROTOCOL Opening a connection]` | done |
| P-OPEN-6 | Ready at login never compressed; compression begins after it | `[PROTOCOL Opening a connection]` | done |
| P-OPEN-7 | A version other than 1 refused (SQLSTATE 08004) | `[PROTOCOL Opening a connection]` | done |
| P-OPEN-8 | A user name not an identifier, or a mechanism not served, refused before any exchange (SQLSTATE 28000) | `[PROTOCOL Opening a connection]` | done |
| P-OPEN-9 | Accepted, the session begins with the user's default role; one granted no more is passed over, told with `notices` by a Notice of 01T03, severity WARNING, before Ready | `[PROTOCOL Opening a connection]` | done |
| P-OPEN-10 | A refusal before Hello, one Error with no tail (08004 past SERVER.MAX_CONNECTIONS): a client whose Hello cannot be written reads one frame, and reports it if it is an Error | `[PROTOCOL Opening a connection]` | done |
| P-OPEN-11 | SQLSTATE 08T01, SQLCODE -919, not to be retried: given whole as the server told it, the same server never tried again on the driver's own, no next host tried; at login in place of Ready, or in reply to a session's next request | `[PROTOCOL Opening a connection]` | done |

### Mechanisms

| ID | Row | Citation | Status |
|---|---|---|---|
| P-MECH-1 | `trust`, accepted at once | `[PROTOCOL Mechanisms]` | done |
| P-MECH-2 | `password`, the password's UTF-8, only over TLS, a Unix socket or a named pipe | `[PROTOCOL Mechanisms]` | done |
| P-MECH-3 | `certificate`, by the TLS client certificate's common name | `[PROTOCOL Mechanisms]` | done |
| P-MECH-4 | `scram-sha-256`: client-first in Hello, server-first, client-final, server-final, an empty Answer (RFC 5802, RFC 7677) | `[PROTOCOL Mechanisms]` | done |
| P-MECH-5 | The server's SCRAM signature checked before the last, empty Answer | `[PROTOCOL Mechanisms]` | done |
| P-MECH-6 | `scram-sha-256-plus` bound by `tls-exporter`, as its GS2 header names | `[PROTOCOL Mechanisms]` | done |
| P-MECH-7 | `scram-sha-256-plus` bound by `tls-server-end-point`, as its GS2 header names | `[PROTOCOL Mechanisms]` | done |

### Capabilities

| ID | Row | Citation | Status |
|---|---|---|---|
| P-CAP-1 | `notices` | `[PROTOCOL Capabilities]` | done |
| P-CAP-2 | `status` | `[PROTOCOL Capabilities]` | done |
| P-CAP-3 | `diagnostics` | `[PROTOCOL Capabilities]` | done |
| P-CAP-4 | `describe` | `[PROTOCOL Capabilities]` | done |
| P-CAP-5 | `cursors` | `[PROTOCOL Capabilities]` | done |
| P-CAP-6 | `ping` | `[PROTOCOL Capabilities]` | done |
| P-CAP-7 | `reset` | `[PROTOCOL Capabilities]` | done |
| P-CAP-8 | `change-user` | `[PROTOCOL Capabilities]` | done |
| P-CAP-9 | `query-attributes` | `[PROTOCOL Capabilities]` | done |
| P-CAP-10 | `connection-attributes` | `[PROTOCOL Capabilities]` | done |
| P-CAP-11 | `multi-statement` | `[PROTOCOL Capabilities]` | done |
| P-CAP-12 | `compression` | `[PROTOCOL Capabilities]` | done |
| P-CAP-13 | `commit-position` | `[PROTOCOL Capabilities]` | done |
| P-CAP-14 | `copy` | `[PROTOCOL Capabilities]` | done |
| P-CAP-15 | `row-counts` | `[PROTOCOL Capabilities]` | done |
| P-CAP-16 | `generated-values` | `[PROTOCOL Capabilities]` | done |
| P-CAP-17 | `fetch-ends` | `[PROTOCOL Capabilities]` | done |
| P-CAP-18 | `conditions` | `[PROTOCOL Capabilities]` | done |
| P-CAP-19 | No request or tail field of a capability not granted is sent | `[PROTOCOL Capabilities]` | done |
| P-CAP-20 | `declared-types`: a Prepared and a Description carry each column's declared type, tail 19 | `[PROTOCOL Capabilities]` | done |
| P-CAP-21 | `parameter-modes`: a Prepared of a CALL carries its procedure and each ?'s mode and position, tail 20 | `[PROTOCOL Capabilities]` | done |
| P-CAP-22 | `debugger` *(extension)*: the request Debug, its answer Debugged, and the Event sent unasked | `[PROTOCOL Capabilities]` | done |
| P-CAP-23 | `columns` *(extension)*: the request CopyColumns, a copy's rows by column as text, with `copy` | `[PROTOCOL Capabilities]` | done |
| P-CAP-24 | `database` *(extension)*: asked to say Hello names its database, tag 21, which every server of the release reads, granted or not | `[PROTOCOL Capabilities]` | done |
| P-CAP-25 | `role` *(extension)*: asked to say Hello and ChangeUser name the role the session sets, tag 22, which every server of the release reads, granted or not | `[PROTOCOL Capabilities]` | done |
| P-CAP-26 | `scroll` *(extension)*: a query's cursor opened scrollable, tag 23 on Execute, and moved by a Fetch's orientation, tag 24 | `[PROTOCOL Capabilities]` | done |
| P-CAP-27 | `range` *(extension)*: asked in every Hello, whether or not the settings name a range; a Hello that does not ask is served alike by every node, whatever bounds its range keeps (Turborel's RULES.md D3610, D3619) | `[PROTOCOL Capabilities]` | done |

### The end of a connection

| ID | Row | Citation | Status |
|---|---|---|---|
| P-END-1 | The server closes each connection the same way after its last reply, a refusal's Error before or after Hello, a fatal Error, the Error ending a session, or nothing after Terminate or Cancel: its side shut down, what the client still sends read for up to 64 KiB or one second, then closed; the client reads the last reply, then the end of the stream, before it takes the connection as gone, and closes its side | `[PROTOCOL The end of a connection]` | done |
| P-END-2 | Terminate with requests pipelined behind it: the session's end read as the stream ends, no request after it answered, the Terminate itself not failing | `[PROTOCOL The end of a connection]` | done |
| P-END-3 | An Error that fails the connection with requests pipelined behind it reported as the server sent it, not as 08006, each request after it failing as lost by that Error | `[PROTOCOL The end of a connection]` | done |
| P-END-4 | A server that takes TCP over TLS alone refuses a client in the clear before Hello with one Error, read before the end of the stream and reported | `[PROTOCOL The end of a connection]` | done |

### Requests

| ID | Row | Citation | Status |
|---|---|---|---|
| P-REQ-1 | A request sent before the last one is answered, the replies read in turn, in order | `[PROTOCOL Requests]` | done |
| P-REQ-2 | Every request but Hello, Answer and Cancel sent only after Ready | `[PROTOCOL Requests]` | done |

### Hello 'H'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-HELLO-1 | Hello: version 1, user, mechanism, initial bytes, capabilities, tail 1 attributes | `[PROTOCOL Hello 'H']` | done |
| P-HELLO-2 | Connection attributes in Hello, which every server reads, granted or not | `[PROTOCOL Hello 'H']` | done |
| P-HELLO-3 | Tag 21 names the database, read as an identifier; none is the server's default; one the server does not serve refused before the user is proved (SQLSTATE 08004), the connection closed | `[PROTOCOL Hello 'H']` | done |
| P-HELLO-4 | Tag 22 names the role the session sets as SET ROLE would, over the user's default role, before Ready; one that is none or granted neither to the user nor to PUBLIC refuses the login (SQLSTATE 0P000), the connection closed | `[PROTOCOL Hello 'H']` | done |

### Answer 'A'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-ANSWER-1 | Answer: bytes, the client's answer to a Challenge | `[PROTOCOL Answer 'A']` | done |

### Query 'Q'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-QUERY-1 | Query: sql, ends flag, tail 1 attributes, 2 multi | `[PROTOCOL Query 'Q']` | done |
| P-QUERY-2 | A query answered by Description, Rows and Complete; another statement by Complete; a failure by Error | `[PROTOCOL Query 'Q']` | done |
| P-QUERY-3 | A query that returns no row completes with SQLCODE 100, SQLSTATE 02000 | `[PROTOCOL Query 'Q']` | done |
| P-QUERY-4 | `ends`: committed as the statement succeeds, rolled back as it fails, the reply saying no transaction is active; a failing commit's Error in place of the Complete | `[PROTOCOL Query 'Q']` | done |
| P-QUERY-5 | A result that sent a locator keeps its transaction | `[PROTOCOL Query 'Q']` | done |
| P-QUERY-6 | With tag 2, several statements run one by one, `ends` applying to each, tag 5 on each Complete but the last, the first failure's Error ending the replies; text of no statement, one Complete | `[PROTOCOL Query 'Q']` | done |
| P-QUERY-7 | A statement that fails before its first batch is sent is answered by its Error alone, with no Description or Rows; its notices and Status still come, as do an earlier pipelined request's replies. Once a batch has gone, Rows stream and an Error may follow them (D42) | `[PROTOCOL Query 'Q']` | done |

### Prepare 'P'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-PREP-1 | Prepare: the client's number, sql; answered by Prepared or Error, replacing one of that number | `[PROTOCOL Prepare 'P']` | done |
| P-PREP-2 | A statement whose cursor is open not replaced (SQLSTATE 24000) | `[PROTOCOL Prepare 'P']` | done |

### Execute 'E'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-EXEC-1 | Execute: statement, values, rows (0 for all), ends flag, tail 1 attributes, 3 cursor | `[PROTOCOL Execute 'E']` | done |
| P-EXEC-2 | A query's rows in Rows with no Description, then Suspended if the cursor has more, else Complete, the cursor closed | `[PROTOCOL Execute 'E']` | done |
| P-EXEC-3 | `ends` as a Query's; a cursor left open keeps the transaction, ended with it under `fetch-ends` | `[PROTOCOL Execute 'E']` | done |
| P-EXEC-4 | Cursor 0 unless tag 3 names another, with `cursors`; one already open fails (SQLSTATE 24000) | `[PROTOCOL Execute 'E']` | done |
| P-EXEC-5 | A CALL with a `?` for an OUT or INOUT parameter first sends one Rows reply of one row, of the columns Prepared gave, each such parameter's value once the procedure ran | `[PROTOCOL Execute 'E']` | done |
| P-EXEC-6 | "A transaction's end closes every cursor opened in it, scrollable or not, whatever ends it. That is COMMIT, ROLLBACK, a request that ends it, an autocommit's end or a cursor's with `fetch-ends`. The protocol has no cursor held past a commit. A Fetch of a cursor so closed fails (SQLSTATE 24000), saying the cursor was closed when its transaction ended, and a Close of it fails as of a cursor not open. An Execute of its statement opens the cursor anew, with no Close before it." (Turborel's RULES.md D3680) | `[PROTOCOL Execute 'E']` | done |
| P-SCROLL-1 | With `scroll`, Execute's tag 23 opens a query's cursor scrollable: read-only, its first rows sent as any cursor's, open past its last row until Close or the transaction's end; tag 23 of a statement not a query left aside; with `fetch-ends`, an Execute that ends the transaction ends it at the cursor's Close alone | `[PROTOCOL Execute 'E']` | done |

### Fetch 'F'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-FETCH-1 | Fetch: statement, rows, tail 3 cursor; Suspended if more, else Complete | `[PROTOCOL Fetch 'F']` | done |
| P-FETCH-2 | A cursor not open fails (SQLSTATE 24000) | `[PROTOCOL Fetch 'F']` | done |
| P-SCROLL-2 | With `scroll`, Fetch's tag 24 moves a scrollable cursor first by its orientation, 1 PRIOR, 2 FIRST, 3 LAST, 4 ABSOLUTE J, 5 RELATIVE J (J negative counting from the last, or back), and the row moved to is the first sent; a Fetch without tag 24 moves NEXT | `[PROTOCOL Fetch 'F']` | done |
| P-SCROLL-3 | A move before the first row or after the last finds none, the cursor left there and open, answered by Complete, of no data (SQLSTATE 02000) if no row was sent; Suspended says the last move found a row; a failed Fetch leaves the cursor where it was | `[PROTOCOL Fetch 'F']` | done |
| P-SCROLL-4 | A scrollable cursor's Complete counts and times its own Fetch alone; tag 24 of a cursor not scrollable fails (SQLSTATE 42000), the cursor left open as it was; the sample frames execute-scroll, fetch-prior and fetch-absolute encoded byte for byte | `[PROTOCOL Fetch 'F']` | done |

### Close 'C'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-CLOSE-1 | Close: statement, tail 3 cursor; answered by Complete, or Error if not open | `[PROTOCOL Close 'C']` | done |

### Deallocate 'D'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-DEALLOC-1 | Deallocate: statement; answered by Complete; none such (SQLSTATE 26000), or a cursor of it open (24000), fails | `[PROTOCOL Deallocate 'D']` | done |

### Lob 'L', the request

| ID | Row | Citation | Status |
|---|---|---|---|
| P-LOB-1 | 0 read: locator, from, count, characters flag; answered by a Lob reply of data | `[PROTOCOL Lob 'L']` | done |
| P-LOB-2 | 1 create: kind; answered by a Lob reply of a locator | `[PROTOCOL Lob 'L']` | done |
| P-LOB-3 | 2 append: locator, bytes, a character free to split between appends; answered by Complete. A character LOB's octets checked as UTF-8 as each Append comes: one that is not refused with 22021 by its Append, every later Append and its use refused; one ending within a character refused, 22021, where used | `[PROTOCOL Lob 'L']` | done |
| P-LOB-4 | 3 free: locator; answered by Complete | `[PROTOCOL Lob 'L']` | done |
| P-LOB-5 | 4 hold: locator, kept past its transaction's commit; answered by Complete | `[PROTOCOL Lob 'L']` | done |

### Cancel 'Z'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-CANCEL-1 | Cancel: the key Ready gave, the first and only message of a connection of its own, closed with no reply | `[PROTOCOL Cancel 'Z']` | done |
| P-CANCEL-2 | The statement cancelled fails with SQLCODE -920, SQLSTATE TB920 | `[PROTOCOL Cancel 'Z']` | done |

### Terminate 'X'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-TERM-1 | Terminate: the session ends, its transaction as SESSION.COMMIT_AT_END says; a failing commit's Error before the close | `[PROTOCOL Terminate 'X']` | done |

### Describe 'Y'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-DESC-1 | Describe a prepared statement, cursor 0, answered by Prepared | `[PROTOCOL Describe 'Y']` | done |
| P-DESC-2 | Describe an open cursor, answered by Description | `[PROTOCOL Describe 'Y']` | done |

### Ping 'G'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-PING-1 | Ping, answered by Pong, at any point after Ready, during a copy too | `[PROTOCOL Ping 'G']` | done |

### Reset 'W'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-RESET-1 | Reset: the transaction rolled back; prepared statements, cursors, a copy, temporary tables and settings gone; the authentication and cancel key kept | `[PROTOCOL Reset 'W']` | done |
| P-RESET-2 | Its replies: Notice 01T01 if a transaction was active, with `notices`; a Status of each setting, with `status`; a Complete saying no transaction is active | `[PROTOCOL Reset 'W']` | done |
| P-RESET-3 | The session begins again with the user's default role, then the role Hello or the last ChangeUser named; a default role passed over told by Notice 01T03; a named role granted no more refuses the Reset (SQLSTATE 0P000), the connection closed | `[PROTOCOL Reset 'W']` | done |

### ChangeUser 'U'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-CHUSER-1 | ChangeUser: user, mechanism, initial bytes, then the same Challenge and Answer steps as Hello's | `[PROTOCOL ChangeUser 'U']` | done |
| P-CHUSER-2 | Accepted: the session renewed as by Reset, under a new cancel key; the Notice and Statuses, then Ready with the same capabilities | `[PROTOCOL ChangeUser 'U']` | done |
| P-CHUSER-3 | "Refused, it fails the connection." Whatever the refusal's SQLSTATE, of class 28, 0P000 for a role or any other, the driver takes the connection as lost after it | `[PROTOCOL ChangeUser 'U']` | done |
| P-CHUSER-4 | The new session begins with the new user's default role, not the role Hello named; with `role`, tag 22 names a role for it, refused with 0P000 as Hello's is, which fails the connection; a Reset after sets that role | `[PROTOCOL ChangeUser 'U']` | done |

### CopyIn 'I'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-COPYIN-1 | CopyIn: table, columns (none for every column), ends flag; no reply | `[PROTOCOL CopyIn 'I']` | done |
| P-COPYIN-2 | Until CopyEnd, only CopyData, CopyColumns, CopyEnd and Ping sent | `[PROTOCOL CopyIn 'I']` | done |

### CopyData 'J'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-COPYDATA-1 | CopyData: a list of rows, as many at a time as the client likes; no reply | `[PROTOCOL CopyData 'J']` | done |

### CopyColumns 'O'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-COPYCOL-1 | CopyColumns, of a client granted `columns` and `copy`: rows u32, then of each of the copy's columns in order its null bits, its ends and its text; no reply | `[PROTOCOL CopyColumns 'O']` | done |
| P-COPYCOL-2 | Each column `(rows + 7) / 8` bytes of null bits, row 0 the low bit of the first byte, every bit past the last row clear | `[PROTOCOL CopyColumns 'O']` | done |
| P-COPYCOL-3 | An end for each row, never falling, a null cell's where the cell before it ends, the last the length of the text; a frame of rows has at least one column | `[PROTOCOL CopyColumns 'O']` | done |
| P-COPYCOL-4 | Each cell taken as its text would be in CopyData, cast and assigned as INSERT assigns, so one too long fails rather than being cut | `[PROTOCOL CopyColumns 'O']` | done |
| P-COPYCOL-5 | CopyData and CopyColumns mixed in one copy | `[PROTOCOL CopyColumns 'O']` | done |

### CopyEnd 'N'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-COPYEND-1 | CopyEnd: abandon flag; answered by a Complete whose tag 6 counts the rows inserted, whatever was granted, or by the copy's Error | `[PROTOCOL CopyEnd 'N']` | done |
| P-COPYEND-2 | All or nothing: a failure kept until CopyEnd, its detail naming the row, as `row 7 of the copy` | `[PROTOCOL CopyEnd 'N']` | done |
| P-COPYEND-3 | `abandon` 1 undoes every row, the Complete counting none | `[PROTOCOL CopyEnd 'N']` | done |
| P-COPYEND-4 | A copy whose `ends` is 1 committed as it succeeds, rolled back otherwise; another run under a savepoint of its own | `[PROTOCOL CopyEnd 'N']` | done |

### Challenge 'C'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-CHAL-1 | Challenge: bytes, the next step of an exchange | `[PROTOCOL Challenge 'C']` | done |

### Ready 'R'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-READY-1 | Ready: authorization, key (16 bytes), capabilities, server | `[PROTOCOL Ready 'R']` | done |
| P-READY-2 | The cancel key kept as the client's secret | `[PROTOCOL Ready 'R']` | done |

### Prepared 'P'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-PREPD-1 | Prepared: statement, its input parameters in the order of their `?` marks, columns (a query's, or a CALL's output parameters', P-PREPD-2; none of another statement) | `[PROTOCOL Prepared 'P']` | done |
| P-PREPD-2 | Parameters are a statement's inputs alone; a CALL's columns are one for each `?` of an OUT or INOUT parameter, in the procedure's parameter order, named and typed as each; an INOUT `?` is both a parameter and a column | `[PROTOCOL Prepared 'P']` | done |

### Description 'D'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-DESCR-1 | Description: columns, of a Query's rows or an open cursor | `[PROTOCOL Description 'D']` | done |

### Rows 'B'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-ROWS-1 | Rows: a batch of rows, read as it comes | `[PROTOCOL Rows 'B']` | done |

### Suspended 'S'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-SUSP-1 | Suspended: the rows asked for sent, the cursor having more | `[PROTOCOL Suspended 'S']` | done |

### Complete 'K'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-COMPL-1 | Complete: SQLCODE 0 or 100, SQLSTATE, active flag, tail 4, 5, 6, 16, 17, 18 | `[PROTOCOL Complete 'K']` | done |
| P-COMPL-2 | Tag 4, the log position of the commit the statement made | `[PROTOCOL Complete 'K']` | done |
| P-COMPL-3 | Tag 6, the rows a statement changed, or a query's rows in all at its end | `[PROTOCOL Complete 'K']` | done |
| P-COMPL-4 | Tag 16, each identity value an INSERT generated, as SQL writes it, in the order of its rows | `[PROTOCOL Complete 'K']` | done |
| P-COMPL-5 | Tag 17, each condition the statement raised, a failure as bytes, its own tail ending where its length does | `[PROTOCOL Complete 'K']` | done |
| P-COMPL-6 | Tag 18, with `row-counts`, the server's time in microseconds: total, queued, locks | `[PROTOCOL Complete 'K']` | done |

### Error 'E'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-ERROR-1 | Error: a failure, its tail 7 to 15 only with `diagnostics` | `[PROTOCOL Error 'E']` | done |
| P-ERROR-2 | An Error of class 08 but 08003, or of class 28 as the connection is made, ends the connection | `[PROTOCOL Error 'E']` | done |

### Lob 'L', the reply

| ID | Row | Citation | Status |
|---|---|---|---|
| P-LOBR-1 | 0 data: bytes | `[PROTOCOL Lob 'L']` | done |
| P-LOBR-2 | 1 locator: `u32` | `[PROTOCOL Lob 'L']` | done |

### Notice 'N'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-NOTICE-1 | Notice: SQLSTATE, message, tail 7 to 15 with `diagnostics`, before the statement's completion | `[PROTOCOL Notice 'N']` | done |

### Status 'T'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-STATUS-1 | Status: name, value as SQL writes it, empty for a null | `[PROTOCOL Status 'T']` | done |
| P-STATUS-2 | One of each at login and after Reset or ChangeUser; after a statement, one of each it changed; a setting reset told at the database's value | `[PROTOCOL Status 'T']` | done |
| P-STATUS-3 | AUTHORIZATION | `[PROTOCOL Status 'T']` | done |
| P-STATUS-4 | SCHEMA | `[PROTOCOL Status 'T']` | done |
| P-STATUS-5 | READ_ONLY, YES or NO | `[PROTOCOL Status 'T']` | done |
| P-STATUS-6 | SERVER_VERSION | `[PROTOCOL Status 'T']` | done |
| P-STATUS-7 | SERVER_READ_ONLY, YES or NO | `[PROTOCOL Status 'T']` | done |
| P-STATUS-8 | CATALOG, the catalog's name, an identifier of 1 to 128 characters, never empty | `[PROTOCOL Status 'T']` | done |
| P-STATUS-9 | OWNER, YES or NO | `[PROTOCOL Status 'T']` | done |
| P-STATUS-10 | Every setting a session may set for itself, SESSION.TIME_ZONE and TRANSACTION.ISOLATION among them | `[PROTOCOL Status 'T']` | done |
| P-STATUS-11 | At login before Ready, and after Reset or ChangeUser before the reply that ends it, one of each name in the page's table, in its order, then the session's own settings; after a statement only what it changed, before its completion | `[PROTOCOL Status 'T']` | done |

### Pong 'G'

| ID | Row | Citation | Status |
|---|---|---|---|
| P-PONG-1 | Pong, the answer to Ping | `[PROTOCOL Pong 'G']` | done |

### Conversations

| ID | Row | Citation | Status |
|---|---|---|---|
| P-CONV-1 | A statement's replies in their order: Rows, then Notices, then Statuses, then Complete, Error or Suspended | `[PROTOCOL Conversations]` | done |
| P-CONV-2 | A statement under autocommit, one Query with `ends` set | `[PROTOCOL Conversations]` | done |
| P-CONV-3 | A cursor read in parts, its transaction ended by the Fetch with `fetch-ends` | `[PROTOCOL Conversations]` | done |
| P-CONV-4 | A copy | `[PROTOCOL Conversations]` | done |
| P-CONV-5 | A copy whose row breaks a constraint | `[PROTOCOL Conversations]` | done |
| P-CONV-6 | A reset of a session in a transaction | `[PROTOCOL Conversations]` | done |

### Errors and notices

| ID | Row | Citation | Status |
|---|---|---|---|
| P-ERRN-1 | Severity ERROR, FATAL, WARNING or NOTICE | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-2 | A statement's conditions told one way: in Complete with `conditions`, else as Notices with `notices`, else not at all; a failing statement's as Notices | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-3 | The server's own notices always as a Notice | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-4 | SQLSTATE 01T01, Reset or ChangeUser rolled back the transaction, a Notice of severity NOTICE | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-5 | SQLSTATE TBR01, SQLCODE -920, a replica that had not applied REPLICATION.READ_AFTER's position in time | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-6 | A malformed message, a request not granted, a frame too long or a request out of turn fails the connection (SQLCODE -919, SQLSTATE 08006) | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-7 | SQLSTATE 01T03, SQLCODE 0, the user's default role passed over as the session began, a Notice of severity WARNING before Ready | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-8 | SQLSTATE 08T01, SQLCODE -919, the connection refused and not to be retried, while the database is held REFUSED, its message the operator's | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-9 | SQLSTATE 08T02, a login refused while the database is opened again in place (a replica's node starting, deposed or taking over); passes once it is open | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-10 | SQLSTATE 08007, SQLCODE -922, a commit in doubt: its outcome is unknown, so the driver never retries or replays the COMMIT (nor the transaction) on its own, with no failover round, pool retry or transient classification; it is given whole to the application, which decides | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-11 | SQLSTATE TBS01, SQLCODE -917, "A statement on a database kept in a store whose directory a newer opener took, which it learned by a commit or by its look each STORAGE.FENCE_CHECK_MS. Its database serves nothing, not even a read, until it is stopped." (Appendix A): the driver never retries the statement, or any other, on the same connection, and treats the server as gone, as for a member removed from its group; the decision is by SQLSTATE TBS01 alone, never by SQLCODE, as -917 is also every class 25 state, a backup's 25000 refusal of a change among them, whose server is healthy | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-12 | SQLSTATE TBR04, SQLCODE -917, "A statement on a member removed from its replica group, which learned it entered an epoch that does not name it. Its database serves nothing, not even a read, until its server is stopped. A backup's refusal of a change is 25000." (Appendix A): the driver never retries the statement, or any other, on the same connection, and treats the server as gone; the decision is by SQLSTATE TBR04 alone, never by SQLCODE, as -917 is also every class 25 state, a backup's 25000 refusal of a change among them, whose server is healthy | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-13 | Class 40, the transaction rolled back: 40000 "Transaction rollback", 40001 "Transaction rollback: serialization failure", 40002 "Transaction rollback: integrity constraint violation, at commit" (Appendix A): the driver takes the transaction as ended, no longer active, keeps the connection, and never runs the transaction again on its own; where the standard API has a class for a rolled-back or serialization failure, it is raised as that | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-14 | SQLSTATE TB911, "Conflict with another transaction: the statement undone, the transaction going on" (Appendix A): the driver keeps the transaction active and the connection, and never runs the statement again on its own | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-15 | SQLSTATE TB918, "The memory budget is spent, a buffer pool has no frame free, a recursive query takes more iterations than EXECUTOR.MAX_ITERATIONS, or a user runs as many statements as its STATEMENT LIMIT allows" (Appendix A): the statement failed, the connection kept, never run again on the driver's own | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-16 | SQLSTATEs TB910 "The Rust API was misused, or a defect, or a registered vector distance function that breaks its contract; or a change of a replica group ALTER DATABASE refuses, REPLICATION MEMBERS of a database no server can make a group, keeping fewer than half the group's members, rounded up, or adding a member numbered no higher than every number the group has given, and PRIMARY TO of a database kept by no group or while a change of the members or a hand-over is pending (ALTER DATABASE)", TB912 "Refused by the transaction policy", TB914 "A table damaged by a change that could not be undone", TB915 "A file could not be read, written or synced" and TB916 "Stored data failed its checksum or format" (Appendix A): each given whole as the server sent it, never of class 08, the connection kept, never retried | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-17 | Class 25: 25000 "Invalid transaction state", 25001 "Invalid transaction state: active SQL-transaction, of SET ROLE", 25006 "Invalid transaction state: read-only SQL-transaction, of TRUNCATE TABLE and MERGE, and of every change while DATABASE.READ_ONLY is ON; other changes in a READ ONLY transaction are 25000" (Appendix A): given as the server sent it, the connection and the transaction's state as the Error's active flag says, never retried | `[PROTOCOL Errors and notices]` | done |
| P-ERRN-18 | SQLSTATE 28T02, SQLCODE -104, "Invalid authorization specification: a cluster node's certificate binds it, or binds the node asked, to other ranges than the one a request or CLUSTER.RANGES names" (Appendix A), which a statement on a compute node may meet. An Error of class 28 with SQLCODE -919 ends the connection, at login and when the session's user is dropped (28000). A statement's class 28 has another SQLCODE and leaves the connection, as 28T02 and the 28000 of SET SESSION AUTHORIZATION do, so the driver keeps the connection after either (Turborel's RULES.md D3720). It is given whole and never retried on the driver's own, as a certificate does not change by itself | `[PROTOCOL Errors and notices]` | done |

### Sample frames

| ID | Row | Citation | Status |
|---|---|---|---|
| P-FRAMES-1 | Every line of `05-protocol-frames.tsv`, at a pinned commit, read as the page lays it out: direction, name, needs, hex, means | `[PROTOCOL Sample frames]` | done |
| P-FRAMES-2 | Every server frame decoded to what its meaning says, with the capabilities it needs granted | `[PROTOCOL Sample frames]` | done |
| P-FRAMES-3 | Every client frame the driver can send encoded byte for byte as the file holds it | `[PROTOCOL Sample frames]` | done |
| P-FRAMES-4 | A compressed frame's sample inflated to the frame its meaning names | `[PROTOCOL Sample frames]` | done |

### A worked example

| ID | Row | Citation | Status |
|---|---|---|---|
| P-EXAMPLE-1 | The Hello of `trust` as ANN asking for `ping`, 41 bytes | `[PROTOCOL A worked example]` | done |
| P-EXAMPLE-2 | Ping and Pong, a header alone each | `[PROTOCOL A worked example]` | done |
| P-EXAMPLE-3 | The Query of `VALUES 1` with `ends` set | `[PROTOCOL A worked example]` | done |
| P-EXAMPLE-4 | The Rows reply of the exact number 1 | `[PROTOCOL A worked example]` | done |
| P-EXAMPLE-5 | The Complete with an empty tail, and with `row-counts` its tags 6 and 18 | `[PROTOCOL A worked example]` | done |

---

## The client library

From `doc/client/03-library.md`, The Client Library.

### Connecting

| ID | Row | Citation | Status |
|---|---|---|---|
| C-CONN-1 | Connect over TCP | `[CLIENT Connecting]` | done |
| C-CONN-2 | Connect over a Unix socket, or on Windows the named pipe `\\.\pipe\turborel` | `[CLIENT Connecting]` | done |
| C-CONN-3 | Connect to a target, TCP or local, over TLS or not | `[CLIENT Connecting]` | done |
| C-CONN-4 | SCRAM-SHA-256 of a password, refused (SQLSTATE 08006) unless the server proves it knows the user's verifier | `[CLIENT Connecting]` | done |
| C-CONN-5 | SCRAM only over TLS, a Unix socket or a named pipe, unless the program asks for it in the clear | `[CLIENT Connecting]` | done |
| C-CONN-6 | SCRAM-SHA-256-PLUS over TLS: by `tls-exporter` over TLS 1.3, by the server's certificate over TLS 1.2 | `[CLIENT Connecting]` | done |
| C-CONN-7 | A TLS stream the program opened, bound before SCRAM-SHA-256-PLUS | `[CLIENT Connecting]` | done |
| C-CONN-8 | `password`, sent whole, only over TLS, a Unix socket or a named pipe | `[CLIENT Connecting]` | done |
| C-CONN-9 | `certificate`: TLS trusting a PEM file of authorities, presenting a certificate chain and key from two more | `[CLIENT Connecting]` | done |
| C-CONN-10 | `trust` | `[CLIENT Connecting]` | done |
| C-CONN-11 | A password, or SCRAM, refused over plain TCP before connecting (SQLSTATE 28000) | `[CLIENT Connecting]` | done |
| C-CONN-12 | TLS trusting a file's authorities, the platform's, or both; SSL_CERT_FILE and SSL_CERT_DIR | `[CLIENT Connecting]` | done |
| C-CONN-13 | The server's product and the session's authorization identifier, as Ready told them | `[CLIENT Connecting]` | done |
| C-CONN-14 | Terminate: the transaction as SESSION.COMMIT_AT_END says, a failing commit's failure given, a Notice or Status before it read past; on a stream that bounds itself waiting at most the read timeout, else 60 seconds; on a stream given to `open`, as its maker set it | `[CLIENT Connecting]` | done |
| C-CONN-15 | Closing a connection with a transaction open rolls it back first (ROLLBACK, then Terminate), whatever SESSION.COMMIT_AT_END says, as the language's database API expects; an ODBC SQLDisconnect with a manual-commit transaction open is refused, SQLSTATE 25000, and the connection kept | `[CLIENT Connecting]` | done |
| C-CONN-16 | TLS 1.3 alone unless `tls_least_version` is 1.2; the key exchange groups of `tls_key_exchange` offered in its order, where the platform's TLS has them; a bad version or group list refused before any connection (SQLSTATE 08001) | `[CLIENT Connecting]` | done |
| C-CONN-17 | A client certificate chain and key held in memory presented in place of `tls_certificate` and `tls_key`, never written to a file; replaced for the connections made after | `[CLIENT Connecting]` | done |

### Timeouts

| ID | Row | Citation | Status |
|---|---|---|---|
| C-TIME-1 | The connect timeout, for connecting, TLS and each step of the login: 30 seconds by default | `[CLIENT Timeouts]` | done |
| C-TIME-2 | The read timeout, for each read or write after: none by default | `[CLIENT Timeouts]` | done |
| C-TIME-3 | Timeouts of the program's own, and a connection's read timeout changed | `[CLIENT Timeouts]` | done |
| C-TIME-4 | A wait that runs out loses the connection (SQLSTATE 08006), saying the server did not answer in time | `[CLIENT Timeouts]` | done |
| C-TIME-5 | A named pipe bounded only as it is opened | `[CLIENT Timeouts]` | done |
| C-TIME-6 | Replies taken up to 16 MiB, or as many bytes as the program says; a longer one loses the connection | `[CLIENT Timeouts]` | done |
| C-TIME-7 | A stream of the program's own that bounds itself, opened within Timeouts, bounded as they say, its read timeout settable as a connection's | `[CLIENT Timeouts]` | done |
| C-TIME-8 | A wait a signal interrupts (EINTR) made again with the time left of its limit, never the whole timeout again: "A read, a write, an accept or a connect a signal interrupts is made again, and is no failure of a connection" (Turborel's RULES.md D1047), and "A wait a signal interrupts is made again with the time left of its limit, measured from a monotonic clock as it began" (Turborel's RULES.md D1471) | `[CLIENT Timeouts]` | done |

### Running statements

| ID | Row | Citation | Status |
|---|---|---|---|
| C-RUN-1 | Run a statement: a query's columns and rows, or another statement's completion, its SQLCODE and SQLSTATE | `[CLIENT Running statements]` | done |
| C-RUN-2 | A failure: SQLCODE, SQLSTATE, message, the rule it cites apart, its position | `[CLIENT Running statements]` | done |
| C-RUN-3 | A query's rows given a batch at a time, as they come | `[CLIENT Running statements]` | done |
| C-RUN-4 | Every value: exact, approximate, character, binary, datetime, interval, a plug-in's, null | `[CLIENT Running statements]` | done |
| C-RUN-5 | Whether the session's transaction is active, as the server said after the last statement | `[CLIENT Running statements]` | done |
| C-RUN-6 | Cancel from another thread, giving up after 10 seconds, or a limit of the program's | `[CLIENT Running statements]` | done |
| C-RUN-7 | A transaction begun by the first statement, lasting until COMMIT or ROLLBACK | `[CLIENT Running statements]` | done |
| C-RUN-8 | Autocommit: each statement its own transaction, by `ends`, with no COMMIT sent | `[CLIENT Running statements]` | done |
| C-RUN-9 | A reply holding a value the client cannot take fails its statement with that value's error (SQLCODE -916, or another not of class 08); the connection goes on, the rest of the statement's replies read past first | `[CLIENT Running statements]` | done |
| C-RUN-10 | EXPLAIN and EXPLAIN ANALYZE, of a query and of a data change, run through the standard API's query path of no parameters, giving the plan's rows; an EXPLAIN prepared is refused with SQLSTATE 42000, as the server refuses it | `[CLIENT Running statements]` | done |
| C-RUN-11 | A Cancel never fails another statement: a connection a Cancel was or may have been sent for runs no other statement until the cancelled statement's outcome is read, or it is discarded and never pooled again; a stress test of calls cancelled at random beside calls never cancelled fails none of the latter with SQLCODE -920 | `[CLIENT Running statements]` | done |

### Prepared statements

| ID | Row | Citation | Status |
|---|---|---|---|
| C-PREP-1 | Prepare, its dynamic parameters written `?` | `[CLIENT Prepared statements]` | done |
| C-PREP-2 | Execute with values, as many times as wanted | `[CLIENT Prepared statements]` | done |
| C-PREP-3 | The type each parameter takes, and a query's columns | `[CLIENT Prepared statements]` | done |
| C-PREP-4 | Open a cursor and take its first rows, fetch the next batch, close it | `[CLIENT Prepared statements]` | done |
| C-PREP-5 | Deallocate | `[CLIENT Prepared statements]` | done |
| C-PREP-6 | A prepared statement valid across transactions | `[CLIENT Prepared statements]` | done |
| C-PREP-7 | A column's declared type, its name and as SQL writes it, granted `declared-types`, which connecting asks for; the type written gives the declared type where told, else the type its tag says | `[CLIENT Prepared statements]` | done |
| C-PREP-8 | A prepared CALL's parameters each with its mode (IN, INOUT, OUT) and ordinal position, granted `parameter-modes`, which connecting asks for; an OUT parameter is described, given no value, and read back from the CALL's result | `[CLIENT Prepared statements]` | done |
| C-PREP-9 | A string parameter compared with a column is never cut to the column's length (an over-long one matches nothing and warns nothing); one longer than the longest of its kind, 32767 characters or octets, is refused with SQLSTATE 07006; an INSERT or UPDATE into a shorter column still cuts it with 01004 | `[CLIENT Prepared statements]` | done |
| C-PREP-10 | A statement the program lets go of, by the standard API's close or dispose or by the object being freed, has its server statement deallocated before the connection next prepares, executes or queries, and a statement cache is bounded below SERVER.MAX_STATEMENTS, so ordinary use never meets TB918 | `[CLIENT Prepared statements]` | done |
| C-SCROLL-1 | A prepared query's cursor opened scrollable and moved Next, Prior, First, Last, Absolute(j) and Relative(j), the row moved to given first; a move off either end gives none and leaves the cursor open until it is closed | `[CLIENT Prepared statements]` | done |

### Debugging routines

| ID | Row | Citation | Status |
|---|---|---|---|
| C-DEBUG-1 | A connection's debugging ID (identify), and another connection attached to its session and detached | `[CLIENT Debugging routines]` | done |
| C-DEBUG-2 | Breakpoints set at a line of a procedure, function or trigger, with an optional condition; cleared; listed | `[CLIENT Debugging routines]` | done |
| C-DEBUG-3 | The target's next event waited for with a time limit: a pause with its call stack, a timeout, a cancel or its end | `[CLIENT Debugging routines]` | done |
| C-DEBUG-4 | A paused target resumed by a step into, over or out, or to the next breakpoint; a running one interrupted; its pause read again | `[CLIENT Debugging routines]` | done |
| C-DEBUG-5 | A frame's parameters, variables and cursors given with their names, types and values; a frame not visible gives its origin alone | `[CLIENT Debugging routines]` | done |
| C-DEBUG-6 | A resume names the pause it answers, from the pause's number; the text of a routine's or trigger's definition read, which lines and places count in; a breakpoint whose condition failed shows its error | `[CLIENT Debugging routines]` | done |

### Large objects

| ID | Row | Citation | Status |
|---|---|---|---|
| C-LOB-1 | A CLOB or BLOB of at most SERVER.LOB_INLINE_BYTES whole in its row; a longer one as its locator and lengths | `[CLIENT Large objects]` | done |
| C-LOB-2 | Read a range, by octets or by a CLOB's characters, at most 256 KiB a chunk | `[CLIENT Large objects]` | done |
| C-LOB-3 | A reader of the whole value, a chunk at a time, as the language's stream | `[CLIENT Large objects]` | done |
| C-LOB-4 | A locator valid until its transaction ends, the transaction kept open under autocommit too | `[CLIENT Large objects]` | done |
| C-LOB-5 | Free a locator | `[CLIENT Large objects]` | done |
| C-LOB-6 | Hold a locator past the commit, until it is freed or a rollback ends it | `[CLIENT Large objects]` | done |
| C-LOB-7 | Create a value a piece at a time through a writer, and pass it as a parameter | `[CLIENT Large objects]` | done |
| C-LOB-8 | A CLOB's octets UTF-8, a character split between writes | `[CLIENT Large objects]` | done |
| C-LOB-9 | An import's field longer than 64 KiB for a CLOB or BLOB column sent by creating a large object | `[CLIENT Large objects]` | done |

### XML values

| ID | Row | Citation | Status |
|---|---|---|---|
| C-XML-1 | An XML value read as its serialization, its text | `[CLIENT XML values]` | done |
| C-XML-2 | Its nodes parsed from it | `[CLIENT XML values]` | done |
| C-XML-3 | An XML parameter made of its text | `[CLIENT XML values]` | done |
| C-XML-4 | A value the server cannot serialize fails the fetch (SQLSTATE 2200W) | `[CLIENT XML values]` | done |

### UUIDs

| ID | Row | Citation | Status |
|---|---|---|---|
| C-UUID-1 | A UUID read, whatever types the program registered: its 16 octets and its text | `[CLIENT UUIDs]` | done |
| C-UUID-2 | A UUID parameter made of its octets or of its text | `[CLIENT UUIDs]` | done |

### Importing

| ID | Row | Citation | Status |
|---|---|---|---|
| C-IMPORT-1 | Import a source's rows into a table over a connection | `[CLIENT Importing]` | done |
| C-IMPORT-2 | A source: its headings, names and types if known, then each record with where it began, held a record at a time | `[CLIENT Importing]` | done |
| C-IMPORT-3 | Delimited text, CSV and tab-separated, with a header, a delimiter and a text for null | `[CLIENT Importing]` | done |
| C-IMPORT-4 | Rows committed a batch at a time, 1000 by default, or all at once | `[CLIENT Importing]` | done |
| C-IMPORT-5 | A failing row skipped and given to the program, if asked | `[CLIENT Importing]` | done |
| C-IMPORT-6 | No transaction active on the session | `[CLIENT Importing]` | done |
| C-IMPORT-7 | An import's failure: where its record began, why (the input's or SQL's), the rows committed and rolled back | `[CLIENT Importing]` | done |

### What a connection asks for

| ID | Row | Citation | Status |
|---|---|---|---|
| C-ASK-1 | Every capability but compression asked for by default | `[CLIENT What a connection asks for]` | done |
| C-ASK-2 | An offer of the program's own: none, compression, connection attributes | `[CLIENT What a connection asks for]` | done |
| C-ASK-3 | What was granted | `[CLIENT What a connection asks for]` | done |
| C-ASK-4 | A method needing a capability not granted fails before it sends anything | `[CLIENT What a connection asks for]` | done |

### What the server tells

| ID | Row | Citation | Status |
|---|---|---|---|
| C-TOLD-1 | A session setting as the server last told it, and all of them, with no round trip | `[CLIENT What the server tells]` | done |
| C-TOLD-2 | Notices given to a handler as they come; with none, the last 64 kept and taken | `[CLIENT What the server tells]` | done |
| C-TOLD-3 | The last statement's conditions, with `conditions` | `[CLIENT What the server tells]` | done |
| C-TOLD-4 | The rows a statement changed, or a query returned | `[CLIENT What the server tells]` | done |
| C-TOLD-5 | The identity values an INSERT generated, in the order of its rows | `[CLIENT What the server tells]` | done |
| C-TOLD-6 | The server's time for the statement: total, queued, locks | `[CLIENT What the server tells]` | done |
| C-TOLD-7 | The log position of the last commit | `[CLIENT What the server tells]` | done |
| C-TOLD-8 | A failure's diagnostics: severity, detail, hint, context, schema, table, column, data type, constraint | `[CLIENT What the server tells]` | done |
| C-TOLD-9 | Under autocommit with `fetch-ends`, a cursor's transaction ended as it ends: the last row's fetch commits, a failing fetch rolls back, close commits | `[CLIENT What the server tells]` | done |

### Controlling the session

| ID | Row | Citation | Status |
|---|---|---|---|
| C-CTRL-1 | Ping | `[CLIENT Controlling the session]` | done |
| C-CTRL-2 | Reset | `[CLIENT Controlling the session]` | done |
| C-CTRL-3 | Change user | `[CLIENT Controlling the session]` | done |
| C-CTRL-4 | A transaction either rolls back told by notice 01T01 | `[CLIENT Controlling the session]` | done |
| C-CTRL-5 | Query attributes carried by every later statement, until set again | `[CLIENT Controlling the session]` | done |
| C-CTRL-6 | Several statements as one request: each outcome, and the failure that stopped the rest | `[CLIENT Controlling the session]` | done |
| C-CTRL-7 | Describe a prepared statement again | `[CLIENT Controlling the session]` | done |
| C-CTRL-8 | Several numbered cursors of one statement open at once | `[CLIENT Controlling the session]` | done |
| C-CTRL-9 | Describe an open cursor's columns | `[CLIENT Controlling the session]` | done |

### Copying and exporting

| ID | Row | Citation | Status |
|---|---|---|---|
| C-COPY-1 | Copy into a table, of the columns named or all | `[CLIENT Copying and exporting]` | done |
| C-COPY-2 | Send rows, many to a message, with no reply each | `[CLIENT Copying and exporting]` | done |
| C-COPY-3 | Finish, giving the rows inserted | `[CLIENT Copying and exporting]` | done |
| C-COPY-4 | All or nothing: a row refused undoes every row, its failure's detail naming the row | `[CLIENT Copying and exporting]` | done |
| C-COPY-5 | A copy dropped before it finishes abandoned | `[CLIENT Copying and exporting]` | done |
| C-COPY-6 | Copy the rows an iterator gives | `[CLIENT Copying and exporting]` | done |
| C-COPY-7 | Importing by copy where the server grants it and no column is a large object | `[CLIENT Copying and exporting]` | done |
| C-COPY-8 | Export as CSV, a header of the columns' names then a record for each row, as they come | `[CLIENT Copying and exporting]` | done |
| C-COPY-9 | Export as the protocol's own frames, read back with every value as it was | `[CLIENT Copying and exporting]` | done |
| C-COPY-10 | Copy rows by column, each cell its text, where the server grants `columns`; by row otherwise | `[CLIENT Copying and exporting]` | done |

### The SQL-agent

| ID | Row | Citation | Status |
|---|---|---|---|
| C-AGENT-1 | A program's connections, each named, one current | `[CLIENT The SQL-agent]` | done |
| C-AGENT-2 | CONNECT, through a connector the program gives, to the address and as the user it names | `[CLIENT The SQL-agent]` | done |
| C-AGENT-3 | SET CONNECTION | `[CLIENT The SQL-agent]` | done |
| C-AGENT-4 | DISCONNECT | `[CLIENT The SQL-agent]` | done |
| C-AGENT-5 | Every other statement sent to the current connection | `[CLIENT The SQL-agent]` | done |
| C-AGENT-6 | CONNECT of a connection name in use refused with SQLSTATE 08002, "Connection exception: connection name in use", and SET CONNECTION or DISCONNECT of a name not open with 08003, "Connection exception: connection does not exist" (Appendix A), the program's other connections kept | `[CLIENT The SQL-agent]` | done |

---

## Settings, pipelines and pools

From `doc/client/04-library-connections.md`, Connection Settings, Pipelines and Pools.

### Connecting by settings

| ID | Row | Citation | Status |
|---|---|---|---|
| C-SET-1 | Connect as settings say, giving a connection like a target's | `[CLIENT Connecting by settings]` | done |
| C-SET-2 | A password proved by SCRAM-SHA-256, else sent by `password`; with none, the certificate named, else trust | `[CLIENT Connecting by settings]` | done |
| C-SET-3 | A secret mechanism refused over plain TCP before anything is sent (SQLSTATE 28000) | `[CLIENT Connecting by settings]` | done |

### Where settings come from

| ID | Row | Citation | Status |
|---|---|---|---|
| C-OPT-1 | `host`: the servers, comma-separated, each with its port, an IPv6 address in brackets, a path a Unix socket or named pipe; `localhost` | `[CLIENT Where settings come from]` | done |
| C-OPT-2 | `port`: one for all, or one each; 7422 | `[CLIENT Where settings come from]` | done |
| C-OPT-3 | `user`: none: it must be given | `[CLIENT Where settings come from]` | done |
| C-OPT-4 | `password`: the password file's | `[CLIENT Where settings come from]` | done |
| C-OPT-5 | `tls_mode`: `verify-full`; a Unix socket or named pipe uses no TLS whatever the mode | `[CLIENT Where settings come from]` | done |
| C-OPT-6 | `channel_binding`: `require` for SCRAM over TLS that `verify-ca` or `verify-full` verifies, else `prefer` | `[CLIENT Where settings come from]` | done |
| C-OPT-7 | `application_name`: sent as the connection attribute `application`; none | `[CLIENT Where settings come from]` | done |
| C-OPT-8 | `connect_timeout`: whole seconds, 0 for no limit; 30 | `[CLIENT Where settings come from]` | done |
| C-OPT-9 | `service`: none | `[CLIENT Where settings come from]` | done |
| C-OPT-10 | `service_file`: `~/.turborel_service.conf` | `[CLIENT Where settings come from]` | done |
| C-OPT-11 | `passfile`: `~/.turborel_pass` | `[CLIENT Where settings come from]` | done |
| C-OPT-12 | `target`: `any`, `read-write` or `read-only`; `any` | `[CLIENT Where settings come from]` | done |
| C-OPT-13 | `load_balance`: `disable` or `random`; `disable` | `[CLIENT Where settings come from]` | done |
| C-OPT-14 | `tls_roots`: none | `[CLIENT Where settings come from]` | done |
| C-OPT-15 | `tls_system_roots`: `false` | `[CLIENT Where settings come from]` | done |
| C-OPT-16 | `tls_certificate` and `tls_key`: none | `[CLIENT Where settings come from]` | done |
| C-OPT-17 | `server_name`: the host's | `[CLIENT Where settings come from]` | done |
| C-OPT-18 | Layers: the program's options or URI, then the service file's section, then the environment, then the defaults | `[CLIENT Where settings come from]` | done |
| C-OPT-19 | TURBOREL_HOST, _PORT, _USER, _PASSWORD, _TLS_MODE, _TLS_ROOTS, _APPLICATION_NAME, _CONNECT_TIMEOUT, _SERVICE, _SERVICE_FILE and _PASSFILE; one set but empty gives nothing | `[CLIENT Where settings come from]` | done |
| C-OPT-20 | The environment read through a function the program gives | `[CLIENT Where settings come from]` | done |
| C-OPT-21 | A setting that cannot be read, a service file unread or without the section, or no user, refused (SQLSTATE 08001) | `[CLIENT Where settings come from]` | done |
| C-OPT-22 | `tls_least_version`: `1.2` or `1.3`; `1.3` | `[CLIENT Where settings come from]` | done |
| C-OPT-23 | `tls_key_exchange`: the key exchange groups, by commas, in order; `X25519MLKEM768,X25519,SECP256R1,SECP384R1` | `[CLIENT Where settings come from]` | done |
| C-OPT-24 | `database`: the database of those the server serves, an identifier *(extension)*; none, the server's default | `[CLIENT Where settings come from]` | done |
| C-OPT-25 | `role`: the role the session sets as it signs in, as SET ROLE of it would *(extension)*; none, the user's default role | `[CLIENT Where settings come from]` | done |
| C-OPT-26 | TURBOREL_DATABASE and TURBOREL_ROLE | `[CLIENT Where settings come from]` | done |
| C-OPT-28 | `range`: the range of a cluster the connection is for, a whole number from 1, sent as Hello's attribute `range` *(extension)*; none, no attribute; a server that is no node of a cluster refuses it with SQLSTATE 08004 | `[CLIENT Where settings come from]` | done |
| C-OPT-29 | TURBOREL_RANGE | `[CLIENT Where settings come from]` | done |

### The connection URI

| ID | Row | Citation | Status |
|---|---|---|---|
| C-URI-1 | `turborel://` with user, password, hosts and ports, and settings | `[CLIENT The connection URI]` | done |
| C-URI-2 | Its parts percent-encoded; an IPv6 address in brackets; a Unix socket's path | `[CLIENT The connection URI]` | done |
| C-URI-3 | Another scheme, a path of more than one segment, a setting not in the table or a pair without `=` refused (SQLSTATE 08001) | `[CLIENT The connection URI]` | done |
| C-URI-4 | Its path names the database, as the setting `database` does, percent-encoded; empty or `/` alone names none | `[CLIENT The connection URI]` | done |

### The service file

| ID | Row | Citation | Status |
|---|---|---|---|
| C-SVC-1 | Sections `[name]`, lines `setting = value`, `#` comments and blank lines skipped | `[CLIENT The service file]` | done |
| C-SVC-2 | A section cannot set `service` or `service_file` | `[CLIENT The service file]` | done |
| C-SVC-3 | A malformed line refused, its file and line named | `[CLIENT The service file]` | done |

### The password file

| ID | Row | Citation | Status |
|---|---|---|---|
| C-PASS-1 | Lines `host:port:user:password`; `*` matching anything; `\` escaping; `#` comments | `[CLIENT The password file]` | done |
| C-PASS-2 | Looked up by the server and user of each connection, the first line that matches taken; a Unix socket matched by its path and the default port | `[CLIENT The password file]` | done |
| C-PASS-3 | Read only if a regular file, or a link to one | `[CLIENT The password file]` | done |

### Several servers

| ID | Row | Citation | Status |
|---|---|---|---|
| C-HOSTS-1 | Hosts tried in the order given, or in a random order for each connection with `load_balance=random` | `[CLIENT Several servers]` | done |
| C-HOSTS-2 | Each address a name resolves to tried, each step within the connect timeout | `[CLIENT Several servers]` | done |
| C-HOSTS-3 | A server unreachable, refusing the user, or not of the role asked passed for the next | `[CLIENT Several servers]` | done |
| C-HOSTS-4 | With none kept, a failure naming each address and why (SQLSTATE 08001; 28000 if the last refused the user) | `[CLIENT Several servers]` | done |
| C-HOSTS-5 | `target=read-write`, a server alone or its group's primary | `[CLIENT Several servers]` | done |
| C-HOSTS-6 | `target=read-only`, a replica that follows its group | `[CLIENT Several servers]` | done |
| C-HOSTS-7 | The role told by SERVER_READ_ONLY; of a server that does not tell it, read from INFORMATION_SCHEMA.REPLICAS | `[CLIENT Several servers]` | done |
| C-HOSTS-8 | The role a connection's session sees | `[CLIENT Several servers]` | done |
| C-HOSTS-9 | A refusal of SQLSTATE 08T01 ends the connecting at once, given as the server told it, no host after it tried | `[CLIENT Several servers]` | done |
| C-HOSTS-10 | A round of the hosts that kept none, one refusing with 08T02, is made again after a wait, each wait twice the one before and at least as long as the round took, all within the connect timeout from the first round; with `connect_timeout=0` no round is made again | `[CLIENT Several servers]` | done |
| C-HOSTS-11 | A server that answers SQLSTATE TBS01 is passed for the next host, as one gone: with several hosts, connecting or a pool's next connection moves to the next, never sending to that server again on its own; the decision is by SQLSTATE TBS01 alone, never by SQLCODE, as -917 is also every class 25 state, a backup's 25000 refusal of a change among them, whose server is healthy | `[CLIENT Several servers]` | done |
| C-HOSTS-12 | A server that answers SQLSTATE TBR04, a member removed from its group, is passed for the next host, as one gone: with several hosts, connecting or a pool's next connection moves to the next, never sending to that server again on its own; the decision is by SQLSTATE TBR04 alone, never by SQLCODE, as -917 is also every class 25 state, a backup's 25000 refusal of a change among them, whose server is healthy | `[CLIENT Several servers]` | done |
| C-HOSTS-13 | "A login refused with 53100 while the database waits for room under its STORAGE.MAX_BYTES to be opened again is no such moment's wait, as it lasts until an operator raises the limit or frees files, so a client passes to its next host and does not make the round again for it" (The Native Protocol; Turborel's RULES.md D3641): decided by SQLSTATE 53100 at login alone | `[CLIENT Several servers]` | done |
| C-HOSTS-14 | A refusal of SQLSTATE 08T03 whose detail, tag 8, names a host and a port, an IPv6 address in brackets, is followed at once: that address is connected to next, with the same settings and its certificate verified for the host the address names, as far as three times in a row, before the next host of the settings; an 08T03 with no detail, or a fourth, is a refusal like any other (Turborel's RULES.md D3610) | `[CLIENT Several servers]` | done |
| C-HOSTS-15 | A refusal of SQLSTATE 08T05, a node of several ranges with no default range and a connection naming no range and no database, is given as the server told it, its message naming the ranges the node serves, and the next host is tried as for any refusal; a connection names a range or a database (RANGE_n) to be served there | `[CLIENT Several servers]` | done |

### TLS by mode

| ID | Row | Citation | Status |
|---|---|---|---|
| C-TLS-1 | `disable` | `[CLIENT TLS by mode]` | done |
| C-TLS-2 | `prefer`: TLS if the server takes it, else plain TCP, connecting again after a failed handshake | `[CLIENT TLS by mode]` | done |
| C-TLS-3 | `require` | `[CLIENT TLS by mode]` | done |
| C-TLS-4 | `verify-ca`, needing the authorities trusted | `[CLIENT TLS by mode]` | done |
| C-TLS-5 | `verify-full`, against `server_name`, else the host's | `[CLIENT TLS by mode]` | done |
| C-TLS-6 | No TLS over a Unix socket or a named pipe | `[CLIENT TLS by mode]` | done |
| C-TLS-7 | `channel_binding` `disable` and `prefer` | `[CLIENT TLS by mode]` | done |
| C-TLS-8 | `channel_binding` `require`, refusing before any connection settings that cannot bind (SQLSTATE 28000) | `[CLIENT TLS by mode]` | done |
| C-OPT-27 | A connection refused by the default `verify-full` (no authority trusted, a certificate not of the server's name, or a server offering no TLS) says why and what to do: trust the authority by `tls_roots`, or name a weaker mode knowingly | `[CLIENT TLS by mode]` | done |

### Pipelines

| ID | Row | Citation | Status |
|---|---|---|---|
| C-PIPE-1 | Queue queries and executions, run them, one outcome each, in order | `[CLIENT Pipelines]` | done |
| C-PIPE-2 | A failure its request's own, the requests after it run | `[CLIENT Pipelines]` | done |
| C-PIPE-3 | Requests written a window of 64 KiB at a time, its replies read before the next | `[CLIENT Pipelines]` | done |
| C-PIPE-4 | Under autocommit, each request its own transaction | `[CLIENT Pipelines]` | done |
| C-PIPE-5 | Skip on error: a savepoint before each request but the first, those after a failure rolled back and skipped, those not yet written never sent | `[CLIENT Pipelines]` | done |
| C-PIPE-6 | A skipping batch one transaction, committed as it ends under autocommit where it began none | `[CLIENT Pipelines]` | done |
| C-PIPE-7 | Run fails if the connection is lost (SQLSTATE 08006) or a skipping batch cannot be undone | `[CLIENT Pipelines]` | done |

### Pools

| ID | Row | Citation | Status |
|---|---|---|---|
| C-POOL-1 | A bounded set of connections the program's threads share, its clones the same pool | `[CLIENT Pools]` | done |
| C-POOL-2 | Get an idle connection that answers, or make one while fewer than `max` are made, or wait | `[CLIENT Pools]` | done |
| C-POOL-3 | A pooled connection given back as it is released | `[CLIENT Pools]` | done |
| C-POOL-4 | `max`, 10 by default | `[CLIENT Pools]` | done |
| C-POOL-5 | `max_idle`, 10 by default | `[CLIENT Pools]` | done |
| C-POOL-6 | `idle_timeout`, 10 minutes by default | `[CLIENT Pools]` | done |
| C-POOL-7 | `max_lifetime`, 1 hour by default | `[CLIENT Pools]` | done |
| C-POOL-8 | `wait`, 30 seconds by default | `[CLIENT Pools]` | done |
| C-POOL-9 | `check`, yes by default | `[CLIENT Pools]` | done |
| C-POOL-10 | `reset`, none by default | `[CLIENT Pools]` | done |
| C-POOL-11 | Given back reset by the protocol's Reset, autocommit off, then the `reset` statements | `[CLIENT Pools]` | done |
| C-POOL-12 | Checked by Ping | `[CLIENT Pools]` | done |
| C-POOL-13 | Of a server that takes neither, the check ROLLBACK and the reset one pipeline | `[CLIENT Pools]` | done |
| C-POOL-14 | A connection lost, failing its reset, past its lifetime or beyond `max_idle` closed | `[CLIENT Pools]` | done |
| C-POOL-15 | One idle past `idle_timeout`, or failing its check, closed as get meets it | `[CLIENT Pools]` | done |
| C-POOL-16 | Get fails with SQLSTATE 08001 if none comes back within `wait`, or with the failure of making one | `[CLIENT Pools]` | done |
| C-POOL-17 | A pool made of settings, or of anything that makes a connection | `[CLIENT Pools]` | done |
| C-POOL-18 | No thread started by the pool; each wait the waiter's own | `[CLIENT Pools]` | done |

### The SCRAM key cache

| ID | Row | Citation | Status |
|---|---|---|---|
| C-KEY-1 | The keys a password derived kept after a login the server proved, a later login of the same salt and iterations skipping the derivation | `[CLIENT The SCRAM key cache]` | done |
| C-KEY-2 | One cache for every connection the same settings make | `[CLIENT The SCRAM key cache]` | done |
| C-KEY-3 | A cache given to a mechanism the program makes | `[CLIENT The SCRAM key cache]` | done |
| C-KEY-4 | Its hits and misses | `[CLIENT The SCRAM key cache]` | done |
| C-KEY-5 | An entry found by the salt, the iterations and a tag of the password under a random secret of the cache's own | `[CLIENT The SCRAM key cache]` | done |
| C-KEY-6 | At most 64 entries, the oldest dropped first | `[CLIENT The SCRAM key cache]` | done |
| C-KEY-7 | An entry dropped when a login that used it fails | `[CLIENT The SCRAM key cache]` | done |
| C-KEY-8 | Held in the process's memory alone | `[CLIENT The SCRAM key cache]` | done |

---

## The standard API

This driver's own rows, over the rows above (RULES.md D2). Their IDs are
`S-API-1` and on; they cite the driver's decision, `[DESIGN] D2`, or a
later decision of RULES.md.

| ID | Row | Citation | Status |
|---|---|---|---|
| S-API-1 | The `database/sql/driver` driver, registered as `turborel`, opened by `sql.Open` with a `turborel://` URI | `[DESIGN] D2` | done |
| S-API-2 | `driver.Connector` and `driver.DriverContext`, so `sql.OpenDB` takes settings made in Go | `[DESIGN] D2` | done |
| S-API-3 | Connections: `driver.Conn`, `ConnBeginTx`, `ConnPrepareContext`, `ExecerContext`, `QueryerContext`, `Pinger`, `SessionResetter` and `Validator` | `[DESIGN] D2` | done |
| S-API-4 | Statements and rows: `driver.StmtExecContext`, `StmtQueryContext`, `driver.Rows` and its column type interfaces | `[DESIGN] D2` | done |
| S-API-5 | Parameters by `driver.NamedValueChecker`, every value type of the driver taken | `[DESIGN] D2` | done |
| S-API-6 | Transactions by `driver.Tx`, isolation levels and read-only from `sql.TxOptions` | `[DESIGN] D2` | done |
| S-API-7 | A `context` canceled while a statement runs, cancelled by the protocol's Cancel, its failure wrapping the context's error | `[DESIGN] D2` | done |
| S-API-8 | `sql.Scanner` and `driver.Valuer` for each of the driver's value types | `[DESIGN] D2` | done |
| S-API-9 | The native API beside it, every feature of the rows above | `[DESIGN] D2` | done |
| S-API-10 | Every failure an `*Error`, found by `errors.As` | `[DESIGN] D2` | done |
