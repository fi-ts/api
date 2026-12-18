package permissions

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/stretchr/testify/require"
)

// The test vectors are shared with js/permissions-check-test.ts, both implementations must pass the same ones.
const vectorsFile = "../../testdata/permission_check.json"

type vectorGrant struct {
	Scope       string   `json:"scope"`
	Permissions []string `json:"permissions"`
	Context     string   `json:"context"`
}

type vectorBinding struct {
	Role      string `json:"role"`
	Scope     string `json:"scope"`
	Context   string `json:"context"`
	GrantedBy string `json:"granted_by"`
}

type vector struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Want json.RawMessage

	// allowed, grants_for
	Bindings     []vectorBinding `json:"bindings"`
	Restrictions *[]vectorGrant  `json:"restrictions"`
	Method       string          `json:"method"`
	Path         string          `json:"path"`

	// path
	Builder string   `json:"builder"`
	Args    []string `json:"args"`

	// covers, covers_from_below
	BindingScope string `json:"binding_scope"`
	Context      string `json:"context"`

	// context
	BindingContext   string `json:"binding_context"`
	GrantedBy        string `json:"granted_by"`
	MethodContext    string `json:"method_context"`
	ProviderTenant   string `json:"provider_tenant"`
	VisibleFromBelow bool   `json:"visible_from_below"`

	// intersect
	Grants []vectorGrant `json:"grants"`
}

func roleContext(t *testing.T, name string) v1.RoleContext {
	t.Helper()
	value, ok := v1.RoleContext_value["ROLE_CONTEXT_"+name]
	require.True(t, ok, "unknown context %q", name)
	return v1.RoleContext(value)
}

func (g vectorGrant) proto(t *testing.T) *v1.Grant {
	return &v1.Grant{Scope: g.Scope, Permissions: g.Permissions, Context: roleContext(t, g.Context)}
}

func protoGrants(t *testing.T, grants []vectorGrant) []*v1.Grant {
	var result []*v1.Grant
	for _, g := range grants {
		result = append(result, g.proto(t))
	}
	return result
}

func protoBindings(t *testing.T, bindings []vectorBinding) []*v1.RoleBinding {
	var result []*v1.RoleBinding
	for _, b := range bindings {
		result = append(result, &v1.RoleBinding{Role: b.Role, Scope: b.Scope, Context: roleContext(t, b.Context), GrantedBy: b.GrantedBy})
	}
	return result
}

// normalized sorts the permissions of grants, so the order of the implementations does not matter.
func normalized(grants []*v1.Grant) []*v1.Grant {
	result := []*v1.Grant{}
	for _, g := range grants {
		permissions := slices.Clone(g.GetPermissions())
		slices.Sort(permissions)
		result = append(result, &v1.Grant{Scope: g.GetScope(), Permissions: permissions, Context: g.GetContext()})
	}
	return result
}

