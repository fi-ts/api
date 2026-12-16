package validation

import (
	"strings"
	"testing"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
)

func TestValidateTokenServiceGetRequest(t *testing.T) {
	tests := prototests{
		{
			name:             "empty",
			msg:              &v1.TokenServiceGetRequest{},
			wantErr:          true,
			wantErrorMessage: `validation error: uuid: value is empty, which is not a valid UUID`,
		},
		{
			name:    "valid",
			msg:     &v1.TokenServiceGetRequest{Uuid: testUUID},
			wantErr: false,
		},
	}

	validateProtos(t, tests)
}

func TestValidateTokenServiceRevokeRequest(t *testing.T) {
	tests := prototests{
		{
			name:             "empty",
			msg:              &v1.TokenServiceRevokeRequest{},
			wantErr:          true,
			wantErrorMessage: `validation error: uuid: value is empty, which is not a valid UUID`,
		},
		{
			name:    "valid",
			msg:     &v1.TokenServiceRevokeRequest{Uuid: testUUID},
			wantErr: false,
		},
	}

	validateProtos(t, tests)
}

func TestValidateToken(t *testing.T) {
	tests := prototests{
		{
			name: "user token with permissions",
			msg: &v1.Token{
				TokenType:   v1.TokenType_TOKEN_TYPE_USER,
				Permissions: []*v1.PermissionsByVisibility{{}},
			},
			wantErr: true,
			wantErrorMessage: `validation errors:
 - token type user must not have permissions
 - uuid: value is empty, which is not a valid UUID
 - user: must be at least 2 characters`,
		},
		{
			name: "valid user token",
			msg: &v1.Token{
				Uuid:      testUUID,
				User:      "user",
				TokenType: v1.TokenType_TOKEN_TYPE_USER,
			},
			wantErr: false,
		},
		{
			name: "valid api token with permissions",
			msg: &v1.Token{
				Uuid:        testUUID,
				User:        "user",
				TokenType:   v1.TokenType_TOKEN_TYPE_API,
				Permissions: []*v1.PermissionsByVisibility{{}},
			},
			wantErr: false,
		},
	}

	validateProtos(t, tests)
}

func TestValidateProjectPermissions(t *testing.T) {
	tests := prototests{
		{
			name:             "invalid project",
			msg:              &v1.ProjectPermissions{Project: "not-uuid"},
			wantErr:          true,
			wantErrorMessage: `validation error: project: must be '*' or a uuid`,
		},
		{
			name:    "wildcard",
			msg:     &v1.ProjectPermissions{Project: "*"},
			wantErr: false,
		},
		{
			name:    "uuid",
			msg:     &v1.ProjectPermissions{Project: testUUID},
			wantErr: false,
		},
	}

	validateProtos(t, tests)
}

func TestValidateResourcePermissions(t *testing.T) {
	mvm := v1.ResourceType_RESOURCE_TYPE_MANAGED_VM
	tests := prototests{
		{
			name:    "project scoped resource",
			msg:     &v1.ResourcePermissions{ResourceType: mvm, ResourceId: testUUID, Scope: &v1.ResourcePermissions_ProjectUuid{ProjectUuid: testUUID}, Tenant: "tenant"},
			wantErr: false,
		},
		{
			name:    "every resource of every project",
			msg:     &v1.ResourcePermissions{ResourceType: mvm, ResourceId: "*", Scope: &v1.ResourcePermissions_ProjectUuid{ProjectUuid: "*"}, Tenant: "*"},
			wantErr: false,
		},
		{
			name:    "namespace scoped resource",
			msg:     &v1.ResourcePermissions{ResourceType: v1.ResourceType_RESOURCE_TYPE_TENANT_CONFIG, ResourceId: "settings", Scope: &v1.ResourcePermissions_Namespace{Namespace: "fce"}, Tenant: "tenant"},
			wantErr: false,
		},
		{
			name:             "invalid project",
			msg:              &v1.ResourcePermissions{ResourceType: mvm, ResourceId: "*", Scope: &v1.ResourcePermissions_ProjectUuid{ProjectUuid: "not-uuid"}, Tenant: "*"},
			wantErr:          true,
			wantErrorMessage: `validation error: project_uuid: must be '*' or a uuid`,
		},
		{
			name:             "missing scope",
			msg:              &v1.ResourcePermissions{ResourceType: mvm, ResourceId: "*", Tenant: "*"},
			wantErr:          true,
			wantErrorMessage: `validation error: scope: exactly one field is required in oneof`,
		},
		{
			name:             "missing resource type",
			msg:              &v1.ResourcePermissions{ResourceId: "*", Scope: &v1.ResourcePermissions_Namespace{Namespace: "fce"}, Tenant: "*"},
			wantErr:          true,
			wantErrorMessage: `validation error: resource_type: must not be in list [0]`,
		},
		{
			name:             "missing tenant",
			msg:              &v1.ResourcePermissions{ResourceType: mvm, ResourceId: "*", Scope: &v1.ResourcePermissions_ProjectUuid{ProjectUuid: "*"}},
			wantErr:          true,
			wantErrorMessage: `validation error: tenant: must be '*' or within 2 and 128 characters`,
		},
		{
			name:             "missing resource id",
			msg:              &v1.ResourcePermissions{ResourceType: mvm, Scope: &v1.ResourcePermissions_Namespace{Namespace: "fce"}, Tenant: "*"},
			wantErr:          true,
			wantErrorMessage: `validation error: resource_id: must be at least 1 characters`,
		},
	}

	validateProtos(t, tests)
}

