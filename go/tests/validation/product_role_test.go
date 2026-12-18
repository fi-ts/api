package validation

import (
	"testing"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
)

func TestValidateProductRoleAssignment(t *testing.T) {
	tenantScoped := func(mod func(a *v1.ProductRoleAssignment)) *v1.ProductRoleAssignment {
		a := &v1.ProductRoleAssignment{
			Product: v1.Product_PRODUCT_MVM,
			Role:    v1.ProductRole_PRODUCT_ROLE_VIEWER,
			Scope:   &v1.ProductRoleAssignment_Tenant{Tenant: "abc"},
		}
		if mod != nil {
			mod(a)
		}
		return a
	}

	tests := prototests{
		{name: "tenant scoped", msg: tenantScoped(nil), wantErr: false},
		{
			name: "project scoped",
			msg: tenantScoped(func(a *v1.ProductRoleAssignment) {
				a.Role = v1.ProductRole_PRODUCT_ROLE_ADMIN
				a.Scope = &v1.ProductRoleAssignment_ProjectUuid{ProjectUuid: testUUID}
			}),
			wantErr: false,
		},
		{
			name:    "any tenant",
			msg:     tenantScoped(func(a *v1.ProductRoleAssignment) { a.Scope = &v1.ProductRoleAssignment_Tenant{Tenant: "*"} }),
			wantErr: false,
		},
		{
			name: "on behalf context",
			msg: tenantScoped(func(a *v1.ProductRoleAssignment) {
				a.Context = v1.RoleContext_ROLE_CONTEXT_ON_BEHALF
			}),
			wantErr: false,
		},
		{
			name:             "missing scope",
			msg:              tenantScoped(func(a *v1.ProductRoleAssignment) { a.Scope = nil }),
			wantErr:          true,
			wantErrorMessage: `validation error: scope: exactly one field is required in oneof`,
		},
		{
			name:             "core product",
			msg:              tenantScoped(func(a *v1.ProductRoleAssignment) { a.Product = v1.Product_PRODUCT_UNSPECIFIED }),
			wantErr:          true,
			wantErrorMessage: `validation error: product: must not be in list [0]`,
		},
		{
			name:             "undefined product",
			msg:              tenantScoped(func(a *v1.ProductRoleAssignment) { a.Product = v1.Product(99) }),
			wantErr:          true,
			wantErrorMessage: `validation error: product: value must be one of the defined enum values`,
		},
		{
			name:             "missing role",
			msg:              tenantScoped(func(a *v1.ProductRoleAssignment) { a.Role = v1.ProductRole_PRODUCT_ROLE_UNSPECIFIED }),
			wantErr:          true,
			wantErrorMessage: `validation error: role: must not be in list [0]`,
		},
		{
			name:             "undefined context",
			msg:              tenantScoped(func(a *v1.ProductRoleAssignment) { a.Context = v1.RoleContext(99) }),
			wantErr:          true,
			wantErrorMessage: `validation error: context: value must be one of the defined enum values`,
		},
		{
			name:             "invalid tenant",
			msg:              tenantScoped(func(a *v1.ProductRoleAssignment) { a.Scope = &v1.ProductRoleAssignment_Tenant{Tenant: "a"} }),
			wantErr:          true,
			wantErrorMessage: `validation error: tenant: must be '*' or within 2 and 128 characters`,
		},
		{
			name:             "empty tenant",
			msg:              tenantScoped(func(a *v1.ProductRoleAssignment) { a.Scope = &v1.ProductRoleAssignment_Tenant{Tenant: ""} }),
			wantErr:          true,
			wantErrorMessage: `validation error: tenant: must be '*' or within 2 and 128 characters`,
		},
		{
			name: "invalid project",
			msg: tenantScoped(func(a *v1.ProductRoleAssignment) {
				a.Scope = &v1.ProductRoleAssignment_ProjectUuid{ProjectUuid: "not-uuid"}
			}),
			wantErr:          true,
			wantErrorMessage: `validation error: project_uuid: must be a valid UUID`,
		},
		{
			name: "any project",
			msg: tenantScoped(func(a *v1.ProductRoleAssignment) {
				a.Scope = &v1.ProductRoleAssignment_ProjectUuid{ProjectUuid: "*"}
			}),
			wantErr:          true,
			wantErrorMessage: `validation error: project_uuid: must be a valid UUID`,
		},
	}

	validateProtos(t, tests)
}

func TestValidateTokenWithProductRoles(t *testing.T) {
	token := func(roles ...*v1.ProductRoleAssignment) *v1.Token {
		return &v1.Token{
			Uuid:         testUUID,
			User:         "mixed@abc",
			TokenType:    v1.TokenType_TOKEN_TYPE_USER,
			ProductRoles: roles,
		}
	}

	tests := prototests{
		{
			name: "mixed tenant and project scoped product roles",
			msg: token(
				&v1.ProductRoleAssignment{Product: v1.Product_PRODUCT_MVM, Role: v1.ProductRole_PRODUCT_ROLE_VIEWER, Scope: &v1.ProductRoleAssignment_Tenant{Tenant: "abc"}},
				&v1.ProductRoleAssignment{Product: v1.Product_PRODUCT_MVM, Role: v1.ProductRole_PRODUCT_ROLE_ADMIN, Scope: &v1.ProductRoleAssignment_ProjectUuid{ProjectUuid: testUUID}},
			),
			wantErr: false,
		},
		{
			name:             "invalid product role",
			msg:              token(&v1.ProductRoleAssignment{Product: v1.Product_PRODUCT_MVM, Role: v1.ProductRole_PRODUCT_ROLE_VIEWER}),
			wantErr:          true,
			wantErrorMessage: `validation error: product_roles[0].scope: exactly one field is required in oneof`,
		},
	}

	validateProtos(t, tests)
}