func TestPermissionCheckVectors(t *testing.T) {
	content, err := os.ReadFile(vectorsFile)
	require.NoError(t, err)

	var file struct {
		Cases []vector `json:"cases"`
	}
	require.NoError(t, json.Unmarshal(content, &file))
	require.NotEmpty(t, file.Cases)

	perms := GetServicePermissions()

	for _, tt := range file.Cases {
		t.Run(tt.Type+"/"+tt.Name, func(t *testing.T) {
			var wantBool bool
			if tt.Type != "path" && tt.Type != "intersect" && tt.Type != "grants_for" {
				require.NoError(t, json.Unmarshal(tt.Want, &wantBool))
			}

			switch tt.Type {
			case "allowed":
				grants := perms.GrantsFor(protoBindings(t, tt.Bindings))
				if tt.Restrictions != nil {
					grants = Intersect(grants, protoGrants(t, *tt.Restrictions))
				}
				require.Equal(t, wantBool, perms.Allowed(grants, tt.Method, tt.Path))

			case "path":
				var (
					got string
					err error
				)
				switch tt.Builder {
				case "tenant":
					got, err = TenantPath(tt.Args[0])
				case "project":
					got, err = ProjectPath(tt.Args[0], tt.Args[1])
				case "resource":
					got, err = ResourcePath(tt.Args[0], tt.Args[1], tt.Args[2], tt.Args[3])
				case "config":
					got, err = ConfigPath(tt.Args[0], tt.Args[1], tt.Args[2])
				default:
					t.Fatalf("unknown builder %q", tt.Builder)
				}
				var want *string
				require.NoError(t, json.Unmarshal(tt.Want, &want))
				if want == nil {
					require.Error(t, err)
					require.Empty(t, got, "an error must not return a path")
					return
				}
				require.NoError(t, err)
				require.Equal(t, *want, got)

			case "parse":
				p, err := ParseScope(tt.Path)
				require.Equal(t, wantBool, err == nil, "%v", err)
				if err == nil {
					require.Equal(t, tt.Path, p.String(), "the canonical form of a valid path is the path")
				}

			case "covers":
				require.Equal(t, wantBool, Covers(tt.BindingScope, roleContext(t, tt.Context), tt.Path))

			case "covers_from_below":
				require.Equal(t, wantBool, CoversFromBelow(tt.BindingScope, roleContext(t, tt.Context), tt.Path))

			case "context":
				got := ContextMatches(roleContext(t, tt.BindingContext), tt.GrantedBy, roleContext(t, tt.MethodContext), tt.ProviderTenant, tt.VisibleFromBelow)
				require.Equal(t, wantBool, got)

			case "intersect":
				var want []vectorGrant
				require.NoError(t, json.Unmarshal(tt.Want, &want))
				got := Intersect(protoGrants(t, tt.Grants), protoGrants(t, *tt.Restrictions))
				require.Equal(t, len(want), len(got))
				for i := range want {
					require.Equal(t, normalized(protoGrants(t, want))[i].GetScope(), normalized(got)[i].GetScope())
					require.Equal(t, normalized(protoGrants(t, want))[i].GetPermissions(), normalized(got)[i].GetPermissions())
					require.Equal(t, normalized(protoGrants(t, want))[i].GetContext(), normalized(got)[i].GetContext())
				}

			case "grants_for":
				var want []vectorGrant
				require.NoError(t, json.Unmarshal(tt.Want, &want))
				got := normalized(perms.GrantsFor(protoBindings(t, tt.Bindings)))
				expected := normalized(protoGrants(t, want))
				require.Len(t, got, len(expected))
				for i := range expected {
					require.Equal(t, expected[i].GetScope(), got[i].GetScope())
					require.Equal(t, expected[i].GetPermissions(), got[i].GetPermissions())
					require.Equal(t, expected[i].GetContext(), got[i].GetContext())
				}

			default:
				t.Fatalf("unknown vector type %q", tt.Type)
			}
		})
	}
}

// TestAllowedIsFailClosed checks inputs the vectors do not express.
func TestAllowedIsFailClosed(t *testing.T) {
	perms := GetServicePermissions()
	grant := &v1.Grant{Scope: "tenants/abc", Permissions: perms.Permissions}

	require.False(t, perms.Allowed(nil, "/fits.api.v1.ProjectService/Get", "tenants/abc/projects/11111111-1111-4111-8111-111111111111"))
	require.False(t, perms.Allowed([]*v1.Grant{grant}, "/fits.api.v1.ProjectService/Get", "tenants/abc"), "tenant path for a project method")
	require.True(t, perms.Allowed([]*v1.Grant{grant}, "/fits.api.v1.ProjectService/Get", "tenants/abc/projects/11111111-1111-4111-8111-111111111111"))

	var empty ServicePermissions
	require.False(t, empty.Allowed([]*v1.Grant{grant}, "/fits.api.v1.ProjectService/Get", "tenants/abc/projects/11111111-1111-4111-8111-111111111111"))
}
