package validation

import (
	"strings"
	"testing"

	"buf.build/go/protovalidate"
	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"google.golang.org/protobuf/proto"
)

const (
	testProjectScope  = "tenants/abc/projects/" + testUUID
	testResourceScope = testProjectScope + "/mvm/" + testUUID
	testConfigScope   = "tenants/abc/namespaces/fce/configs/settings"
)

type roleBindingTest struct {
	name    string
	msg     proto.Message
	wantErr string
}

// validateContains checks that the message is valid or that the validation error contains wantErr.
func validateContains(t *testing.T, tests []roleBindingTest) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := protovalidate.Validate(tt.msg)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("want valid, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("want error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("want error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func binding(role, scope string, context v1.RoleContext, grantedBy string) *v1.RoleBinding {
	return &v1.RoleBinding{Role: role, Scope: scope, Context: context, GrantedBy: grantedBy}
}

func TestValidateRoleBinding(t *testing.T) {
	const (
		plain    = v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED
		provider = v1.RoleContext_ROLE_CONTEXT_PROVIDER
		onBehalf = v1.RoleContext_ROLE_CONTEXT_ON_BEHALF
		scopeMsg = "must be a scope path"
		allMsg   = "only on-behalf bindings may be granted on all tenants"
		byMsg    = "on-behalf bindings are granted by the provider tenant for another tenant"
	)

	tests := []roleBindingTest{
		// the four forms of paths
		{name: "tenant", msg: binding("mvm.admin", "tenants/abc", plain, "abc")},
		{name: "project", msg: binding("mvm.admin", testProjectScope, plain, "abc")},
		{name: "resource", msg: binding("mvm.editor", testResourceScope, plain, "abc")},
		{name: "config", msg: binding("tcnf.editor", testConfigScope, plain, "abc")},
		{name: "tenant with dash", msg: binding("tcnf.editor", "tenants/fi-ts", plain, "fi-ts")},
		{name: "core role", msg: binding("fco.admin", "tenants/abc", plain, "abc")},

		// provider and on-behalf
		{name: "provider on its own tenant", msg: binding("tcnf.admin", "tenants/fits", provider, "fits")},
		{name: "on-behalf on another tenant", msg: binding("mvm.admin", "tenants/ftap", onBehalf, "fits")},
		{name: "on-behalf on a project of another tenant", msg: binding("mvm.admin", "tenants/ftap/projects/"+testUUID, onBehalf, "fits")},
		{name: "on-behalf on all tenants", msg: binding("mvm.admin", "tenants/*", onBehalf, "fits")},
		{name: "on-behalf on all tenants, config", msg: binding("tcnf.editor", "tenants/*/namespaces/fce/configs/settings", onBehalf, "fi-ts")},
		{name: "on-behalf on tenant abc granted by ab", msg: binding("mvm.admin", "tenants/abc", onBehalf, "ab")},

		// the asterisk
		{name: "asterisk without context", msg: binding("mvm.admin", "tenants/*", plain, "abc"), wantErr: allMsg},
		{name: "asterisk with provider context", msg: binding("mvm.admin", "tenants/*", provider, "fits"), wantErr: allMsg},
		{name: "asterisk prefix", msg: binding("mvm.admin", "tenants/*foo", onBehalf, "fits"), wantErr: scopeMsg},
		{name: "asterisk suffix", msg: binding("mvm.admin", "tenants/foo*", onBehalf, "fits"), wantErr: scopeMsg},
		{name: "asterisk project", msg: binding("mvm.admin", "tenants/abc/projects/*", plain, "abc"), wantErr: scopeMsg},
		{name: "asterisk resource", msg: binding("mvm.admin", testProjectScope+"/mvm/*", plain, "abc"), wantErr: scopeMsg},
		{name: "asterisk namespace", msg: binding("tcnf.admin", "tenants/abc/namespaces/*/configs/settings", plain, "abc"), wantErr: scopeMsg},

		// granted_by
		{name: "granted_by missing", msg: binding("mvm.admin", "tenants/abc", plain, ""), wantErr: "granted_by"},
		{name: "granted_by of another tenant on a plain binding", msg: binding("mvm.admin", "tenants/abc", plain, "xyz"), wantErr: byMsg},
		{name: "granted_by is a prefix of the tenant, plain", msg: binding("mvm.admin", "tenants/abc", plain, "ab"), wantErr: byMsg},
		{name: "tenant is a prefix of granted_by, plain", msg: binding("mvm.admin", "tenants/ab", plain, "abc"), wantErr: byMsg},
		{name: "project of a granted_by which is a prefix of the tenant", msg: binding("mvm.admin", "tenants/abc/projects/"+testUUID, plain, "ab"), wantErr: byMsg},
		{name: "on-behalf on the own tenant", msg: binding("mvm.admin", "tenants/fits", onBehalf, "fits"), wantErr: byMsg},
		{name: "on-behalf on a project of the own tenant", msg: binding("mvm.admin", "tenants/fits/projects/"+testUUID, onBehalf, "fits"), wantErr: byMsg},
		{name: "granted_by with asterisk", msg: binding("mvm.admin", "tenants/*", onBehalf, "*"), wantErr: "granted_by"},
		{name: "granted_by uppercase", msg: binding("mvm.admin", "tenants/abc", plain, "ABC"), wantErr: "granted_by"},

		// paths
		{name: "uppercase project uuid", msg: binding("mvm.admin", "tenants/abc/projects/"+strings.ToUpper(testUUID), plain, "abc"), wantErr: scopeMsg},
		{name: "uppercase resource uuid", msg: binding("mvm.admin", testProjectScope+"/mvm/"+strings.ToUpper(testUUID), plain, "abc"), wantErr: scopeMsg},
		{name: "not a uuid", msg: binding("mvm.admin", "tenants/abc/projects/staging", plain, "abc"), wantErr: scopeMsg},
		{name: "uppercase tenant", msg: binding("mvm.admin", "tenants/ABC", plain, "abc"), wantErr: scopeMsg},
		{name: "slash in the tenant", msg: binding("mvm.admin", "tenants/a/b", plain, "abc"), wantErr: scopeMsg},
		{name: "dot dot segment", msg: binding("mvm.admin", "tenants/abc/projects/../x", plain, "abc"), wantErr: scopeMsg},
		{name: "dot dot tenant", msg: binding("mvm.admin", "tenants/..", plain, "abc"), wantErr: scopeMsg},
		{name: "trailing slash", msg: binding("mvm.admin", "tenants/abc/", plain, "abc"), wantErr: scopeMsg},
		{name: "leading slash", msg: binding("mvm.admin", "/tenants/abc", plain, "abc"), wantErr: scopeMsg},
		{name: "newline", msg: binding("mvm.admin", "tenants/abc\n", plain, "abc"), wantErr: scopeMsg},
		{name: "empty scope", msg: binding("mvm.admin", "", plain, "abc"), wantErr: scopeMsg},
		{name: "project without tenant", msg: binding("mvm.admin", "projects/"+testUUID, plain, "abc"), wantErr: scopeMsg},
		{name: "extra segment", msg: binding("mvm.admin", testResourceScope+"/x", plain, "abc"), wantErr: scopeMsg},
		{name: "uppercase app", msg: binding("mvm.admin", testProjectScope+"/MVM/"+testUUID, plain, "abc"), wantErr: scopeMsg},
		{name: "namespace without key", msg: binding("tcnf.admin", "tenants/abc/namespaces/fce", plain, "abc"), wantErr: scopeMsg},
		{name: "namespace too long", msg: binding("tcnf.admin", "tenants/abc/namespaces/toolongname/configs/settings", plain, "abc"), wantErr: scopeMsg},
		{name: "key with slash", msg: binding("tcnf.admin", "tenants/abc/namespaces/fce/configs/a/b", plain, "abc"), wantErr: scopeMsg},
		{name: "tenant too short", msg: binding("mvm.admin", "tenants/a", plain, "abc"), wantErr: scopeMsg},

		// roles
		{name: "role without app", msg: binding("admin", "tenants/abc", plain, "abc"), wantErr: "role"},
		{name: "unknown level", msg: binding("mvm.owner", "tenants/abc", plain, "abc"), wantErr: "role"},
		{name: "uppercase role", msg: binding("MVM.admin", "tenants/abc", plain, "abc"), wantErr: "role"},
		{name: "permission as role", msg: binding("mvm.vms.admin", "tenants/abc", plain, "abc"), wantErr: "role"},
		{name: "role with trailing newline", msg: binding("mvm.admin\n", "tenants/abc", plain, "abc"), wantErr: "role"},
		{name: "empty role", msg: binding("", "tenants/abc", plain, "abc"), wantErr: "role"},
		{name: "undefined context", msg: binding("mvm.admin", "tenants/abc", v1.RoleContext(7), "abc"), wantErr: "context"},
	}

	validateContains(t, tests)
}

func TestValidateGrant(t *testing.T) {
	const (
		scopeMsg = "must be a scope path"
		permMsg  = "does not match regex pattern"
	)

	tests := []roleBindingTest{
		{name: "valid", msg: &v1.Grant{Scope: testProjectScope, Permissions: []string{"mvm.vms.get", "mvm.vms.list"}}},
		{name: "valid on-behalf on all tenants", msg: &v1.Grant{Scope: "tenants/*", Permissions: []string{"mvm.vms.get"}, Context: v1.RoleContext_ROLE_CONTEXT_ON_BEHALF}},
		{name: "valid without permissions", msg: &v1.Grant{Scope: "tenants/abc"}},
		{name: "asterisk without on-behalf", msg: &v1.Grant{Scope: "tenants/*", Permissions: []string{"mvm.vms.get"}}, wantErr: "only on-behalf grants may be granted on all tenants"},
		{name: "asterisk tenant prefix", msg: &v1.Grant{Scope: "tenants/*foo", Permissions: []string{"mvm.vms.get"}, Context: v1.RoleContext_ROLE_CONTEXT_ON_BEHALF}, wantErr: scopeMsg},
		{name: "invalid scope", msg: &v1.Grant{Scope: "abc", Permissions: []string{"mvm.vms.get"}}, wantErr: scopeMsg},
		{name: "uppercase uuid", msg: &v1.Grant{Scope: "tenants/abc/projects/" + strings.ToUpper(testUUID), Permissions: []string{"mvm.vms.get"}}, wantErr: scopeMsg},
		{name: "glob permission", msg: &v1.Grant{Scope: "tenants/abc", Permissions: []string{"mvm.*.get"}}, wantErr: permMsg},
		{name: "everything", msg: &v1.Grant{Scope: "tenants/abc", Permissions: []string{"*"}}, wantErr: permMsg},
		{name: "two segments", msg: &v1.Grant{Scope: "tenants/abc", Permissions: []string{"mvm.vms"}}, wantErr: permMsg},
		{name: "four segments", msg: &v1.Grant{Scope: "tenants/abc", Permissions: []string{"mvm.vms.get.more"}}, wantErr: permMsg},
		{name: "uppercase permission", msg: &v1.Grant{Scope: "tenants/abc", Permissions: []string{"mvm.VMS.get"}}, wantErr: permMsg},
		{name: "underscore", msg: &v1.Grant{Scope: "tenants/abc", Permissions: []string{"mvm.vms.get_all"}}, wantErr: permMsg},
		{name: "trailing newline", msg: &v1.Grant{Scope: "tenants/abc", Permissions: []string{"mvm.vms.get\n"}}, wantErr: permMsg},
		{name: "duplicate permission", msg: &v1.Grant{Scope: "tenants/abc", Permissions: []string{"mvm.vms.get", "mvm.vms.get"}}, wantErr: "unique"},
		{name: "too many permissions", msg: &v1.Grant{Scope: "tenants/abc", Permissions: manyPermissions(501)}, wantErr: "no more than 500"},
		{name: "500 permissions", msg: &v1.Grant{Scope: "tenants/abc", Permissions: manyPermissions(500)}},
		{name: "undefined context", msg: &v1.Grant{Scope: "tenants/abc", Context: v1.RoleContext(7)}, wantErr: "context"},
	}

	validateContains(t, tests)
}

// manyPermissions returns n distinct valid permissions.
func manyPermissions(n int) []string {
	const letters = "abcdefghijklmnopqrstuvwxyz"
	permissions := make([]string, 0, n)
	for i := range n {
		permissions = append(permissions, "mvm."+string(letters[i/26%26])+string(letters[i%26])+"."+string(letters[i/676%26])+"x")
	}
	return permissions
}

func TestValidateApiKeyRestrictions(t *testing.T) {
	valid := &v1.Grant{Scope: testProjectScope, Permissions: []string{"mvm.vms.get"}}
	globbed := &v1.Grant{Scope: testProjectScope, Permissions: []string{"mvm.*.get"}}
	wildcard := &v1.Grant{Scope: "tenants/*", Permissions: []string{"mvm.vms.get"}}

	tests := []roleBindingTest{
		{name: "create request without restrictions", msg: &v1.ApiKeyServiceCreateRequest{Name: "my key"}},
		{name: "create request with restrictions", msg: &v1.ApiKeyServiceCreateRequest{Name: "my key", Restrictions: []*v1.Grant{valid}}},
		{name: "create request with a glob", msg: &v1.ApiKeyServiceCreateRequest{Name: "my key", Restrictions: []*v1.Grant{globbed}}, wantErr: "does not match regex pattern"},
		{name: "create request with all tenants", msg: &v1.ApiKeyServiceCreateRequest{Name: "my key", Restrictions: []*v1.Grant{wildcard}}, wantErr: "only on-behalf grants may be granted on all tenants"},
		{name: "create request with too many restrictions", msg: &v1.ApiKeyServiceCreateRequest{Name: "my key", Restrictions: manyGrants(501)}, wantErr: "no more than 500"},
		{name: "api key with restrictions", msg: func() proto.Message {
			k := validApiKey()
			k.Scoped = true
			k.Restrictions = []*v1.Grant{valid}
			return k
		}()},
		{name: "api key with an invalid restriction", msg: func() proto.Message { k := validApiKey(); k.Restrictions = []*v1.Grant{globbed}; return k }(), wantErr: "does not match regex pattern"},
	}

	validateContains(t, tests)
}

func manyGrants(n int) []*v1.Grant {
	grants := make([]*v1.Grant, 0, n)
	for range n {
		grants = append(grants, &v1.Grant{Scope: "tenants/abc", Permissions: []string{"mvm.vms.get"}})
	}
	return grants
}
