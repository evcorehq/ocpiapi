# connections

```go
import "github.com/evcorehq/ocpiapi/connections"
```

Package connections is the API of the EVCore OCPI engine for the connections to
other platforms: our own roles, and the registration with each platform.

```text
SetRoles           replace our own roles
GetRoles           read our own roles
CreateConnection   make the first token for another platform
Register           register us with another platform
UpdateCredentials  renew the tokens, send our roles and endpoints
GetConnection      read one connection
ListConnections    read the connections, in pages
DeleteConnection   unregister, and remove the connection
```

The package reference also explains:

- [Order of the calls](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections#hdr-Order_of_the_calls)
- [Tokens](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections#hdr-Tokens)
- [Values of the spec](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections#hdr-Values_of_the_spec)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections#hdr-Errors)
- [REST](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections#hdr-REST)

## Example

A CSMS sets the roles of its platform over REST, before the first connection.

```go
package main

import (
    "context"
    "fmt"
    "net/http"
    "net/http/httptest"
    "strings"

    "github.com/evcorehq/ocpiapi/connections"
    "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

// roleServer stands for the core of the engine.
type roleServer struct {
    connections.UnimplementedConnectionServiceServer
}

func (roleServer) SetRoles(
    _ context.Context, request *connections.SetRolesRequest,
) (*connections.SetRolesResponse, error) {
    response := new(connections.SetRolesResponse)
    response.Roles = request.GetRoles()

    return response, nil
}

// A CSMS sets the roles of its platform over REST, before the first connection.
func main() {
    mux := runtime.NewServeMux()

    err := connections.RegisterConnectionServiceHandlerServer(
        context.Background(), mux, new(roleServer),
    )
    if err != nil {
        fmt.Println(err)

        return
    }

    request := httptest.NewRequestWithContext(
        context.Background(), http.MethodPut, "/v1/roles",
        strings.NewReader(`{"roles": [{
            "role": "CPO",
            "countryCode": "NL",
            "partyId": "TNM",
            "businessDetails": {"name": "The New Motion"}
        }]}`),
    )
    response := httptest.NewRecorder()
    mux.ServeHTTP(response, request)

    fmt.Println(response.Code)
}
```

Output:

```text
200
```

## Reference

| Name | What it is |
| --- | --- |
| [`RegisterConnectionServiceHandler`](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections#RegisterConnectionServiceHandler) | RegisterConnectionServiceHandler registers the http handlers for service ConnectionService to "mux". |
| [`RegisterConnectionServiceHandlerClient`](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections#RegisterConnectionServiceHandlerClient) | RegisterConnectionServiceHandlerClient registers the http handlers for service ConnectionService to "mux". |
| [`RegisterConnectionServiceHandlerFromEndpoint`](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections#RegisterConnectionServiceHandlerFromEndpoint) | RegisterConnectionServiceHandlerFromEndpoint is same as RegisterConnectionServiceHandler but automatically dials to "endpoint" and closes the connection when "ctx" gets done. |
| [`RegisterConnectionServiceHandlerServer`](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections#RegisterConnectionServiceHandlerServer) | RegisterConnectionServiceHandlerServer registers the http handlers for service ConnectionService to "mux". |
| [`ConnectionServiceClient`](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections#ConnectionServiceClient) | ConnectionServiceClient is the client API for ConnectionService service. |
| [`ConnectionServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections#ConnectionServiceServer) | ConnectionServiceServer is the server API for ConnectionService service. |
| [`UnsafeConnectionServiceServer`](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections#UnsafeConnectionServiceServer) | UnsafeConnectionServiceServer may be embedded to opt out of forward compatibility for this service. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpiapi/connections).
This package is part of [`ocpiapi`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
