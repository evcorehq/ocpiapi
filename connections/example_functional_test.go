//go:build !unit && !integration

package connections_test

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
func Example() {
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
	// Output: 200
}
