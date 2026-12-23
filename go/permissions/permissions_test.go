package permissions

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestRoleCatalogRules checks the rules every role catalog has to follow, whatever its roles contain.
// What a single role may do is configuration (roles.yaml) and not tested, see doc/permissions.md.
// The generator checks the form of the catalog and of the methods.
func TestRoleCatalogRules(t *testing.T) {
	const (
		core = "fco"
		// navigation lets everybody with a binding in a tenant load the tenant,
		// it is the only permission product roles contain of another app
		navigation = "fco.tenants.get"
	)
	perms := GetServicePermissions()

	require.ElementsMatch(t, perms.Permissions, perms.Roles[core+".admin"], "the core admin may do everything")

	for _, app := range perms.Apps {
		viewer, editor, admin := perms.Roles[app+".viewer"], perms.Roles[app+".editor"], perms.Roles[app+".admin"]
		require.Subset(t, editor, viewer, "%s.editor must contain the permissions of the viewer", app)
		require.Subset(t, admin, editor, "%s.admin must contain the permissions of the editor", app)
		require.Contains(t, viewer, navigation, "%s.viewer", app)

		for _, level := range []string{"viewer", "editor", "admin"} {
			role := app + "." + level
			require.Subset(t, perms.Roles[core+"."+level], perms.Roles[role], "the core role must contain %s", role)
			if app == core {
				continue
			}
			for _, permission := range perms.Roles[role] {
				require.True(t, permission == navigation || strings.HasPrefix(permission, app+"."),
					"role %s contains the permission %s of another app", role, permission)
			}
		}
	}
}

func TestScopelessMethods(t *testing.T) {
	sp := &ServicePermissions{
		Methods:    Methods{"Whoami": {}, "Get": {}, "Version": {}},
		Visibility: Visibility{Public: map[string]bool{"Version": true}, Self: map[string]bool{"Whoami": true}},
		Permission: map[string]string{"Get": "vm.items.get"},
	}
	require.Equal(t, []string{"Version", "Whoami"}, sp.ScopelessMethods())
}
