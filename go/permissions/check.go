package permissions

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
)

const (
	// AllTenants is the tenant segment of on-behalf bindings which apply to all tenants.
	AllTenants = "*"

	tenantsSegment    = "tenants"
	projectsSegment   = "projects"
	namespacesSegment = "namespaces"
	configsSegment    = "configs"
)

var (
	// The segment rules must stay identical to is_scope_path in predefined_rules.proto and to js/permissions-check.ts.
	tenantRegex    = regexp.MustCompile(`^[a-z0-9][a-z0-9.@-]{0,126}[a-z0-9]$`)
	uuidRegex      = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	appRegex       = regexp.MustCompile(`^[a-z]+$`)
	namespaceRegex = regexp.MustCompile(`^[a-z]{1,8}$`)
	keyRegex       = regexp.MustCompile(`^[a-zA-Z0-9]{1,31}$`)
)

// Path is a parsed scope path. Only the fields of the form of the path are set.
//
//	tenants/<tenant>                                              Tenant
//	tenants/<tenant>/projects/<project>                           Tenant, Project
//	tenants/<tenant>/projects/<project>/<app>/<resource>          Tenant, Project, App, Resource
//	tenants/<tenant>/namespaces/<namespace>/configs/<key>         Tenant, Namespace, Key
type Path struct {
	Tenant    string
	Project   string
	App       string
	Resource  string
	Namespace string
	Key       string
}

// Kind returns the scope the path has, v1.Scope_SCOPE_UNSPECIFIED for a zero path.
func (p Path) Kind() v1.Scope {
	switch {
	case p.Key != "":
		return v1.Scope_SCOPE_NAMESPACE
	case p.Resource != "":
		return v1.Scope_SCOPE_RESOURCE
	case p.Project != "":
		return v1.Scope_SCOPE_PROJECT
	case p.Tenant != "":
		return v1.Scope_SCOPE_TENANT
	}
	return v1.Scope_SCOPE_UNSPECIFIED
}

// String returns the path.
func (p Path) String() string {
	return strings.Join(p.segments(), "/")
}

func (p Path) segments() []string {
	if p.Tenant == "" {
		return nil
	}
	segments := []string{tenantsSegment, p.Tenant}
	switch {
	case p.Key != "":
		segments = append(segments, namespacesSegment, p.Namespace, configsSegment, p.Key)
	case p.Project != "":
		segments = append(segments, projectsSegment, p.Project)
		if p.Resource != "" {
			segments = append(segments, p.App, p.Resource)
		}
	}
	return segments
}

// Wildcard reports whether the path applies to all tenants, which is only valid for on-behalf bindings.
func (p Path) Wildcard() bool {
	return p.Tenant == AllTenants
}

func validTenant(tenant string, wildcard bool) error {
	if tenant == AllTenants {
		if wildcard {
			return nil
		}
		return errors.New("tenant must not be *")
	}
	if !tenantRegex.MatchString(tenant) {
		return fmt.Errorf("invalid tenant %q", tenant)
	}
	return nil
}

func validProject(project string) error {
	if !uuidRegex.MatchString(project) {
		return fmt.Errorf("invalid project uuid %q, it must be a lowercase uuid", project)
	}
	return nil
}

// TenantPath returns the scope path of a tenant, e.g. "tenants/abc".
func TenantPath(tenant string) (string, error) {
	if err := validTenant(tenant, false); err != nil {
		return "", err
	}
	return Path{Tenant: tenant}.String(), nil
}

// ProjectPath returns the scope path of a project, e.g. "tenants/abc/projects/<uuid>".
func ProjectPath(tenant, project string) (string, error) {
	if err := validTenant(tenant, false); err != nil {
		return "", err
	}
	if err := validProject(project); err != nil {
		return "", err
	}
	return Path{Tenant: tenant, Project: project}.String(), nil
}

