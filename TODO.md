# TODO

Open work, by milestone. The milestones and their items are the same in
every Turborel driver, and each item names the rows of
[CONFORMANCE.md](CONFORMANCE.md) it marks done. An item covers only the
rows CONFORMANCE.md still marks "not yet"; one whose rows are all done
leaves this file, and git keeps its history. How the driver is built is
in [RULES.md](RULES.md).

Code never cites this file (R-DOC-5).

[M2 Connect](#m2-connect) · [M5 Settings](#m5-settings)

---

## M2 Connect

- A refusal not to be retried and one before Hello, the default role
  passed over: P-OPEN-9 to P-OPEN-11, P-ERRN-7, P-ERRN-8 and C-HOSTS-9.
- The database and the role a session names: P-TAIL-21, P-TAIL-22,
  P-CAP-24, P-CAP-25, P-HELLO-3, P-HELLO-4, P-RESET-3 and P-CHUSER-4.
- TLS 1.3 by default and its key exchange, a certificate held in memory:
  C-CONN-16 and C-CONN-17.

## M5 Settings

- The settings and environment of the database, the role, the TLS
  version and key exchange, and the URI's path: C-OPT-22 to C-OPT-26,
  C-URI-3 and C-URI-4.
