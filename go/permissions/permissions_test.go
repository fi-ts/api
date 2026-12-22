package permissions

import (
	"slices"
	"strings"
	"testing"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/stretchr/testify/require"
)

func TestGetServicePermissions(t *testing.T) {
	perms := GetServicePermissions()
	require.NotNil(t, perms)
	require.Contains(t, perms.Methods, "/fits.api.v1.ProjectService/Get")
	require.Contains(t, perms.Visibility.Self, "/fits.api.v1.TokenService/Get")
	require.Equal(t, "fco.projects.get", perms.Permission["/fits.api.v1.ProjectService/Get"])
	require.Equal(t, v1.Scope_SCOPE_PROJECT, perms.Scope["/fits.api.v1.ProjectService/Get"])
	require.Equal(t, v1.Scope_SCOPE_RESOURCE, perms.Scope["/fits.api.mvm.v1.MVMService/Delete"])
	require.Equal(t, v1.Scope_SCOPE_NAMESPACE, perms.Scope["/fits.api.v1.ProviderTenantConfigService/Create"])
	require.True(t, perms.DeferredCheck["/fits.api.v1.ProviderTenantConfigService/Update"])
	require.False(t, perms.DeferredCheck["/fits.api.v1.ProviderTenantConfigService/Create"])
	require.True(t, perms.VisibleFromBelow["/fits.api.mvm.v1.ContactService/List"])
	require.False(t, perms.VisibleFromBelow["/fits.api.mvm.v1.ContactService/Create"])

	require.Equal(t, v1.RoleContext_ROLE_CONTEXT_ON_BEHALF, perms.RoleContext["/fits.api.mvm.v1.OnBehalfMVMService/Create"])
	require.NotContains(t, perms.RoleContext, "/fits.api.v1.ProjectService/Get")
}

// TestEveryMethodHasPermissionOrVisibility checks the generated tables: every method which is neither public nor self
// has exactly one permission and a scope, public and self methods have neither.
func TestEveryMethodHasPermissionOrVisibility(t *testing.T) {
	perms := GetServicePermissions()

	for method := range perms.Methods {
		var (
			public     = perms.Visibility.Public[method]
			self       = perms.Visibility.Self[method]
			permission = perms.Permission[method]
			scope      = perms.Scope[method]
		)
		require.False(t, public && self, "method %s is public and self", method)

		if public || self {
			require.Empty(t, permission, "public and self method %s must not have a permission", method)
			require.Equal(t, v1.Scope_SCOPE_UNSPECIFIED, scope, "public and self method %s must not have a scope", method)
			continue
		}

		require.Regexp(t, `^[a-z]+(\.[a-z]+){2}$`, permission, "method %s", method)
		require.NotEqual(t, v1.Scope_SCOPE_UNSPECIFIED, scope, "method %s has no scope", method)
		require.Contains(t, perms.Auditable, method)
	}

	for method := range perms.Permission {
		require.Contains(t, perms.Methods, method)
	}
	for method := range perms.VisibleFromBelow {
		require.Contains(t, perms.Permission, method, "visible from below needs a permission")
		verb := perms.Permission[method][strings.LastIndex(perms.Permission[method], ".")+1:]
		require.Contains(t, []string{"get", "list"}, verb, "method %s is visible from below but not a read method", method)
	}
	for method := range perms.DeferredCheck {
		require.Contains(t, []v1.Scope{v1.Scope_SCOPE_RESOURCE, v1.Scope_SCOPE_NAMESPACE}, perms.Scope[method], "method %s", method)
	}
}

