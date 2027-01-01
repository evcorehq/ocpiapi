# ocpiapi documentation

This folder holds the documents that do not fit in godoc.

| Path | What it holds |
| --- | --- |
| [adr/](adr/README.md) | Architecture decision records: one file per decision |
| [testing.md](testing.md) | The testing policy: the test levels, what a change owes, and the tests of this repository |

## Engine decisions

The decisions of the engine as a whole live in
[ocpi](https://github.com/evcorehq/ocpi/tree/main/docs/adr).
These shape this repository:

| ADR | Title |
| --- | --- |
| [0014](https://github.com/evcorehq/ocpi/blob/main/docs/adr/0014-csms-api.md) | A CSMS uses the engine through ocpiapi |
| [0018](https://github.com/evcorehq/ocpi/blob/main/docs/adr/0018-core-calls-platforms-in-the-handshake.md) | The core calls other platforms in the handshake |

A decision that concerns only this repository goes in [adr/](adr/README.md).
