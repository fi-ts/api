package permissions

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestIsAuditable(t *testing.T) {
	tests := []struct {
		name      string
		procedure string
		want      bool
	}{
		{
			name:      "included method",
			procedure: "/fits.api.v1.TokenService/Revoke",
			want:      true,
		},
		{
			name:      "excluded method",
			procedure: "/fits.api.v1.VersionService/Get",
			want:      false,
		},
		{
			// role_context follows the auditing option in the proto and must not override it.
			name:      "excluded method with options after auditing",
			procedure: "/fits.api.mvm.v1.OnBehalfMVMService/Get",
			want:      false,
		},
		{
			name:      "reflection v1 is not audited",
			procedure: "/grpc.reflection.v1.ServerReflection/ServerReflectionInfo",
			want:      false,
		},
		{
			name:      "reflection v1alpha is not audited",
			procedure: "/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo",
			want:      false,
		},
		{
			name:      "unknown method is audited",
			procedure: "/fits.api.v1.UnknownService/Get",
			want:      true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, isAuditableOf(t, tt.procedure))
		})
	}
}

// isAuditableOf serves procedure in-process and returns what IsAuditable
// reports for the request the handler receives.
func isAuditableOf(t *testing.T, procedure string) bool {
	t.Helper()

	var got bool
	mux := http.NewServeMux()
	mux.Handle(procedure, connect.NewUnaryHandler(procedure,
		func(_ context.Context, req *connect.Request[emptypb.Empty]) (*connect.Response[emptypb.Empty], error) {
			got = IsAuditable(req)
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