// ResourcePath returns the scope path of a resource in a project, e.g. "tenants/abc/projects/<uuid>/mvm/<uuid>".
// The app is the first segment of the permission of the method, e.g. "mvm" for "mvm.vms.get".
func ResourcePath(tenant, project, app, resource string) (string, error) {
	if err := validTenant(tenant, false); err != nil {
		return "", err
	}
	if err := validProject(project); err != nil {
		return "", err
	}
	if !appRegex.MatchString(app) {
		return "", fmt.Errorf("invalid app %q", app)
	}
	if !uuidRegex.MatchString(resource) {
		return "", fmt.Errorf("invalid resource uuid %q, it must be a lowercase uuid", resource)
	}
	return Path{Tenant: tenant, Project: project, App: app, Resource: resource}.String(), nil
}

// ConfigPath returns the scope path of a tenant config, e.g. "tenants/abc/namespaces/fce/configs/settings".
func ConfigPath(tenant, namespace, key string) (string, error) {
	if err := validTenant(tenant, false); err != nil {
		return "", err
	}
	if !namespaceRegex.MatchString(namespace) {
		return "", fmt.Errorf("invalid namespace %q", namespace)
	}
	if !keyRegex.MatchString(key) {
		return "", fmt.Errorf("invalid key %q", key)
	}
	return Path{Tenant: tenant, Namespace: namespace, Key: key}.String(), nil
}

// ParseScope parses a scope path of a binding, grant or request.
// Every segment is validated, the asterisk is accepted as tenant segment, use Path.Wildcard to find it,
// request paths must not contain it. The path is returned in canonical form by Path.String.
func ParseScope(path string) (Path, error) {
	segments := strings.Split(path, "/")
	if len(segments) < 2 || segments[0] != tenantsSegment {
		return Path{}, fmt.Errorf("invalid scope path %q: must start with tenants/<tenant>", path)
	}
	if err := validTenant(segments[1], true); err != nil {
		return Path{}, fmt.Errorf("invalid scope path %q: %w", path, err)
	}

	p := Path{Tenant: segments[1]}
	rest := segments[2:]

	switch {
	case len(rest) == 0:
	case len(rest) >= 2 && rest[0] == projectsSegment:
		if err := validProject(rest[1]); err != nil {
			return Path{}, fmt.Errorf("invalid scope path %q: %w", path, err)
		}
		p.Project = rest[1]
		switch len(rest) {
		case 2:
		case 4:
			if !appRegex.MatchString(rest[2]) || !uuidRegex.MatchString(rest[3]) {
				return Path{}, fmt.Errorf("invalid scope path %q: invalid resource", path)
			}
			p.App, p.Resource = rest[2], rest[3]
		default:
			return Path{}, fmt.Errorf("invalid scope path %q", path)
		}
	case len(rest) == 4 && rest[0] == namespacesSegment && rest[2] == configsSegment:
		if !namespaceRegex.MatchString(rest[1]) || !keyRegex.MatchString(rest[3]) {
			return Path{}, fmt.Errorf("invalid scope path %q: invalid namespace or key", path)
		}
		p.Namespace, p.Key = rest[1], rest[3]
	default:
		return Path{}, fmt.Errorf("invalid scope path %q", path)
	}

	return p, nil
}

// parseRequestPath parses a path of a request, it must not contain the asterisk.
func parseRequestPath(path string) (Path, error) {
	p, err := ParseScope(path)
	if err != nil {
		return Path{}, err
	}
	if p.Wildcard() {
		return Path{}, fmt.Errorf("invalid request path %q: tenant must not be *", path)
	}
	return p, nil
}

// isPrefix reports whether the segments of prefix are a prefix of the segments of full.
// The tenant segment (the second one) of a side flagged as wildcard side matches any tenant if it is an asterisk.
func isPrefix(prefix, full []string, prefixWildcard, fullWildcard bool) bool {
	if len(prefix) == 0 || len(prefix) > len(full) {
		return false
	}
	for i, segment := range prefix {
		if segment == full[i] {
			continue
		}
		if i == 1 && ((prefixWildcard && segment == AllTenants) || (fullWildcard && full[i] == AllTenants)) {
			continue
		}
		return false
	}
	return true
}

