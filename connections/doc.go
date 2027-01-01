// Package connections is the API of the EVCore OCPI engine for the connections
// to other platforms: our own roles, and the registration with each platform.
//
//	SetRoles           replace our own roles
//	GetRoles           read our own roles
//	CreateConnection   make the first token for another platform
//	Register           register us with another platform
//	UpdateCredentials  renew the tokens, send our roles and endpoints
//	GetConnection      read one connection
//	ListConnections    read the connections, in pages
//	DeleteConnection   unregister, and remove the connection
//
// # Order of the calls
//
// Call SetRoles first: OCPI needs at least one role to register. Then one
// platform makes a token with CreateConnection, and the other one uses it with
// Register. A person carries the token and the versions URL from one to the
// other.
//
// # Tokens
//
// Only CreateConnectionResponse and RegisterRequest hold a token. Do not log
// these two messages.
//
// # Values of the spec
//
// A role, an interface role and an image category are texts with the values of
// OCPI, such as CPO and SENDER. So the JSON of REST has the words of the spec.
//
// # Errors
//
// The engine answers with these gRPC status codes:
//
//   - InvalidArgument: a field breaks a rule that its comment gives.
//   - NotFound: there is no connection with the ID.
//   - FailedPrecondition: there are no own roles yet, the connection is not
//     registered, or a renewal is running.
//   - Unavailable: the other platform gave no valid answer.
//   - Aborted: the other platform refused.
//
// # REST
//
// [RegisterConnectionServiceHandler] adds the REST paths to a grpc-gateway mux.
// They start with /v1/roles and /v1/connections.
//
// The core of the engine serves this API. This package holds the generated code
// only. It comes from connections.proto in proto/ocpiapi/connections/v1. Do not
// edit the .pb.go files: change the proto and run "make proto".
package connections
