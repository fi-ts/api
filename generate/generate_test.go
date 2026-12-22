package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/stretchr/testify/require"
)

// testCatalog is a valid catalog for testProto.
const testCatalog = `
apps:
  fco: fco
  mvm: mvm
roles:
  fco.viewer: [mvm.viewer]
  fco.editor: [fco.viewer, mvm.editor]
  fco.admin: ["*"]
  mvm.viewer: [mvm.*.get]
  mvm.editor: [mvm.viewer]
  mvm.admin: ["mvm.*.*"]
`

// testProto is a valid proto of package fits.api.mvm.v1, rpcs is replaced by the rpcs to test.
const testProto = `syntax = "proto3";
package fits.api.mvm.v1;

service VMService {
%s
}

message VMServiceGetRequest { string uuid = 1; string project_uuid = 2; }
message VMServiceGetResponse {}
message VMServiceListRequest { string project_uuid = 1; }
message VMServiceCreateRequest { string project_uuid = 1; }
message VMServiceDeleteRequest { string uuid = 1; string project_uuid = 2; }
message VMServiceValidateCreateRequest { VMServiceCreateRequest create = 1; }
message VMServiceTenantRequest { string tenant = 1; }
message VMServiceBothRequest { string uuid = 1; string id = 2; string project_uuid = 3; }
message VMServiceEmptyRequest {}
message VMServiceConfigRequest { string tenant = 1; string namespace = 2; string key = 3; }
message VMServiceProjectOnlyRequest { string project = 1; string project_uuid = 2; }
`

const rpcGet = `rpc Get(VMServiceGetRequest) returns (VMServiceGetResponse) {
  option (fits.api.v1.permission) = "mvm.vms.get";
  option (fits.api.v1.auditing) = AUDITING_EXCLUDED;
}`

// setup writes the protos and the catalog to a temporary directory and returns their paths.
func setup(t *testing.T, protos map[string]string, catalog string) (protoRoot, catalogFile string) {
	t.Helper()

	dir := t.TempDir()
	protoRoot = filepath.Join(dir, "proto")
	require.NoError(t, os.MkdirAll(protoRoot, 0o755))
	for name, content := range protos {
		require.NoError(t, os.WriteFile(filepath.Join(protoRoot, name), []byte(content), 0o600))
	}

	catalogFile = filepath.Join(dir, "roles.yaml")
	require.NoError(t, os.WriteFile(catalogFile, []byte(catalog), 0o600))

	return protoRoot, catalogFile
}

// generateRpcs runs the generator on a service with the given rpcs and the test catalog.
func generateRpcs(t *testing.T, rpcs ...string) error {
	t.Helper()
	protoRoot, catalogFile := setup(t, map[string]string{"vm.proto": strings.Replace(testProto, "%s", strings.Join(rpcs, "\n"), 1)}, testCatalog)
	_, err := servicePermissions(protoRoot, catalogFile)
	return err
}

func rpc(name, request, options string) string {
	return "rpc " + name + "(" + request + ") returns (VMServiceGetResponse) {\n" + options + "\n}"
}

