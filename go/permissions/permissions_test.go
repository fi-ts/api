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
}

func TestServiceResources(t *testing.T) {
	perms := GetServicePermissions()
	require.Equal(t, v1.ResourceType_RESOURCE_TYPE_MANAGED_VM, perms.ServiceResources["fits.api.mvm.v1.MVMService"])
	require.Equal(t, v1.ResourceType_RESOURCE_TYPE_MANAGED_VM, perms.ServiceResources["fits.api.mvm.v1.OnBehalfMVMService"])
	require.Equal(t, v1.ResourceType_RESOURCE_TYPE_PUBLIC_CLOUD_VM, perms.ServiceResources["fits.api.pcvm.v1.PublicCloudVMService"])
	// Core services are not restricted to a resource type.
	require.NotContains(t, perms.ServiceResources, "fits.api.v1.ProjectService")
	require.NotContains(t, perms.ServiceResources, "fits.api.v1.TenantService")
}
