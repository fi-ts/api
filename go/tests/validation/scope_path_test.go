package validation

import (
	"testing"

	"buf.build/go/protovalidate"
	"github.com/stretchr/testify/require"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/fi-ts/api/go/permissions"
)

// TestScopePathRuleMatchesParser checks that the is_scope_path rule of the protos and the parser of the permission
// check agree on what a path is.
func TestScopePathRuleMatchesParser(t *testing.T) {
	for path, valid := range map[string]bool{
		"tenants/abc":             true,
		"tenants/john.doe@github": true,
		"tenants/*":               true,
		testProjectScope:          true,
		testResourceScope:         true,
		testConfigScope:           true,

		"":                             false,
		"tenants/a":                    false,
		"tenants/ABC":                  false,
		"tenants/foo*":                 false,
		"tenants/abc/":                 false,
		"tenants/abc\n":                false,
		"tenants/abc/projects/staging": false,
		testResourceScope + "/more":    false,
		"tenants/abc/namespaces/fce":   false,
		"tenants/abc/namespaces/toolongns/configs/settings": false,
	} {
		_, parseErr := permissions.ParseScope(path)
		// the asterisk is only valid with the on-behalf context
		ruleErr := protovalidate.Validate(&v1.Grant{Scope: path, Context: v1.RoleContext_ROLE_CONTEXT_ON_BEHALF})

		require.Equal(t, valid, parseErr == nil, "parser: %q", path)
		require.Equal(t, valid, ruleErr == nil, "rule: %q", path)
	}
}
