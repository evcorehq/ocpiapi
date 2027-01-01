# AGENTS.md

This file is for people and coding agents who change `ocpiapi`. It lists the
tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the pull request process.

## What this repository is

`ocpiapi` holds the API of the EVCore OCPI engine for a CSMS: the protos and the
Go code generated from them, in gRPC and REST. The reasons are in
[ADR 0014](https://github.com/evcorehq/ocpi/blob/main/docs/adr/0014-csms-api.md)
of the engine.

One service per owner: the core serves the connections, and each module serves
its own objects. Milestone M4 adds the services of the modules.

What belongs to another piece. Do not add it here:

- The servers: the core, [ocpi](https://github.com/evcorehq/ocpi), and the
  programs `ocpi-module-<name>`.
- The contract between the engine and its modules:
  [ocpicontract](https://github.com/evcorehq/ocpicontract).
- The OCPI types and messages, and their rules:
  [ocpi230types](https://github.com/evcorehq/ocpi230types) and the libraries of
  the modules. This module imports no other evcorehq module.

The `.pb.go` and `.pb.gw.go` files are generated from `proto/`. Change the proto,
run `make proto` and commit both. The REST path of each RPC is in
`proto/http.yaml`, not in the proto.

## Terminology

The code uses the words of the OCPI spec. Reading the code should feel like
reading the spec.

| Term | Meaning |
| --- | --- |
| Party | A CPO, eMSP or other role, named by `country_code` and `party_id` |
| Platform | A system that hosts one or more parties behind one OCPI connection |
| Connection | The registration between this engine and one other platform. The word is ours, not the spec's |
| Credentials token | The token in the `Authorization` header. It is not a Token of the Tokens module |
| Sender, Receiver | The interface of the owner of the data, and the interface of the party that gets it |
| CSMS | The system of the operator that uses the engine through this API |

## Prerequisites

- Go 1.26 or later (the minimum in `go.mod`).
- `make` and `git`.
- For `make lint`: [golangci-lint](https://golangci-lint.run/) v2.15.0, the
  version CI pins. It runs staticcheck, so staticcheck needs no install of
  its own.
- For `make lint-md`: [Node.js](https://nodejs.org/), for `npx`. The target
  runs markdownlint-cli at the version that CI pins.
- For `make check` and `make test-scripts`:
  [bats](https://github.com/bats-core/bats-core) 1.13.0.
- For `make format`: [gci](https://github.com/daixiang0/gci),
  [gofumpt](https://github.com/mvdan/gofumpt),
  [golines](https://github.com/segmentio/golines) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).
- For `make proto` and `make proto-check`: nothing more. `make proto-tools`
  installs buf and the protoc plugins, at the versions that the Makefile pins,
  into `./bin`.

`make api-diff`, `make release-check`, `make test-coverage` and
`make lint-levels` download their tools with `go run`.

## Commands

The `Makefile` is the same in every Go repository of the OCPI engine, plus the
proto targets at its end, which only `ocpiapi` has.

| Command | What it does |
| --- | --- |
| `make build` | Compile every package, and every command under `./cmd` into `bin/` |
| `make test` | The coverage run, then the fuzzers and the end-to-end tests |
| `make check` | Lint, unit, functional, integration and script tests, and build: what CI checks |
| `make test-unit` | Unit tests only (`*_test.go`, `-tags=unit`) |
| `make test-functional` | Functional tests only (`*_functional_test.go`, `-tags=functional`) |
| `make test-integration` | Integration tests only (`*_integration_test.go`, `-tags=integration`), on PostgreSQL 16 in Docker |
| `make test-e2e` | End-to-end tests only (`*_e2e_test.go`, `-tags=e2e`), two engines in Docker |
| `make test-race` | Unit, functional and integration tests with the race detector |
| `make test-coverage` | Unit, functional and integration tests under `-race`, each package held to its floor (90%, `cmd/*` 50%) |
| `make test-coverage-html` | The coverage report, in `reports/coverage.html` |
| `make test-example` | The `Example` functions |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default `100000x`, inputs) |
| `make test-bench` | Benchmarks, saved to `reports/bench.txt` |
| `make test-scripts` | The bats tests of the shell scripts (`scripts/*.bats`). Needs bats 1.13.0 |
| `make lint` | golangci-lint, go vet (also with `GOARCH=386`) and the test-levels check. It fails on any finding |
| `make lint-levels` | The test-levels check alone (docs/testing.md section 4) |
| `make lint-md` | markdownlint on every Markdown file. It fails on any finding |
| `make readmes` | Write the README of each package inside the module from its Go comments and examples |
| `make lint-readmes` | Check that those READMEs are up to date |
| `make format` | Format the code |
| `make proto` | Lint the protos and generate the Go code |
| `make proto-check` | Lint the protos, check that the generated code is up to date, and run `buf breaking` against `PROTO_BASE` |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Tests follow [docs/testing.md](docs/testing.md).** Each test file has
  one level, set by its name and build constraint; a change adds the tests
  its section 3 asks for.
- **Spec first.** Every OCPI rule cites its version, chapter and section. The
  spec source is [ocpi/ocpi](https://github.com/ocpi/ocpi), at the tag of the
  version: `v2.3.0-ed2` for OCPI 2.3.0 Edition 2.
- **When the spec is not clear,** use the spec text, then the spec examples,
  then the changelog. If none of them settles it, do not enforce a rule, and
  record the gap.
- **Tokens are secrets.** Each field that holds a credentials token has
  `debug_redact`. No message but the response that makes a token returns one.
- **Standard library first.** An outside module comes in only with an ADR. Add
  it to `depguard` in `golangci.yml` and to the "Dependencies" table of the
  README, with its reason. Tests use `testing` only: no testify.
- **Report, do not decide.** Functions return errors. The package never panics,
  logs or exits, and never sends a request.
- **Minimal API.** Export only what a caller needs. Weigh every new exported
  name.
- **Definition of done.** A change updates the tests, examples, godoc,
  `doc.go`, README and a line under `Unreleased` in `CHANGELOG.md`, in the
  same pull request.
- **Package READMEs.** `make readmes` writes the README of every package
  below the module root. Change the package comment or the example, not the
  README.
- **Open points.** When the decision records leave a point open that changes the
  API, write your reading as "Proposal" in the pull request. Do not settle it
  alone.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **Commits** follow [Conventional
  Commits](https://www.conventionalcommits.org/). Mark a breaking change with
  `type!:` or a `BREAKING CHANGE:` footer.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text: lead with
  the point, short sentences, active voice.
