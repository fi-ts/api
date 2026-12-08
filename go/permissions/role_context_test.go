package permissions

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
)

// TestGetRoleContext checks that GetRoleContext resolves the role context from
// the procedure of a real connect request.
func TestGetRoleContext(t *testing.T) {
	tests := []struct {
		name      string
		procedure string
		want      v1.RoleContext
	}{
		{
			name:      "on-behalf method",
			procedure: "/fits.api.mvm.v1.OnBehalfMVMService/Create",
			want:      v1.RoleContext_ROLE_CONTEXT_ON_BEHALF,
		},
		{
			name:      "provider method",
			procedure: "/fits.api.v1.ProviderTenantConfigService/Create",
			want:      v1.RoleContext_ROLE_CONTEXT_PROVIDER,
		},
		{
			name:      "project method",
			procedure: "/fits.api.v1.ProjectService/Get",
			want:      v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED,
		},
		{
			name:      "unknown method",
			procedure: "/fits.api.v1.UnknownService/Get",
			want:      v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, roleContextOf(t, tt.procedure))
		})
	}
}

// roleContextOf serves procedure in-process and returns the role context
// GetRoleContext reports for the request the handler receives.
func roleContextOf(t *testing.T, procedure string) v1.RoleContext {
	t.Helper()

	var got v1.RoleContext
	mux := http.NewServeMux()
	mux.Handle(procedure, connect.NewUnaryHandler(procedure,
		func(_ context.Context, req *connect.Request[emptypb.Empty]) (*connect.Response[emptypb.Empty], error) {
			got = GetRoleContext(req)
			return connect.NewResponse(&emptypb.Empty{}), nil
		},
	))
	server := httptest.NewServer(mux)
	defer server.Close()

	client := connect.NewClient[emptypb.Empty, emptypb.Empty](server.Client(), server.URL+procedure)
	_, err := client.CallUnary(context.Background(), connect.NewRequest(&emptypb.Empty{}))
	require.NoError(t, err)

	return got
}

// TestRoleContextConventions checks the conventions on the generated
// permissions: role contexts only exist on Provider*/OnBehalf* services, match
// the service prefix, and are declared on every rpc of such a service.
func TestRoleContextConventions(t *testing.T) {
	perms := GetServicePermissions()

	for method, rc := range perms.RoleContext {
		require.Contains(t, perms.Methods, method, "role context declared for unknown method")

		want, ok := expectedRoleContextOf(method)
		require.True(t, ok, "method %s declares role context %s outside a Provider*/OnBehalf* service", method, rc)
		require.Equal(t, want, rc, "method %s declares the wrong role context", method)
	}

	for method := range perms.Methods {
		want, ok := expectedRoleContextOf(method)
		if !ok {
			continue
		}
		require.Equal(t, want, perms.RoleContext[method], "method %s is missing its role context", method)
	}
}

// expectedRoleContextOf derives the required role context from the service
// name of a procedure like "/fits.api.mvm.v1.OnBehalfMVMService/Create".
func expectedRoleContextOf(procedure string) (v1.RoleContext, bool) {
	fullService, _, _ := strings.Cut(strings.TrimPrefix(procedure, "/"), "/")
	service := fullService[strings.LastIndex(fullService, ".")+1:]

	switch {
	case strings.HasPrefix(service, "Provider"):
		return v1.RoleContext_ROLE_CONTEXT_PROVIDER, true
	case strings.HasPrefix(service, "OnBehalf"):
		return v1.RoleContext_ROLE_CONTEXT_ON_BEHALF, true
	default:
		return v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED, false
	}
}