func Test_deriveScope(t *testing.T) {
	tests := []struct {
		name    string
		fields  []string
		want    v1.Scope
		wantErr string
	}{
		{name: "tenant", fields: []string{"tenant"}, want: v1.Scope_SCOPE_TENANT},
		{name: "tenant with other fields", fields: []string{"tenant", "first_name", "location_uuid"}, want: v1.Scope_SCOPE_TENANT},
		{name: "project", fields: []string{"project_uuid", "name"}, want: v1.Scope_SCOPE_PROJECT},
		{name: "project by the legacy field", fields: []string{"project"}, want: v1.Scope_SCOPE_PROJECT},
		{name: "project wins over tenant", fields: []string{"tenant", "project_uuid"}, want: v1.Scope_SCOPE_PROJECT},
		{name: "resource by uuid", fields: []string{"uuid", "project_uuid"}, want: v1.Scope_SCOPE_RESOURCE},
		{name: "resource by id", fields: []string{"id", "project_uuid"}, want: v1.Scope_SCOPE_RESOURCE},
		{name: "uuid without a project is not a resource", fields: []string{"tenant", "uuid"}, want: v1.Scope_SCOPE_TENANT},
		{name: "namespace", fields: []string{"tenant", "namespace", "key"}, want: v1.Scope_SCOPE_NAMESPACE},
		{name: "namespace needs a tenant", fields: []string{"namespace", "key"}, wantErr: "namespace but no tenant"},
		{name: "uuid and id", fields: []string{"uuid", "id", "project_uuid"}, wantErr: "uuid and an id field"},
		{name: "project_uuid and project", fields: []string{"project_uuid", "project"}, wantErr: "project_uuid and a project field"},
		{name: "nothing", fields: []string{"name", "labels"}, wantErr: "no scope can be derived"},
		{name: "only a uuid", fields: []string{"uuid"}, wantErr: "no scope can be derived"},
		{name: "no fields", wantErr: "no scope can be derived"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := deriveScope(tt.fields)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_globMatches(t *testing.T) {
	require.True(t, globMatches("mvm.*.get", "mvm.vms.get"))
	require.True(t, globMatches("*.*.get", "mvmc.hosts.get"))
	require.True(t, globMatches("mvm.vms.get", "mvm.vms.get"))
	require.False(t, globMatches("mvm.*.get", "mvmc.hosts.get"), "a segment is matched as a whole, mvm must not match mvmc")
	require.False(t, globMatches("mvm.*.get", "mvm.vms.list"))
	require.False(t, globMatches("mvm.*.*", "mvm.vms"), "the number of segments must be equal")
	require.False(t, globMatches("mvm.*", "mvm.vms.get"), "the number of segments must be equal")
}

func Test_catalog_expand(t *testing.T) {
	declared := []string{"fco.projects.get", "mvm.vms.create", "mvm.vms.delete", "mvm.vms.get", "mvm.vms.list", "mvmc.hosts.get"}

	// newCatalog returns a valid catalog for the declared permissions of apps fco, mvm and mvmc, which overrides can change.
	newCatalog := func(override map[string][]string) *catalog {
		c := &catalog{
			Apps: map[string]string{"fco": "fco", "mvm": "mvm", "mvmc": "mvmc"},
			Roles: map[string][]string{
				"fco.viewer":  {"fco.*.get", "mvm.viewer", "mvmc.viewer"},
				"fco.editor":  {"fco.viewer", "mvm.editor", "mvmc.editor"},
				"fco.admin":   {"*"},
				"mvm.viewer":  {"mvm.*.get", "mvm.*.list"},
				"mvm.editor":  {"mvm.viewer", "mvm.vms.create"},
				"mvm.admin":   {"mvm.editor", "mvm.vms.delete"},
				"mvmc.viewer": {"mvmc.*.get"},
				"mvmc.editor": {"mvmc.viewer"},
				"mvmc.admin":  {"mvmc.editor"},
			},
		}
		for role, entries := range override {
			if entries == nil {
				delete(c.Roles, role)
				continue
			}
			c.Roles[role] = entries
		}
		return c
	}

	t.Run("valid", func(t *testing.T) {
		roles, err := newCatalog(nil).expand(declared)
		require.NoError(t, err)

		require.Equal(t, []string{"mvm.vms.get", "mvm.vms.list"}, roles["mvm.viewer"])
		require.Equal(t, []string{"mvm.vms.create", "mvm.vms.get", "mvm.vms.list"}, roles["mvm.editor"])
		require.Equal(t, []string{"mvm.vms.create", "mvm.vms.delete", "mvm.vms.get", "mvm.vms.list"}, roles["mvm.admin"])
		require.Equal(t, declared, roles["fco.admin"], "a * alone matches everything")
		require.NotContains(t, roles["mvm.viewer"], "mvmc.hosts.get", "mvm.*.get must not match mvmc permissions")
		require.Equal(t, []string{"mvmc.hosts.get"}, roles["mvmc.viewer"])
		require.Equal(t, []string{"fco.projects.get", "mvm.vms.get", "mvm.vms.list", "mvmc.hosts.get"}, roles["fco.viewer"], "includes are expanded")
	})

	tests := []struct {
		name     string
		override map[string][]string
		declared []string
		wantErr  string
	}{
		{name: "cycle", override: map[string][]string{"mvm.viewer": {"mvm.admin"}}, wantErr: "role include cycle"},
		{name: "self include", override: map[string][]string{"mvm.viewer": {"mvm.viewer"}}, wantErr: "role include cycle"},
		{name: "unknown role", override: map[string][]string{"mvm.viewer": {"mvm.*.get", "pcvm.viewer"}}, wantErr: `unknown role "pcvm.viewer"`},
		{name: "unknown permission", override: map[string][]string{"mvm.editor": {"mvm.viewer", "mvm.vms.restart"}}, wantErr: `unknown permission "mvm.vms.restart"`},
		{name: "glob without a match", override: map[string][]string{"mvm.viewer": {"mvm.*.get", "mvm.*.watch"}}, wantErr: `glob "mvm.*.watch" does not match any permission`},
		{name: "glob of the wrong form", override: map[string][]string{"mvm.viewer": {"mvm.*"}}, wantErr: `glob "mvm.*" must have the form`},
		{name: "glob in a segment", override: map[string][]string{"mvm.viewer": {"mvm.v*.get"}}, wantErr: `glob "mvm.v*.get" must have the form`},
		{name: "garbage entry", override: map[string][]string{"mvm.viewer": {"MVM"}}, wantErr: `entry "MVM" is neither a permission, a glob nor a role`},
		{name: "role without a level", override: map[string][]string{"mvm.owner": {"mvm.vms.get"}}, wantErr: `role "mvm.owner" must have the form`},
		{name: "role of an unknown app", override: map[string][]string{"pcvm.viewer": {"mvm.vms.get"}}, wantErr: `app "pcvm" which is not declared in apps`},
		{name: "app without admin", override: map[string][]string{"mvmc.admin": nil}, wantErr: `app "mvmc" has no role mvmc.admin`},
		{name: "permission in no role", override: map[string][]string{"fco.admin": {"fco.*.get", "mvm.admin", "mvmc.admin"}, "mvm.admin": {"mvm.editor"}}, wantErr: `permission "mvm.vms.delete" is declared on a method but no role contains it`},
		{name: "permission of an unknown app", declared: append(append([]string{}, declared...), "pcvm.vms.get"), wantErr: `permission "pcvm.vms.get" belongs to app "pcvm" which is not declared in apps`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := declared
			if tt.declared != nil {
				d = tt.declared
			}
			_, err := newCatalog(tt.override).expand(d)
			require.ErrorContains(t, err, tt.wantErr)
		})
	}

	t.Run("no apps", func(t *testing.T) {
		_, err := (&catalog{}).expand(declared)
		require.ErrorContains(t, err, "does not declare any app")
	})
}

func Test_loadCatalog(t *testing.T) {
	_, catalogFile := setup(t, nil, testCatalog)
	c, err := loadCatalog(catalogFile)
	require.NoError(t, err)
	require.Equal(t, map[string]string{"fco": "fco", "mvm": "mvm"}, c.Apps)
	require.Equal(t, []string{"mvm.viewer"}, c.Roles["mvm.editor"])

	_, catalogFile = setup(t, nil, "apps: {fco: fco}\nroles: {}\nunknown: true\n")
	_, err = loadCatalog(catalogFile)
	require.Error(t, err, "unknown keys are rejected")

	_, err = loadCatalog(filepath.Join(t.TempDir(), "missing.yaml"))
	require.Error(t, err)
}

func Test_servicePermissions(t *testing.T) {
	tests := []struct {
		name    string
		rpcs    []string
		wantErr string
	}{
		{
			name: "valid",
			rpcs: []string{
				rpcGet,
				rpc("List", "VMServiceListRequest", `option (fits.api.v1.permission) = "mvm.vms.list"; option (fits.api.v1.visible_from_below) = true; option (fits.api.v1.auditing) = AUDITING_EXCLUDED;`),
				rpc("Create", "VMServiceCreateRequest", `option (fits.api.v1.permission) = "mvm.vms.create";`),
				rpc("Delete", "VMServiceDeleteRequest", `option (fits.api.v1.permission) = "mvm.vms.delete";`),
			},
		},
		{
			name: "public and self methods need no permission",
			rpcs: []string{
				rpcGet,
				rpc("List", "VMServiceEmptyRequest", `option (fits.api.v1.visibility) = VISIBILITY_PUBLIC;`),
				rpc("Create", "VMServiceEmptyRequest", `option (fits.api.v1.visibility) = VISIBILITY_SELF;`),
			},
		},
		{
			name: "scope override of a wrapping request",
			rpcs: []string{
				rpcGet,
				rpc("ValidateCreate", "VMServiceValidateCreateRequest", `option (fits.api.v1.permission) = "mvm.vms.create"; option (fits.api.v1.scope) = SCOPE_PROJECT;`),
			},
		},
		{
			name: "scope override wins over the derived scope",
			rpcs: []string{
				rpcGet,
				rpc("Delete", "VMServiceDeleteRequest", `option (fits.api.v1.permission) = "mvm.vms.delete"; option (fits.api.v1.scope) = SCOPE_PROJECT;`),
			},
		},
		{
			name: "no permission",
			rpcs: []string{rpcGet, rpc("List", "VMServiceListRequest", `option (fits.api.v1.auditing) = AUDITING_EXCLUDED;`)},
			// a method without any option is checked too
			wantErr: "method /fits.api.mvm.v1.VMService/List: method is neither public nor self and has no permission",
		},
		{
			name:    "no options at all",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceListRequest", ``)},
			wantErr: "method /fits.api.mvm.v1.VMService/List: method is neither public nor self and has no permission",
		},
		{
			name:    "public with a permission",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceListRequest", `option (fits.api.v1.visibility) = VISIBILITY_PUBLIC; option (fits.api.v1.permission) = "mvm.vms.list";`)},
			wantErr: "public and self methods must not have a permission",
		},
		{
			name:    "self with visible from below",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceListRequest", `option (fits.api.v1.visibility) = VISIBILITY_SELF; option (fits.api.v1.visible_from_below) = true;`)},
			wantErr: "must not have scope, visible_from_below or deferred_check",
		},
		{
			name:    "app of another package",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceListRequest", `option (fits.api.v1.permission) = "fco.vms.list";`)},
			wantErr: `permission "fco.vms.list" belongs to app "fco" but package fits.api.mvm.v1 only allows [mvm]`,
		},
		{
			name:    "app which is a prefix of the package app",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceListRequest", `option (fits.api.v1.permission) = "mvmc.vms.list";`)},
			wantErr: `permission "mvmc.vms.list" belongs to app "mvmc" but package fits.api.mvm.v1 only allows [mvm]`,
		},
		{
			name:    "malformed permission",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceListRequest", `option (fits.api.v1.permission) = "mvm.vms";`)},
			wantErr: `permission "mvm.vms" must have the form <app>.<resource>.<verb>`,
		},
		{
			name:    "permission with a glob",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceListRequest", `option (fits.api.v1.permission) = "mvm.*.list";`)},
			wantErr: `permission "mvm.*.list" must have the form`,
		},
		{
			name:    "visible from below on a write method",
			rpcs:    []string{rpcGet, rpc("Create", "VMServiceCreateRequest", `option (fits.api.v1.permission) = "mvm.vms.create"; option (fits.api.v1.visible_from_below) = true;`)},
			wantErr: `visible_from_below is only allowed on read methods (verb get or list), permission is "mvm.vms.create"`,
		},
		{
			name:    "no derivable scope",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceEmptyRequest", `option (fits.api.v1.permission) = "mvm.vms.list";`)},
			wantErr: "no scope can be derived",
		},
		{
			name:    "ambiguous scope",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceBothRequest", `option (fits.api.v1.permission) = "mvm.vms.list";`)},
			wantErr: "uuid and an id field",
		},
		{
			name:    "wrapping request needs a scope",
			rpcs:    []string{rpcGet, rpc("ValidateCreate", "VMServiceValidateCreateRequest", `option (fits.api.v1.permission) = "mvm.vms.create";`)},
			wantErr: "no scope can be derived",
		},
		{
			name:    "scope override without the fields",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceEmptyRequest", `option (fits.api.v1.permission) = "mvm.vms.list"; option (fits.api.v1.scope) = SCOPE_PROJECT;`)},
			wantErr: "project scoped request has no project_uuid field",
		},
		{
			name:    "scope override tenant without the field",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceListRequest", `option (fits.api.v1.permission) = "mvm.vms.list"; option (fits.api.v1.scope) = SCOPE_TENANT;`)},
			wantErr: "tenant scoped request has no tenant field",
		},
		{
			name:    "resource scope without a project",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceTenantRequest", `option (fits.api.v1.permission) = "mvm.vms.list"; option (fits.api.v1.scope) = SCOPE_RESOURCE;`)},
			wantErr: "resource scoped request has no uuid or id and project_uuid field",
		},
		{
			name:    "resource scope for the core app",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceGetRequest", `option (fits.api.v1.permission) = "mvm.vms.list"; option (fits.api.v1.scope) = SCOPE_NAMESPACE;`)},
			wantErr: "namespace scope is only allowed for tcnf permissions",
		},
		{
			name:    "deferred check on a project method",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceListRequest", `option (fits.api.v1.permission) = "mvm.vms.list"; option (fits.api.v1.deferred_check) = true;`)},
			wantErr: "deferred_check is only allowed for resource and namespace scoped methods",
		},
		{
			name:    "unknown option",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceListRequest", `option (fits.api.v1.chargeable) = true;`)},
			wantErr: "unknown method option detected:fits.api.v1.chargeable",
		},
		{
			name:    "unknown scope value",
			rpcs:    []string{rpcGet, rpc("List", "VMServiceListRequest", `option (fits.api.v1.permission) = "mvm.vms.list"; option (fits.api.v1.scope) = SCOPE_GALAXY;`)},
			wantErr: "unknown scope value detected:SCOPE_GALAXY",
		},
		{
			name: "all errors are reported",
			rpcs: []string{
				rpcGet,
				rpc("List", "VMServiceEmptyRequest", `option (fits.api.v1.permission) = "mvm.vms.list";`),
				rpc("Create", "VMServiceEmptyRequest", `option (fits.api.v1.permission) = "mvm.vms.create";`),
			},
			wantErr: "VMService/Create: no scope can be derived",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := generateRpcs(t, tt.rpcs...)
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func Test_servicePermissions_unusedPermission(t *testing.T) {
	const catalogWithoutAll = `
apps: {mvm: mvm}
roles:
  mvm.viewer: [mvm.*.get]
  mvm.editor: [mvm.viewer]
  mvm.admin: [mvm.editor]
`
	protoRoot, catalogFile := setup(t, map[string]string{"vm.proto": strings.Replace(testProto, "%s",
		rpcGet+"\n"+rpc("List", "VMServiceListRequest", `option (fits.api.v1.permission) = "mvm.vms.watch";`), 1)}, catalogWithoutAll)

	_, err := servicePermissions(protoRoot, catalogFile)
	require.ErrorContains(t, err, `permission "mvm.vms.watch" is declared on a method but no role contains it`)
}

func Test_servicePermissions_tables(t *testing.T) {
	protoRoot, catalogFile := setup(t, map[string]string{"vm.proto": strings.Replace(testProto, "%s", strings.Join([]string{
		rpcGet,
		rpc("List", "VMServiceListRequest", `option (fits.api.v1.permission) = "mvm.vms.list"; option (fits.api.v1.visible_from_below) = true; option (fits.api.v1.role_context) = ROLE_CONTEXT_ON_BEHALF; option (fits.api.v1.auditing) = AUDITING_EXCLUDED;`),
		rpc("ValidateCreate", "VMServiceValidateCreateRequest", `option (fits.api.v1.permission) = "mvm.vms.create"; option (fits.api.v1.scope) = SCOPE_PROJECT;`),
		rpc("Delete", "VMServiceDeleteRequest", `option (fits.api.v1.permission) = "mvm.vms.delete"; option (fits.api.v1.deferred_check) = true;`),
		rpc("Self", "VMServiceEmptyRequest", `option (fits.api.v1.visibility) = VISIBILITY_SELF;`),
	}, "\n"), 1)}, testCatalog)

	sp, err := servicePermissions(protoRoot, catalogFile)
	require.NoError(t, err)

	const svc = "/fits.api.mvm.v1.VMService/"
	require.Equal(t, "mvm.vms.get", sp.Permission[svc+"Get"])
	require.Equal(t, v1.Scope_SCOPE_RESOURCE, sp.Scope[svc+"Get"])
	require.Equal(t, v1.Scope_SCOPE_PROJECT, sp.Scope[svc+"List"])
	require.True(t, sp.VisibleFromBelow[svc+"List"])
	require.False(t, sp.VisibleFromBelow[svc+"Get"])
	require.Equal(t, v1.RoleContext_ROLE_CONTEXT_ON_BEHALF, sp.RoleContext[svc+"List"])
	require.NotContains(t, sp.RoleContext, svc+"Get")
	require.Equal(t, v1.Scope_SCOPE_PROJECT, sp.Scope[svc+"ValidateCreate"])
	require.True(t, sp.DeferredCheck[svc+"Delete"])
	require.True(t, sp.Visibility.Self[svc+"Self"])
	require.NotContains(t, sp.Permission, svc+"Self")
	require.NotContains(t, sp.Scope, svc+"Self")
	require.False(t, sp.Auditable[svc+"List"])
	require.False(t, sp.Auditable[svc+"Get"])
	require.True(t, sp.Auditable[svc+"Delete"], "auditing is the default")
	require.Equal(t, []string{"mvm.vms.create", "mvm.vms.delete", "mvm.vms.get", "mvm.vms.list"}, sp.Permissions)
	require.Equal(t, []string{"fits.api.mvm.v1.VMService"}, sp.Services)
	require.Contains(t, sp.Visibility.Public, serverReflectionInfo)
}

func Test_checkApp(t *testing.T) {
	require.NoError(t, checkApp("fits.api.v1", "ProjectService", "fco.projects.get"))
	require.NoError(t, checkApp("fits.api.v1", "ProviderTenantConfigService", "tcnf.configs.get"))
	require.NoError(t, checkApp("fits.api.pcvm.v1", "PublicCloudVMService", "pcvm.vms.get"))
	require.NoError(t, checkApp("fits.api.mvmc.v1", "MVMCService", "mvmc.hosts.get"))

	require.ErrorContains(t, checkApp("fits.api.v1", "ProjectService", "tcnf.configs.get"), "only allowed in ProviderTenantConfigService")
	require.ErrorContains(t, checkApp("fits.api.v1", "ProviderTenantConfigService", "fco.projects.get"), `must belong to app "tcnf"`)
	require.ErrorContains(t, checkApp("fits.api.v1", "ProjectService", "mvm.vms.get"), "only allows [fco tcnf]")
	require.ErrorContains(t, checkApp("fits.api.pcvm.v1", "PublicCloudVMService", "mvm.vms.get"), "only allows [pcvm]")
	require.ErrorContains(t, checkApp("fits.api.foo.v1", "FooService", "foo.bars.get"), "package fits.api.foo.v1 has no app")
}

// Test_servicePermissions_realProtos runs the generator on the real protos and the real catalog.
func Test_servicePermissions_realProtos(t *testing.T) {
	sp, err := servicePermissions("../proto", "../roles.yaml")
	require.NoError(t, err)

	// every method which is neither public nor self has a permission and a scope
	for method := range sp.Methods {
		if sp.Visibility.Public[method] || sp.Visibility.Self[method] {
			require.NotContains(t, sp.Permission, method)
			continue
		}
		require.NotEmpty(t, sp.Permission[method], method)
		require.NotEqual(t, v1.Scope_SCOPE_UNSPECIFIED, sp.Scope[method], method)
	}

	require.Equal(t, "mvm.vms.delete", sp.Permission["/fits.api.mvm.v1.MVMService/Delete"])
	require.Equal(t, "mvm.vms.delete", sp.Permission["/fits.api.mvm.v1.OnBehalfMVMService/Delete"], "on-behalf methods share the permission of the customer surface")
	require.Equal(t, v1.Scope_SCOPE_PROJECT, sp.Scope["/fits.api.mvm.v1.MVMService/ValidateCreate"])
	require.Equal(t, v1.Scope_SCOPE_RESOURCE, sp.Scope["/fits.api.mvm.v1.OnBehalfMVMService/Get"])
	require.Equal(t, v1.Scope_SCOPE_RESOURCE, sp.Scope["/fits.api.mvmc.v1.MVMCService/Get"], "mvmc methods with a uuid are resource scoped")
	require.Equal(t, v1.Scope_SCOPE_RESOURCE, sp.Scope["/fits.api.mvmc.v1.MVMCService/ValidateDelete"], "a wrapping request has the scope of the wrapped request")
	require.Equal(t, v1.Scope_SCOPE_NAMESPACE, sp.Scope["/fits.api.v1.ProviderTenantConfigService/Update"])
	require.True(t, sp.DeferredCheck["/fits.api.v1.ProviderTenantConfigService/Update"])

	// the globs of the product roles stay in their app
	for _, permission := range sp.Roles["mvm.viewer"] {
		if permission != "fco.tenants.get" {
			require.True(t, strings.HasPrefix(permission, "mvm."), permission)
		}
	}
	require.Equal(t, sp.Permissions, sp.Roles["fco.admin"])
}

// Test_permissionMatrix checks the generated permission matrix on the real protos.
func Test_permissionMatrix(t *testing.T) {
	sp, err := servicePermissions("../proto", "../roles.yaml")
	require.NoError(t, err)

	matrix := permissionMatrix(sp)

	var names []string
	methods := 0
	for _, app := range matrix.Apps {
		names = append(names, app.Name)
		methods += len(app.Methods)

		require.Len(t, app.Permissions, len(permissionsOfApp(sp.Permissions, app.Name)))
		for _, p := range app.Permissions {
			require.Len(t, p.Roles, len(app.Roles))
		}
	}
	require.Equal(t, []string{"fco", "mvm", "mvmc", "pcvm", "tcnf"}, names, "core first, then the apps sorted")
	require.Equal(t, len(sp.Permission), methods, "every method with a permission is listed exactly once")
	require.Equal(t, len(sp.Methods)-len(sp.Permission), len(matrix.Scopeless))

	for _, app := range matrix.Apps {
		if app.Name != "mvm" {
			continue
		}
		require.Equal(t, []string{"mvm"}, app.Groups)
		require.Equal(t, []string{"mvm.viewer", "mvm.editor", "mvm.admin", "fco.viewer", "fco.editor", "fco.admin"}, app.Roles)
		for _, p := range app.Permissions {
			if p.Permission == "mvm.vms.delete" {
				require.Equal(t, []bool{false, false, true, false, false, true}, p.Roles)
			}
		}
		for _, m := range app.Methods {
			if m.Service == "fits.api.mvm.v1.OnBehalfMVMService" {
				require.Equal(t, "ON_BEHALF", m.Context)
			}
			if m.Service == "fits.api.mvm.v1.ContactService" && m.Method == "List" {
				require.True(t, m.VisibleFromBelow)
				require.Equal(t, "tenant", m.Scope)
			}
		}
	}
}

func permissionsOfApp(permissions []string, app string) []string {
	var result []string
	for _, permission := range permissions {
		if strings.HasPrefix(permission, app+".") {
			result = append(result, permission)
		}
	}
	return result
}

func Test_tsPermissions(t *testing.T) {
	sp, err := servicePermissions("../proto", "../roles.yaml")
	require.NoError(t, err)

	data := tsPermissions(sp)
	require.Len(t, data.Methods, len(sp.Methods))

	byName := map[string]tsMethod{}
	for _, m := range data.Methods {
		byName[m.Name] = m
	}
	require.Equal(t, tsMethod{Name: "/fits.api.mvm.v1.OnBehalfMVMService/Create", Permission: "mvm.vms.create", Scope: "PROJECT", RoleContext: "ON_BEHALF", Auditable: true}, byName["/fits.api.mvm.v1.OnBehalfMVMService/Create"])
	require.Equal(t, "self", byName["/fits.api.v1.TokenService/Get"].Visibility)
	require.Empty(t, byName["/fits.api.v1.TokenService/Get"].Scope)
	require.True(t, byName["/fits.api.v1.TenantService/Get"].VisibleFromBelow)
}
