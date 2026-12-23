// Code generated generate.go. DO NOT EDIT.
package permissions

import (
	"connectrpc.com/connect"
	v1 "github.com/fi-ts/api/go/fits/api/v1"
)

func GetServices() []string {
	return []string{
{{- range $s := .Services }}
	"{{ $s }}",
{{- end }}
	}
}

func GetServicePermissions() *ServicePermissions {
	return &ServicePermissions{
		Methods: map[string]struct{}{
{{- range $key, $value := .Methods }}
	"{{ $key }}": {{ $value }} ,
{{- end }}
		},
		Visibility: Visibility{
			Public:  map[string]bool{
{{- range $key, $value := .Visibility.Public }}
	"{{ $key }}": {{ $value }} ,
{{- end }}
			},
			Self:    map[string]bool{
{{- range $key, $value := .Visibility.Self }}
	"{{ $key }}": {{ $value }} ,
{{- end }}
			},
		},
		Permission: map[string]string{
{{- range $key, $value := .Permission }}
	"{{ $key }}": "{{ $value }}",
{{- end }}
		},
		Scope: map[string]v1.Scope{
{{- range $key, $value := .Scope }}
	"{{ $key }}": v1.Scope_{{ $value }},
{{- end }}
		},
		VisibleFromBelow: map[string]bool{
{{- range $key, $value := .VisibleFromBelow }}
	"{{ $key }}": {{ $value }},
{{- end }}
		},
		DeferredCheck: map[string]bool{
{{- range $key, $value := .DeferredCheck }}
	"{{ $key }}": {{ $value }},
{{- end }}
		},
		Auditable:  map[string]bool{
{{- range $key, $value := .Auditable }}
	"{{ $key }}": {{ $value }} ,
{{- end }}
		},
		RoleContext: map[string]v1.RoleContext{
{{- range $key, $value := .RoleContext }}
	"{{ $key }}": v1.RoleContext_{{ $value }},
{{- end }}
		},
		Roles: map[string][]string{
{{- range $role, $permissions := .Roles }}
	"{{ $role }}": {
{{- range $permission := $permissions }}
		"{{ $permission }}",
{{- end }}
	},
{{- end }}
		},
		Apps: map[string]string{
{{- range $key, $value := .Apps }}
	"{{ $key }}": "{{ $value }}",
{{- end }}
		},
		Permissions: []string{
{{- range $permission := .Permissions }}
	"{{ $permission }}",
{{- end }}
		},
		Services: GetServices(),
	}
}

func IsPublicScope(req connect.AnyRequest) bool {
	_, ok := GetServicePermissions().Visibility.Public[req.Spec().Procedure]
	return ok
}

func IsSelfScope(req connect.AnyRequest) bool {
	_, ok := GetServicePermissions().Visibility.Self[req.Spec().Procedure]
	return ok
}

func IsTenantScope(req connect.AnyRequest) bool {
	return GetServicePermissions().Scope[req.Spec().Procedure] == v1.Scope_SCOPE_TENANT
}

func IsProjectScope(req connect.AnyRequest) bool {
	return GetServicePermissions().Scope[req.Spec().Procedure] == v1.Scope_SCOPE_PROJECT
}

func IsResourceScope(req connect.AnyRequest) bool {
	return GetServicePermissions().Scope[req.Spec().Procedure] == v1.Scope_SCOPE_RESOURCE
}

func IsNamespaceScope(req connect.AnyRequest) bool {
	return GetServicePermissions().Scope[req.Spec().Procedure] == v1.Scope_SCOPE_NAMESPACE
}

// GetPermission returns the permission the method requires, public and self methods have none.
func GetPermission(req connect.AnyRequest) (string, bool) {
	permission, ok := GetServicePermissions().Permission[req.Spec().Procedure]
	return permission, ok
}

// IsAuditable reports whether calls to the method should be audited.
// Methods that are not known are audited as well.
func IsAuditable(req connect.AnyRequest) bool {
	auditable, ok := GetServicePermissions().Auditable[req.Spec().Procedure]
	return !ok || auditable
}

// GetRoleContext returns the role context the method's roles apply in.
// Methods without an explicit role context return ROLE_CONTEXT_UNSPECIFIED.
func GetRoleContext(req connect.AnyRequest) v1.RoleContext {
	return GetServicePermissions().RoleContext[req.Spec().Procedure]
}

// GetTenantFromRequest returns the tenant of a tenant, project, resource or namespace scoped request.
// For project and resource scoped requests it is only found if the request carries a tenant.
func GetTenantFromRequest(req connect.AnyRequest) (string, bool) {
	if !IsTenantScope(req) && !IsProjectScope(req) && !IsResourceScope(req) && !IsNamespaceScope(req) {
		return "", false
	}
	return getTenantFromMessage(req.Any())
}

// getTenantFromMessage returns the tenant of a request message, or ok=false
// if the message has no tenant getter. It is the lookup GetTenantFromRequest
// uses, split out so it can be tested against every request type without a
// running connect handler.
func getTenantFromMessage(msg any) (string, bool) {
	switch rq := msg.(type) {
	case interface{ GetTenant() string }:
		return rq.GetTenant(), true
	}
	return "", false
}

func GetProjectFromRequest(req connect.AnyRequest) (string, bool) {
	if !IsProjectScope(req) && !IsResourceScope(req) {
		return "", false
	}
	return getProjectFromMessage(req.Any())
}

// getProjectFromMessage returns the project of a request message, or ok=false
// if the message has no project getter. It is the lookup GetProjectFromRequest
// uses, split out so it can be tested against every request type without a
// running connect handler.
//
// Requests that only wrap another request (e.g. Validate*) have no top-level
// project field and need a hand-written GetProjectUuid in a *_project_scope.go
// file next to the generated code.
func getProjectFromMessage(msg any) (string, bool) {
	switch rq := msg.(type) {
	case interface{ GetProjectUuid() string }:
		return rq.GetProjectUuid(), true
		// TODO: all services should use project_uuid; drop the GetProject
		// fallback once every request is streamlined.
	case interface{ GetProject() string }:
		return rq.GetProject(), true
	}
	return "", false
}

// GetResourceFromRequest returns the resource instance id from a resource scoped request.
func GetResourceFromRequest(req connect.AnyRequest) (string, bool) {
	if !IsResourceScope(req) {
		return "", false
	}
	switch rq := req.Any().(type) {
	case interface{ GetUuid() string }:
		return rq.GetUuid(), true
	case interface{ GetId() string }:
		return rq.GetId(), true
	}
	return "", false
}