func TestValidateTenantPermissions(t *testing.T) {
	tests := prototests{
		{
			name:             "invalid login",
			msg:              &v1.TenantPermissions{Login: "a"},
			wantErr:          true,
			wantErrorMessage: `validation error: login: must be '*' or within 2 and 128 characters`,
		},
		{
			name:    "wildcard",
			msg:     &v1.TenantPermissions{Login: "*"},
			wantErr: false,
		},
		{
			name:    "login",
			msg:     &v1.TenantPermissions{Login: "tenant"},
			wantErr: false,
		},
	}

	validateProtos(t, tests)
}

func TestValidateMethodPermission(t *testing.T) {
	tests := prototests{
		{
			name:             "subject too long",
			msg:              &v1.MethodPermission{Subject: strings.Repeat("x", 257)},
			wantErr:          true,
			wantErrorMessage: `validation error: subject: must be at most 256 characters`,
		},
		{
			name:    "valid",
			msg:     &v1.MethodPermission{Subject: "project", Methods: []string{"List"}},
			wantErr: false,
		},
	}

	validateProtos(t, tests)
}

func TestValidateResourceRoleAssignment(t *testing.T) {
	assignment := func(tenant string) *v1.ResourceRoleAssignment {
		return &v1.ResourceRoleAssignment{
			ResourceType: v1.ResourceType_RESOURCE_TYPE_TENANT_CONFIG,
			ResourceId:   "settings",
			Role:         v1.ResourceRole_RESOURCE_ROLE_EDITOR,
			Scope:        &v1.ResourceRoleAssignment_Namespace{Namespace: "fce"},
			Tenant:       tenant,
		}
	}
	tests := prototests{
		{name: "tenant", msg: assignment("tenant"), wantErr: false},
		{name: "any tenant", msg: assignment("*"), wantErr: false},
		{
			name: "provider context",
			msg: func() *v1.ResourceRoleAssignment {
				a := assignment("tenant")
				a.Context = v1.RoleContext_ROLE_CONTEXT_PROVIDER
				return a
			}(),
			wantErr: false,
		},
		{
			name:             "missing tenant",
			msg:              assignment(""),
			wantErr:          true,
			wantErrorMessage: `validation error: tenant: must be '*' or within 2 and 128 characters`,
		},
		{
			name: "project scoped",
			msg: func() *v1.ResourceRoleAssignment {
				a := assignment("tenant")
				a.ResourceType = v1.ResourceType_RESOURCE_TYPE_MANAGED_VM
				a.ResourceId = testUUID
				a.Scope = &v1.ResourceRoleAssignment_ProjectUuid{ProjectUuid: testUUID}
				return a
			}(),
			wantErr: false,
		},
		{
			name: "missing resource type",
			msg: func() *v1.ResourceRoleAssignment {
				a := assignment("tenant")
				a.ResourceType = v1.ResourceType_RESOURCE_TYPE_UNSPECIFIED
				return a
			}(),
			wantErr:          true,
			wantErrorMessage: `validation error: resource_type: must not be in list [0]`,
		},
		{
			name: "missing resource id",
			msg: func() *v1.ResourceRoleAssignment {
				a := assignment("tenant")
				a.ResourceId = ""
				return a
			}(),
			wantErr:          true,
			wantErrorMessage: `validation error: resource_id: must be at least 1 characters`,
		},
		{
			name: "missing role",
			msg: func() *v1.ResourceRoleAssignment {
				a := assignment("tenant")
				a.Role = v1.ResourceRole_RESOURCE_ROLE_UNSPECIFIED
				return a
			}(),
			wantErr:          true,
			wantErrorMessage: `validation error: role: must not be in list [0]`,
		},
		{
			name: "empty namespace",
			msg: func() *v1.ResourceRoleAssignment {
				a := assignment("tenant")
				a.Scope = &v1.ResourceRoleAssignment_Namespace{Namespace: ""}
				return a
			}(),
			wantErr:          true,
			wantErrorMessage: `validation error: namespace: must be at least 1 characters`,
		},
		{
			name: "missing scope",
			msg: func() *v1.ResourceRoleAssignment {
				a := assignment("tenant")
				a.Scope = nil
				return a
			}(),
			wantErr:          true,
			wantErrorMessage: `validation error: scope: exactly one field is required in oneof`,
		},
	}

	validateProtos(t, tests)
}
