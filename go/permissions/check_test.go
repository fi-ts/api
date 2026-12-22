package permissions

import (
	"testing"

	"github.com/stretchr/testify/require"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
)

// These tests explain the permission check, one test per rule. They use a small invented api and never real methods
// or roles: what a real role may do is configuration (roles.yaml, doc/permissions.md) and not tested.

const (
	tenant   = "tenants/abc"
	projectA = "tenants/abc/projects/aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	projectB = "tenants/abc/projects/bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	vm1      = projectA + "/vm/11111111-1111-4111-8111-111111111111"
	vm2      = projectA + "/vm/22222222-2222-4222-8222-222222222222"
	config   = "tenants/abc/namespaces/fce/configs/settings"

	otherTenant        = "tenants/xyz"
	otherTenantProject = "tenants/xyz/projects/aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	allTenants         = "tenants/*"
)

var api = &ServicePermissions{
	Methods: Methods{
		"GetVM": {}, "ListVMs": {}, "CreateVM": {}, "ListContacts": {}, "CreateContact": {},
		"OnBehalfCreateVM": {}, "CreateConfig": {}, "UpdateConfig": {}, "Version": {}, "Whoami": {},
	},
	Permission: map[string]string{
		"GetVM":            "vm.items.get",
		"ListVMs":          "vm.items.list",
		"CreateVM":         "vm.items.create",
		"ListContacts":     "vm.contacts.list",
		"CreateContact":    "vm.contacts.create",
		"OnBehalfCreateVM": "vm.items.create",
		"CreateConfig":     "cfg.items.create",
		"UpdateConfig":     "cfg.items.update",
	},
	Scope: map[string]v1.Scope{
		"GetVM":            v1.Scope_SCOPE_RESOURCE,
		"ListVMs":          v1.Scope_SCOPE_PROJECT,
		"CreateVM":         v1.Scope_SCOPE_PROJECT,
		"ListContacts":     v1.Scope_SCOPE_TENANT,
		"CreateContact":    v1.Scope_SCOPE_TENANT,
		"OnBehalfCreateVM": v1.Scope_SCOPE_PROJECT,
		"CreateConfig":     v1.Scope_SCOPE_NAMESPACE,
		"UpdateConfig":     v1.Scope_SCOPE_NAMESPACE,
	},
	VisibleFromBelow: map[string]bool{"ListVMs": true, "ListContacts": true},
	DeferredCheck:    map[string]bool{"UpdateConfig": true},
	RoleContext: RoleContext{
		"OnBehalfCreateVM": v1.RoleContext_ROLE_CONTEXT_ON_BEHALF,
		"CreateConfig":     v1.RoleContext_ROLE_CONTEXT_PROVIDER,
		"UpdateConfig":     v1.RoleContext_ROLE_CONTEXT_PROVIDER,
	},
	Visibility: Visibility{Public: map[string]bool{"Version": true}, Self: map[string]bool{"Whoami": true}},
}

// can reports whether somebody with these grants may call the method on the path.
func can(method, path string, grants ...*v1.Grant) bool {
	return api.Allowed(grants, method, path)
}

// grant is a normal grant of a customer.
func grant(scope string, permissions ...string) *v1.Grant {
	return &v1.Grant{Scope: scope, Permissions: permissions}
}

// providerGrant is a grant of the provider on its own tenant.
func providerGrant(scope string, permissions ...string) *v1.Grant {
	return &v1.Grant{Scope: scope, Permissions: permissions, Context: v1.RoleContext_ROLE_CONTEXT_PROVIDER}
}

// onBehalfGrant is a grant of the provider on the tenant of a customer.
func onBehalfGrant(scope string, permissions ...string) *v1.Grant {
	return &v1.Grant{Scope: scope, Permissions: permissions, Context: v1.RoleContext_ROLE_CONTEXT_ON_BEHALF}
}

// Where: a grant works on its path and everything below it.

func TestGrantWorksOnItsPathAndBelow(t *testing.T) {
	require.True(t, can("CreateVM", projectA, grant(projectA, "vm.items.create")))
	require.True(t, can("CreateVM", projectA, grant(tenant, "vm.items.create")))
	require.True(t, can("GetVM", vm1, grant(tenant, "vm.items.get")))
}

func TestGrantDoesNotWorkBesideOrAboveItsPath(t *testing.T) {
	require.False(t, can("CreateVM", projectB, grant(projectA, "vm.items.create")), "another project")
	require.False(t, can("GetVM", vm2, grant(vm1, "vm.items.get")), "another vm")
	require.False(t, can("CreateVM", projectA, grant(vm1, "vm.items.create")), "the project above the vm")
}

func TestGrantDoesNotReachAnotherTenant(t *testing.T) {
	require.False(t, can("CreateVM", projectA, grant(otherTenant, "vm.items.create")))
	require.False(t, can("CreateVM", projectA, grant(otherTenantProject, "vm.items.create")), "same project uuid")
	require.False(t, can("CreateVM", projectA, grant("tenants/ab", "vm.items.create")), "ab is only a prefix of abc")
}

// What: the grant contains the permission of the method.

func TestGrantNeedsThePermissionOfTheMethod(t *testing.T) {
	require.False(t, can("CreateVM", projectA, grant(tenant, "vm.items.get")))
	require.False(t, can("CreateVM", projectA), "no grants")
}

func TestGrantsAreCheckedOneByOne(t *testing.T) {
	grants := []*v1.Grant{grant(tenant, "vm.items.list"), grant(projectA, "vm.items.create")}

	require.True(t, can("CreateVM", projectA, grants...))
	require.False(t, can("CreateVM", projectB, grants...), "create is only granted on project a")
}

// Visible from below: marked reads also accept a grant below the path.

func TestVisibleFromBelow(t *testing.T) {
	require.True(t, can("ListContacts", tenant, grant(projectA, "vm.contacts.list")))
	require.True(t, can("ListVMs", projectA, grant(vm1, "vm.items.list")))

	require.False(t, can("CreateContact", tenant, grant(projectA, "vm.contacts.create")), "not marked")
	require.False(t, can("ListContacts", tenant, grant(projectA, "vm.items.list")), "without the permission")
	require.False(t, can("ListVMs", projectA, grant(projectB, "vm.items.list")), "beside is not below")
	require.False(t, can("ListContacts", tenant, grant(otherTenantProject, "vm.contacts.list")), "below another tenant")
}

// Context: normal, provider and on-behalf grants open different doors.

func TestOnBehalfMethodsNeedAnOnBehalfGrant(t *testing.T) {
	require.True(t, can("OnBehalfCreateVM", projectA, onBehalfGrant(tenant, "vm.items.create")))
	require.False(t, can("OnBehalfCreateVM", projectA, grant(tenant, "vm.items.create")))
	require.False(t, can("OnBehalfCreateVM", projectA, providerGrant(tenant, "vm.items.create")))
}

func TestOnBehalfGrantsDoNotReachCustomerMethods(t *testing.T) {
	require.False(t, can("CreateVM", projectA, onBehalfGrant(tenant, "vm.items.create")))
	require.True(t, can("ListContacts", tenant, onBehalfGrant(tenant, "vm.contacts.list")), "except reads visible from below")
}

func TestProviderMethodsNeedAGrantOfTheProvider(t *testing.T) {
	require.True(t, can("CreateConfig", config, providerGrant(tenant, "cfg.items.create")))
	require.True(t, can("CreateConfig", config, onBehalfGrant(tenant, "cfg.items.create")))
	require.False(t, can("CreateConfig", config, grant(tenant, "cfg.items.create")))
}

func TestProviderMethodsCompareWhoGrantedTheBinding(t *testing.T) {
	const provider = v1.RoleContext_ROLE_CONTEXT_PROVIDER

	require.True(t, ContextMatches(provider, "fits", provider, "fits", false))
	require.False(t, ContextMatches(provider, "evil", provider, "fits", false))
	require.True(t, ContextMatches(provider, "", provider, "fits", false), "grants do not know who granted them")
}

func TestOnlyOnBehalfGrantsMayUseAllTenants(t *testing.T) {
	require.True(t, can("OnBehalfCreateVM", projectA, onBehalfGrant(allTenants, "vm.items.create")))
	require.False(t, can("CreateVM", projectA, grant(allTenants, "vm.items.create")))
	require.False(t, can("ListContacts", tenant, grant(allTenants, "vm.contacts.list")))
	require.False(t, can("ListContacts", allTenants, onBehalfGrant(allTenants, "vm.contacts.list")), "never as path of a request")
}

// Deferred check: before the config is loaded only its tenant is known, the service checks again with the full path.

func TestDeferredCheck(t *testing.T) {
	onConfig := onBehalfGrant(config, "cfg.items.update", "cfg.items.create")

	require.True(t, can("UpdateConfig", tenant, onConfig), "before loading")
	require.True(t, can("UpdateConfig", config, onConfig), "after loading")
	require.False(t, can("UpdateConfig", "tenants/abc/namespaces/fce/configs/other", onConfig), "another config was loaded")
	require.False(t, can("CreateConfig", tenant, onConfig), "not marked")
}

// Everything which is not understood is denied.

func TestPublicAndSelfMethodsNeedNoGrant(t *testing.T) {
	require.True(t, can("Version", ""))
	require.True(t, can("Whoami", ""))
}

func TestUnknownMethodIsDenied(t *testing.T) {
	require.False(t, can("Unknown", tenant, grant(tenant, "vm.items.get")))
}

func TestPathMustFitTheMethod(t *testing.T) {
	everything := grant(tenant, "vm.items.get", "vm.items.create")

	require.False(t, can("CreateVM", tenant, everything), "needs a project")
	require.False(t, can("CreateVM", vm1, everything), "needs a project")
	require.False(t, can("GetVM", projectA, everything), "needs a vm")
	require.False(t, can("GetVM", projectA+"/db/11111111-1111-4111-8111-111111111111", everything), "resource of another app")
}

// Scoped api keys: a key may only do what both the user and the restrictions of the key allow.

func TestIntersect(t *testing.T) {
	user := []*v1.Grant{grant(tenant, "vm.items.get", "vm.items.create")}

	key := Intersect(user, []*v1.Grant{grant(projectA, "vm.items.get", "vm.items.list")})
	require.Len(t, key, 1)
	require.Equal(t, projectA, key[0].GetScope(), "the smaller scope wins")
	require.Equal(t, []string{"vm.items.get"}, key[0].GetPermissions(), "only what both contain")

	key = Intersect([]*v1.Grant{grant(projectA, "vm.items.get")}, []*v1.Grant{grant(tenant, "vm.items.get")})
	require.Len(t, key, 1)
	require.Equal(t, projectA, key[0].GetScope(), "a key never gets more than the user has")
}

func TestIntersectWithoutOverlapIsEmpty(t *testing.T) {
	user := []*v1.Grant{grant(projectA, "vm.items.get")}

	require.Empty(t, Intersect(user, nil), "no restrictions never mean everything")
	require.Empty(t, Intersect(user, []*v1.Grant{grant(projectB, "vm.items.get")}), "another project")
	require.Empty(t, Intersect(user, []*v1.Grant{grant(projectA, "vm.items.list")}), "another permission")
	require.Empty(t, Intersect(user, []*v1.Grant{onBehalfGrant(projectA, "vm.items.get")}), "another context")
	require.Empty(t, Intersect(user, []*v1.Grant{grant(allTenants, "vm.items.get")}), "all tenants without on-behalf")
}

// Roles become grants.

func TestGrantsFor(t *testing.T) {
	sp := &ServicePermissions{Roles: map[string][]string{"vm.viewer": {"vm.items.get"}}}

	grants := sp.GrantsFor([]*v1.RoleBinding{
		{Role: "vm.viewer", Scope: tenant, Context: v1.RoleContext_ROLE_CONTEXT_ON_BEHALF},
		{Role: "unknown.viewer", Scope: tenant},
	})
	require.Len(t, grants, 1, "an unknown role grants nothing")
	require.Equal(t, tenant, grants[0].GetScope())
	require.Equal(t, []string{"vm.items.get"}, grants[0].GetPermissions())
	require.Equal(t, v1.RoleContext_ROLE_CONTEXT_ON_BEHALF, grants[0].GetContext())
}

// Paths.

func TestParseScope(t *testing.T) {
	for _, path := range []string{tenant, "tenants/john.doe@github", allTenants, projectA, vm1, config} {
		p, err := ParseScope(path)
		require.NoError(t, err)
		require.Equal(t, path, p.String())
	}

	for _, path := range []string{
		"",
		"tenants/",
		"tenants/abc/",
		"tenants/ABC",
		"tenants/foo*",
		"tenants/ab/../abc",
		"tenants/abc/projects/staging",
		"tenants/abc/projects/*",
		"tenants/abc/projects/AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA",
		vm1 + "/more",
		"tenants/abc/namespaces/fce",
	} {
		_, err := ParseScope(path)
		require.Error(t, err, path)
		require.False(t, Covers(path, v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED, tenant), "an invalid path grants nothing: %s", path)
		require.False(t, Covers(tenant, v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED, path), "an invalid path is never allowed: %s", path)
	}
}

func TestPathBuilders(t *testing.T) {
	const project, vm = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "11111111-1111-4111-8111-111111111111"

	built := func(path string, err error) string {
		require.NoError(t, err)
		return path
	}
	require.Equal(t, tenant, built(TenantPath("abc")))
	require.Equal(t, projectA, built(ProjectPath("abc", project)))
	require.Equal(t, vm1, built(ResourcePath("abc", project, "vm", vm)))
	require.Equal(t, config, built(ConfigPath("abc", "fce", "settings")))

	rejected := func(path string, err error) {
		t.Helper()
		require.Error(t, err)
		require.Empty(t, path)
	}
	rejected(TenantPath("*"))
	rejected(TenantPath("a/b"))
	rejected(ProjectPath("abc", "staging"))
	rejected(ResourcePath("abc", project, "vm/x", vm))
	rejected(ResourcePath("abc", project, "vm", "*"))
	rejected(ConfigPath("abc", "FCE", "settings"))
	rejected(ConfigPath("abc", "fce", "a/b"))
}