// Covers reports whether a binding or grant on bindingScope applies to requestPath: the scope is equal to the path
// or an ancestor of it, compared segment by segment ("tenants/ab" does not cover "tenants/abc").
// An asterisk as tenant segment of the scope matches any tenant, but only for on-behalf bindings.
// Invalid paths are never covered.
func Covers(bindingScope string, bindingContext v1.RoleContext, requestPath string) bool {
	binding, err := ParseScope(bindingScope)
	if err != nil {
		return false
	}
	if binding.Wildcard() && bindingContext != v1.RoleContext_ROLE_CONTEXT_ON_BEHALF {
		return false
	}
	request, err := parseRequestPath(requestPath)
	if err != nil {
		return false
	}
	return isPrefix(binding.segments(), request.segments(), true, false)
}

// CoversFromBelow reports whether a binding or grant on bindingScope is equal to requestPath or below it,
// e.g. a binding on a project is below the tenant of the project. It is the rule of methods marked visible_from_below.
// The rules for the asterisk are the ones of Covers.
func CoversFromBelow(bindingScope string, bindingContext v1.RoleContext, requestPath string) bool {
	binding, err := ParseScope(bindingScope)
	if err != nil {
		return false
	}
	if binding.Wildcard() && bindingContext != v1.RoleContext_ROLE_CONTEXT_ON_BEHALF {
		return false
	}
	request, err := parseRequestPath(requestPath)
	if err != nil {
		return false
	}
	return isPrefix(request.segments(), binding.segments(), false, true)
}

// ContextMatches reports whether a binding of bindingContext may be used for a method of methodContext:
//
//	method ON_BEHALF   only on-behalf bindings
//	method PROVIDER    provider bindings, and on-behalf bindings granted by the provider tenant
//	otherwise          every binding except on-behalf bindings, which only satisfy read methods
//	                   marked visible_from_below, so that operators can load the lookups of the target tenant
//
// grantedBy and providerTenant are only compared if grantedBy is known: Grants do not carry it.
// Bindings are only created with the provider tenant as grantedBy of provider and on-behalf context at login.
func ContextMatches(bindingContext v1.RoleContext, grantedBy string, methodContext v1.RoleContext, providerTenant string, visibleFromBelow bool) bool {
	switch methodContext {
	case v1.RoleContext_ROLE_CONTEXT_ON_BEHALF:
		return bindingContext == v1.RoleContext_ROLE_CONTEXT_ON_BEHALF
	case v1.RoleContext_ROLE_CONTEXT_PROVIDER:
		if bindingContext != v1.RoleContext_ROLE_CONTEXT_PROVIDER && bindingContext != v1.RoleContext_ROLE_CONTEXT_ON_BEHALF {
			return false
		}
		return grantedBy == "" || grantedBy == providerTenant
	default:
		return bindingContext != v1.RoleContext_ROLE_CONTEXT_ON_BEHALF || visibleFromBelow
	}
}

// GrantsFor resolves the bindings with the role catalog, one grant per binding.
// Bindings with a role which is not in the catalog grant nothing.
func (sp *ServicePermissions) GrantsFor(bindings []*v1.RoleBinding) []*v1.Grant {
	grants := make([]*v1.Grant, 0, len(bindings))
	for _, binding := range bindings {
		permissions, ok := sp.Roles[binding.GetRole()]
		if !ok {
			continue
		}
		grants = append(grants, &v1.Grant{
			Scope:       binding.GetScope(),
			Permissions: slices.Clone(permissions),
			Context:     binding.GetContext(),
		})
	}
	return grants
}

