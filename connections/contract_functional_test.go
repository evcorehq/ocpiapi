//go:build !unit && !integration

package connections_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpiapi/connections"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// connectionID is the ID in the path of each request.
const connectionID = "0a1b"

// The service has exactly these operations, and each one has one REST path.
func TestService_Operations(t *testing.T) {
	t.Parallel()

	want := []struct{ name, method, path string }{
		{"SetRoles", http.MethodPut, "/v1/roles"},
		{"GetRoles", http.MethodGet, "/v1/roles"},
		{"CreateConnection", http.MethodPost, "/v1/connections"},
		{"Register", http.MethodPost, "/v1/connections:register"},
		{
			"UpdateCredentials", http.MethodPost,
			"/v1/connections/0a1b:updateCredentials",
		},
		{"GetConnection", http.MethodGet, "/v1/connections/0a1b"},
		{"ListConnections", http.MethodGet, "/v1/connections"},
		{"DeleteConnection", http.MethodDelete, "/v1/connections/0a1b"},
	}

	methods := connections.File_ocpiapi_connections_v1_connections_proto.
		Services().ByName("ConnectionService").Methods()
	if methods.Len() != len(want) {
		t.Errorf("the service has %d operations, want %d",
			methods.Len(), len(want))
	}

	for _, operation := range want {
		if got := called(t, operation.method, operation.path); got !=
			operation.name {
			t.Errorf("%s %s calls %q, want %q",
				operation.method, operation.path, got, operation.name)
		}
	}
}

// Each field that holds a credentials token has debug_redact, so a tool that
// prints a message can hide it. Only these messages have one.
func TestTokens_AreRedacted(t *testing.T) {
	t.Parallel()

	want := []protoreflect.Name{"CreateConnectionResponse", "RegisterRequest"}

	var got []protoreflect.Name

	messages := connections.File_ocpiapi_connections_v1_connections_proto.
		Messages()
	for index := range messages.Len() {
		field := messages.Get(index).Fields().ByName("token")
		if field == nil {
			continue
		}

		got = append(got, messages.Get(index).Name())

		options, isField := field.Options().(*descriptorpb.FieldOptions)
		if !isField || !options.GetDebugRedact() {
			t.Errorf("%s has no debug_redact", field.FullName())
		}
	}

	slices.Sort(got)

	if !slices.Equal(got, want) {
		t.Errorf("a token is in %v, want %v", got, want)
	}
}

// called sends the request to the REST handler and returns the operation that
// the server got.
func called(t *testing.T, method, path string) string {
	t.Helper()

	var (
		server recorder
		mux    = runtime.NewServeMux()
	)

	err := connections.RegisterConnectionServiceHandlerServer(
		t.Context(), mux, &server,
	)
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequestWithContext(
		t.Context(), method, path, strings.NewReader("{}"),
	)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Errorf("%s gives %d, want 200", path, response.Code)
	}

	return server.operation
}

// recorder is a server that keeps the name of the operation that it got.
type recorder struct {
	connections.UnimplementedConnectionServiceServer

	operation string
}

func (r *recorder) SetRoles(
	context.Context, *connections.SetRolesRequest,
) (*connections.SetRolesResponse, error) {
	r.operation = "SetRoles"

	return new(connections.SetRolesResponse), nil
}

func (r *recorder) GetRoles(
	context.Context, *connections.GetRolesRequest,
) (*connections.GetRolesResponse, error) {
	r.operation = "GetRoles"

	return new(connections.GetRolesResponse), nil
}

func (r *recorder) CreateConnection(
	context.Context, *connections.CreateConnectionRequest,
) (*connections.CreateConnectionResponse, error) {
	r.operation = "CreateConnection"

	return new(connections.CreateConnectionResponse), nil
}

func (r *recorder) Register(
	context.Context, *connections.RegisterRequest,
) (*connections.RegisterResponse, error) {
	r.operation = "Register"

	return new(connections.RegisterResponse), nil
}

func (r *recorder) UpdateCredentials(
	_ context.Context, request *connections.UpdateCredentialsRequest,
) (*connections.UpdateCredentialsResponse, error) {
	if request.GetConnectionId() == connectionID {
		r.operation = "UpdateCredentials"
	}

	return new(connections.UpdateCredentialsResponse), nil
}

func (r *recorder) GetConnection(
	_ context.Context, request *connections.GetConnectionRequest,
) (*connections.GetConnectionResponse, error) {
	if request.GetConnectionId() == connectionID {
		r.operation = "GetConnection"
	}

	return new(connections.GetConnectionResponse), nil
}

func (r *recorder) ListConnections(
	context.Context, *connections.ListConnectionsRequest,
) (*connections.ListConnectionsResponse, error) {
	r.operation = "ListConnections"

	return new(connections.ListConnectionsResponse), nil
}

func (r *recorder) DeleteConnection(
	_ context.Context, request *connections.DeleteConnectionRequest,
) (*connections.DeleteConnectionResponse, error) {
	if request.GetConnectionId() == connectionID {
		r.operation = "DeleteConnection"
	}

	return new(connections.DeleteConnectionResponse), nil
}