// TestRolesCatalog checks the generated role catalog.
func TestRolesCatalog(t *testing.T) {
	perms := GetServicePermissions()

	apps := map[string]bool{}
	for _, app := range perms.Apps {
		apps[app] = true
	}
	require.Equal(t, map[string]string{"fco": "fco", "mvm": "mvm", "pcvm": "pcvm", "mvmc": "mvmc", "tcnf": "tcnf"}, perms.Apps)

	// every app has exactly viewer, editor and admin
	require.Len(t, perms.Roles, len(apps)*3)
	for app := range apps {
		for _, level := range []string{"viewer", "editor", "admin"} {
			require.Contains(t, perms.Roles, app+"."+level)
		}
	}

	// every permission is in at least one role, and only in roles of existing apps
	for _, permission := range perms.Permissions {
		var found bool
		for _, permissions := range perms.Roles {
			found = found || slices.Contains(permissions, permission)
		}
		require.True(t, found, "permission %s is in no role", permission)
		app, _, _ := strings.Cut(permission, ".")
		require.True(t, apps[app], "permission %s of unknown app", permission)
	}

	// fco.admin contains everything
	require.ElementsMatch(t, perms.Permissions, perms.Roles["fco.admin"])

	// the levels include each other
	for app := range apps {
		viewer, editor, admin := perms.Roles[app+".viewer"], perms.Roles[app+".editor"], perms.Roles[app+".admin"]
		for _, permission := range viewer {
			require.Contains(t, editor, permission, "%s.editor must contain the permissions of the viewer", app)
		}
		for _, permission := range editor {
			require.Contains(t, admin, permission, "%s.admin must contain the permissions of the editor", app)
		}
	}

	// the core roles contain the roles of all products on the same level
	for _, level := range []string{"viewer", "editor", "admin"} {
		for app := range apps {
			for _, permission := range perms.Roles[app+"."+level] {
				require.Contains(t, perms.Roles["fco."+level], permission, "fco.%s must contain %s.%s", level, app, level)
			}
		}
	}

	// product roles never contain the permissions of another app, except the navigation permission
	// which lets everybody with a binding in a tenant load the tenant
	const navigation = "fco.tenants.get"
	require.Contains(t, perms.VisibleFromBelow, "/fits.api.v1.TenantService/Get")
	require.Equal(t, navigation, perms.Permission["/fits.api.v1.TenantService/Get"])
	for role, permissions := range perms.Roles {
		app, _, _ := strings.Cut(role, ".")
		if app == "fco" {
			continue
		}
		for _, permission := range permissions {
			if permission == navigation {
				continue
			}
			require.True(t, strings.HasPrefix(permission, app+"."), "role %s contains the permission %s of another app", role, permission)
		}
	}
	for _, level := range []string{"viewer", "editor", "admin"} {
		for _, app := range []string{"mvm", "pcvm", "mvmc", "tcnf"} {
			require.Contains(t, perms.Roles[app+"."+level], navigation)
		}
	}

	// the app of a permission fits the package of the method
	for method, permission := range perms.Permission {
		app, _, _ := strings.Cut(permission, ".")
		switch {
		case strings.HasPrefix(method, "/fits.api.mvm.v1."):
			require.Equal(t, "mvm", app, method)
		case strings.HasPrefix(method, "/fits.api.pcvm.v1."):
			require.Equal(t, "pcvm", app, method)
		case strings.HasPrefix(method, "/fits.api.mvmc.v1."):
			require.Equal(t, "mvmc", app, method)
		case strings.HasPrefix(method, "/fits.api.v1.ProviderTenantConfigService/"):
			require.Equal(t, "tcnf", app, method)
		default:
			require.Equal(t, "fco", app, method)
		}
	}
}

// TestRolesMatchTodaysLevels pins the levels of the catalog to what the method options of the typed role model declared,
// see doc/permissions.md. A change here is a change of what a role may do.
func TestRolesMatchTodaysLevels(t *testing.T) {
	perms := GetServicePermissions()

	viewerOnly := func(role string, permissions ...string) {
		t.Helper()
		for _, permission := range permissions {
			require.Contains(t, perms.Roles[role], permission, role)
		}
	}
	notIn := func(role string, permissions ...string) {
		t.Helper()
		for _, permission := range permissions {
			require.NotContains(t, perms.Roles[role], permission, role)
		}
	}

	// MVM editors may not delete, reinstall, or delete disks, ips and snapshots
	viewerOnly("mvm.editor", "mvm.vms.create", "mvm.vms.update", "mvm.vms.restart", "mvm.vms.move", "mvm.disks.add", "mvm.disks.update", "mvm.ips.add", "mvm.ips.move", "mvm.snapshots.add", "mvm.contacts.create", "mvm.contacts.update")
	notIn("mvm.editor", "mvm.vms.delete", "mvm.vms.reinstall", "mvm.disks.delete", "mvm.ips.delete", "mvm.snapshots.delete")
	viewerOnly("mvm.admin", "mvm.vms.delete", "mvm.vms.reinstall", "mvm.disks.delete", "mvm.ips.delete", "mvm.snapshots.delete")
	notIn("mvm.viewer", "mvm.vms.create", "mvm.contacts.create")
	// PCVM editors may not delete, only admins
	viewerOnly("pcvm.admin", "pcvm.vms.delete")
	notIn("pcvm.editor", "pcvm.vms.delete")
	notIn("pcvm.viewer", "pcvm.vms.create")
	// core
	viewerOnly("fco.editor", "fco.projects.create", "fco.projects.update", "fco.tenants.update")
	notIn("fco.editor", "fco.projects.delete")
	notIn("fco.viewer", "fco.projects.create", "fco.tenants.update")
	// tenant configs
	viewerOnly("tcnf.editor", "tcnf.configs.create", "tcnf.configs.update")
	notIn("tcnf.editor", "tcnf.configs.delete")
	viewerOnly("tcnf.admin", "tcnf.configs.delete")
	// the core roles reach the tenant configs
	viewerOnly("fco.editor", "tcnf.configs.update")
	notIn("fco.editor", "tcnf.configs.delete")
}

func TestScopelessMethods(t *testing.T) {
	methods := GetServicePermissions().ScopelessMethods()
	require.True(t, slices.IsSorted(methods))
	require.Contains(t, methods, "/fits.api.v1.MethodService/List")
	require.Contains(t, methods, "/fits.api.v1.MethodService/TokenScopedList")
	require.Contains(t, methods, "/grpc.reflection.v1.ServerReflection/ServerReflectionInfo")
	require.NotContains(t, methods, "/fits.api.v1.ProjectService/Get")
}