// Intersect returns the grants which are allowed by both grants and restrictions, it is used for scoped api keys.
// Where a grant and a restriction overlap, the result has the deeper scope and the permissions both contain.
// Grant and restriction must have the same context. The permissions are concrete, globs are not supported.
//
// The result is empty if nothing overlaps. The caller must then reject the request,
// a scoped api key never falls back to the grants of the user.
func Intersect(grants, restrictions []*v1.Grant) []*v1.Grant {
	var result []*v1.Grant
	for _, grant := range grants {
		for _, restriction := range restrictions {
			if grant.GetContext() != restriction.GetContext() {
				continue
			}
			if wildcardWithoutOnBehalf(grant) || wildcardWithoutOnBehalf(restriction) {
				continue
			}
			scope, ok := overlap(grant.GetScope(), restriction.GetScope())
			if !ok {
				continue
			}
			var permissions []string
			for _, permission := range grant.GetPermissions() {
				if slices.Contains(restriction.GetPermissions(), permission) {
					permissions = append(permissions, permission)
				}
			}
			if len(permissions) == 0 {
				continue
			}
			result = append(result, &v1.Grant{Scope: scope, Permissions: permissions, Context: grant.GetContext()})
		}
	}
	return result
}

// wildcardWithoutOnBehalf reports a grant on all tenants which is not an on-behalf grant, it is never valid.
func wildcardWithoutOnBehalf(grant *v1.Grant) bool {
	p, err := ParseScope(grant.GetScope())
	return err != nil || (p.Wildcard() && grant.GetContext() != v1.RoleContext_ROLE_CONTEXT_ON_BEHALF)
}

// overlap returns the deeper of two scopes if one covers the other.
// An asterisk as tenant segment covers every tenant but is never covered by a concrete tenant.
func overlap(a, b string) (string, bool) {
	pa, err := ParseScope(a)
	if err != nil {
		return "", false
	}
	pb, err := ParseScope(b)
	if err != nil {
		return "", false
	}
	var (
		sa = pa.segments()
		sb = pb.segments()
	)
	switch {
	case isPrefix(sa, sb, true, false):
		return b, true
	case isPrefix(sb, sa, true, false):
		return a, true
	}
	return "", false
}

// Allowed is the check of the api server and the console: it reports whether the grants allow the method on the scope path.
// requestPath is built with the builders of this package, see the package documentation.
//
//   - public and self methods need no grant and are always allowed here,
//     the caller authenticates and checks the subjects of self methods
//   - unknown methods, invalid paths and paths of another kind than the method's scope are denied
//   - a grant allows if it contains the permission, covers the path (for methods which are visible from below also
//     if the grant is below the path) and the context of the grant matches the context of the method
//   - for methods with a deferred check a tenant path is accepted before the resource is loaded,
//     the grants are then checked like for a method which is visible from below
func (sp *ServicePermissions) Allowed(grants []*v1.Grant, method, requestPath string) bool {
	if _, ok := sp.Methods[method]; !ok {
		return false
	}
	if sp.Visibility.Public[method] || sp.Visibility.Self[method] {
		return true
	}

	permission, ok := sp.Permission[method]
	if !ok {
		return false
	}
	path, err := parseRequestPath(requestPath)
	if err != nil {
		return false
	}

	visibleFromBelow := sp.VisibleFromBelow[method]
	switch kind := path.Kind(); {
	case kind == sp.Scope[method]:
	case sp.DeferredCheck[method] && kind == v1.Scope_SCOPE_TENANT:
		visibleFromBelow = true
	default:
		return false
	}

	if path.Kind() == v1.Scope_SCOPE_RESOURCE {
		if app, _, _ := strings.Cut(permission, "."); path.App != app {
			return false
		}
	}

	methodContext := sp.RoleContext[method]
	for _, grant := range grants {
		if !slices.Contains(grant.GetPermissions(), permission) {
			continue
		}
		if !ContextMatches(grant.GetContext(), "", methodContext, "", visibleFromBelow) {
			continue
		}
		if Covers(grant.GetScope(), grant.GetContext(), requestPath) {
			return true
		}
		if visibleFromBelow && CoversFromBelow(grant.GetScope(), grant.GetContext(), requestPath) {
			return true
		}
	}
	return false
}
