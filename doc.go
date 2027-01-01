// Package ocpiapi is the API of the EVCore OCPI engine for a CSMS. A CSMS uses
// it to connect to other platforms and, from milestone M4 on, to give and get
// the objects of OCPI.
//
// This package has no code. Each service has a package of its own:
//
//   - [github.com/evcorehq/ocpiapi/connections] manages the connections to
//     other platforms.
//
// # The other parts of the engine
//
//   - [github.com/evcorehq/ocpi] is the core. It serves the connections.
//   - [github.com/evcorehq/ocpicontract] is the contract between the engine and
//     its modules.
package ocpiapi
