# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.1.0] - 2027-01-01

### Features

- The package `connections` is the API for the connections to other platforms, in
  gRPC and REST: our own roles, create, register, renew, list and remove.

### Build System

- The shared Go tooling, the testing policy and the workflows of the OCPI
  engine.
- `make proto` generates the Go code, and CI checks that it is up to date.
- The script tests also pass when your Git configuration signs every tag.
- `golang.org/x/net` is v0.65.0, because GO-2026-7051 affects v0.63.0.

[Unreleased]: https://github.com/evcorehq/ocpiapi/compare/v0.1.0...HEAD
[v0.1.0]: https://github.com/evcorehq/ocpiapi/releases/tag/v0.1.0
