package validation

import (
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
	binding := &v1.RoleBinding{Role: "mvm.admin", Scope: "tenants/abc", GrantedBy: "abc"}
	restriction := &v1.Grant{Scope: "tenants/abc/projects/" + testUUID, Permissions: []string{"mvm.vms.get"}}

	tests := prototests{
		{
			name: "user token with restrictions",
			msg: &v1.Token{
				TokenType:    v1.TokenType_TOKEN_TYPE_USER,
				Restrictions: []*v1.Grant{restriction},
			},
			wantErr: true,
			wantErrorMessage: `validation errors:
 - token type user must not have restrictions
 - uuid: value is empty, which is not a valid UUID
 - user: must be at least 2 characters`,
		},
		{
			name: "valid user token with bindings",
			msg: &v1.Token{
				Uuid:      testUUID,
				User:      "user",
				TokenType: v1.TokenType_TOKEN_TYPE_USER,
				Bindings:  []*v1.RoleBinding{binding},
			},
			wantErr: false,
		},
		{
			name: "valid api token with bindings and restrictions",
			msg: &v1.Token{
				Uuid:         testUUID,
				User:         "user",
				TokenType:    v1.TokenType_TOKEN_TYPE_API,
				Bindings:     []*v1.RoleBinding{binding},
				Restrictions: []*v1.Grant{restriction},
			},
			wantErr: false,
		},
		{
			name: "invalid binding",
			msg: &v1.Token{
				Uuid:      testUUID,
				User:      "user",
				TokenType: v1.TokenType_TOKEN_TYPE_USER,
				Bindings:  []*v1.RoleBinding{{Role: "mvm.admin", Scope: "tenants/*", GrantedBy: "abc"}},
			},
			wantErr: true,
			wantErrorMessage: `validation errors:
 - bindings[0]: only on-behalf bindings may be granted on all tenants
 - bindings[0]: on-behalf bindings are granted by the provider tenant for another tenant, plain and provider bindings by the tenant of the scope`,
		},
		{
			name: "invalid restriction",
			msg: &v1.Token{
				Uuid:         testUUID,
				User:         "user",
				TokenType:    v1.TokenType_TOKEN_TYPE_API,
				Restrictions: []*v1.Grant{{Scope: "tenants/abc", Permissions: []string{"mvm.*.get"}}},
			},
			wantErr:          true,
			wantErrorMessage: `validation error: restrictions[0].permissions[0]: does not match regex pattern ` + "`^[a-z]+([.][a-z]+){2}$`",
		},
	}

	validateProtos(t, tests)
}
