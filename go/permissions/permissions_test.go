package permissions

import (
	"testing"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/stretchr/testify/require"
)

func TestGetServicePermissions(t *testing.T) {
	perms := GetServicePermissions()
	require.NotNil(t, perms)
	// TODO more coverage
	require.Contains(t, perms.Methods, "/fits.api.v1.ProjectService/Get")
	require.Contains(t, perms.Visibility.Self, "/fits.api.v1.TokenService/Get")
	require.Contains(t, perms.Visibility.Project, "/fits.api.v1.ProjectService/Get")

	require.Equal(t, v1.RoleContext_ROLE_CONTEXT_PROVIDER, perms.RoleContext["/fits.api.mvm.v1.ProviderMVMService/Create"])
	require.Equal(t, v1.RoleContext_ROLE_CONTEXT_ON_BEHALF, perms.RoleContext["/fits.api.mvm.v1.OnBehalfMVMService/Create"])
	require.NotContains(t, perms.RoleContext, "/fits.api.v1.ProjectService/Get")
}
