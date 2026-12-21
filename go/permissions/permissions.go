// Package permissions contains the permission tables generated from the protos and the role catalog (roles.yaml)
// and the one shared implementation of the permission check.
//
// # Model
//
// Every method which is neither public nor self visible declares exactly one permission
// ("<app>.<resource>.<verb>"). A role of the catalog is a named set of permissions. A role binding grants a role
// on a scope path and everything below it. A request is allowed if a binding on the scope path of the request
// or on one of its ancestors contains the permission of the method and the context of the binding matches
// the context of the method. See ADR-0012.
//
// The check is implemented here (Go) and in js/permissions-check.ts (TypeScript, for the console) with identical
// semantics, both are tested with the same test vectors (testdata/permission_check.json).
//
// # Contract with the api server
//
// The api only knows paths, it does not build them from a request. Building the path needs data the api does not have,
// the api server has to implement it:
//
//   - The tenant of project and resource scoped requests comes from the Tenant API (project uuid to tenant),
//     never from a field of the request the caller can choose.
//   - The project of a resource scoped request is the project the loaded resource really belongs to, not the project
//     field of the request. Otherwise a binding on one project could be used to access a resource of another one.
//   - Use the builders (TenantPath, ProjectPath, ResourcePath, ConfigPath), they validate every segment and fail
//     instead of returning a path. A request with an invalid path is denied.
//   - Methods with Scope SCOPE_NAMESPACE and DeferredCheck (tenant configs addressed by uuid) are checked in two steps:
//     before the resource is loaded with the path of the tenant (Allowed accepts bindings on or below the tenant),
//     after loading again with ConfigPath of the loaded resource.
//   - On-behalf bindings are only created at login, from groups of the provider tenant.
package permissions

import (
	"slices"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
)

type (
	// ServicePermissions are the permission tables generated from the method options of the protos and the role catalog.
	ServicePermissions struct {
		Methods    Methods    `json:"methods"`
		Visibility Visibility `json:"visibility"`
		// Permission maps a method to the permission it requires, e.g. "mvm.vms.get".
		// Public and self methods are absent.
		Permission map[string]string `json:"permission,omitempty"`
		// Scope maps a method to the kind of scope path it acts on. Public and self methods are absent.
		Scope map[string]v1.Scope `json:"scope,omitempty"`
		// VisibleFromBelow marks read methods which are also granted by a binding below the scope of the request.
		VisibleFromBelow map[string]bool `json:"visible_from_below,omitempty"`
		// DeferredCheck marks methods whose scope path is only known after the service loaded the resource.
		DeferredCheck map[string]bool `json:"deferred_check,omitempty"`
		Auditable     Auditable       `json:"auditable,omitempty"`
		// RoleContext maps a method to the role context its permission applies in.
		// Methods without an explicit role context are absent and therefore
		// resolve to v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED.
		RoleContext RoleContext `json:"role_context,omitempty"`
		// Roles is the role catalog with the includes and globs expanded: role to concrete permissions.
		Roles map[string][]string `json:"roles,omitempty"`
		// Apps maps the app of a group (<tenant>_<app>-...) to the app of the roles and permissions.
		Apps map[string]string `json:"apps,omitempty"`
		// Permissions are all permissions declared on methods, sorted.
		Permissions []string `json:"permissions,omitempty"`
		Services    []string `json:"services,omitempty"`
	}

	Methods map[string]struct{}

	Auditable map[string]bool

	RoleContext map[string]v1.RoleContext

	Visibility struct {
		Public map[string]bool `json:"public,omitempty"`
		Self   map[string]bool `json:"self,omitempty"`
	}
)

// ScopelessMethods returns the public and self visible methods, they are callable without a scope, sorted.
func (sp *ServicePermissions) ScopelessMethods() []string {
	methods := make([]string, 0, len(sp.Visibility.Public)+len(sp.Visibility.Self))
	for method := range sp.Methods {
		if sp.Visibility.Public[method] || sp.Visibility.Self[method] {
			methods = append(methods, method)
		}
	}
	slices.Sort(methods)
	return methods
}
