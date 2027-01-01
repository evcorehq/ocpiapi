# ocpiapi

[![CI](https://github.com/evcorehq/ocpiapi/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpiapi/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpiapi.svg)](https://pkg.go.dev/github.com/evcorehq/ocpiapi)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpiapi?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpiapi` is the API of the EVCore OCPI engine for a CSMS, in gRPC and REST. It
holds the protos and the Go code generated from them.

> **Status:** in development, before v1.0.0. It has the service for the
> connections, in the package [connections](connections/README.md). The services
> of the modules come with milestone M4. [CHANGELOG.md](CHANGELOG.md) lists each
> change.

## Overview

A CSMS needs four things from the engine: manage the connections to other
platforms, give its own objects, get what other parties sent, and decide. Each
one is a service here, and the program that owns the data serves it.

| It will | It never does, and where that lives |
| --- | --- |
| Define the services and their REST paths | Serve them: the core, [ocpi](https://github.com/evcorehq/ocpi), and the module programs |
| Hold the generated Go code for clients and servers | Define the contract between the engine and its modules: [ocpicontract](https://github.com/evcorehq/ocpicontract) |

## Requirements

- Go 1.26 or later.

## Dependencies

| Module | Why |
| --- | --- |
| [`google.golang.org/grpc`](https://github.com/grpc/grpc-go) | The generated clients and servers ([ADR 0014](https://github.com/evcorehq/ocpi/blob/main/docs/adr/0014-csms-api.md)) |
| [`google.golang.org/protobuf`](https://github.com/protocolbuffers/protobuf-go) | The generated messages |
| [`github.com/grpc-ecosystem/grpc-gateway/v2`](https://github.com/grpc-ecosystem/grpc-gateway) | The REST paths of each service |

## Documentation

- [docs/](docs/README.md): design notes and architecture decision records.
- [docs/testing.md](docs/testing.md): the testing policy: the test
  levels, what a change owes, and how to run each level.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.
