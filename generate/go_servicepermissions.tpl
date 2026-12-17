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
		Roles:      Roles{
			Tenant:  Tenant{
				{{- range $role, $methods := .Roles.Tenant }}
					v1.TenantRole_{{ $role }}: map[string]struct{}{
						{{- range $method,$v := $methods }}
							"{{ $method }}":{{ $v }},
						{{- end }}
					},
				{{- end }}
			},
			Project: Project{
				{{- range $role, $methods := .Roles.Project }}
					v1.ProjectRole_{{ $role }}: map[string]struct{}{
						{{- range $method,$v := $methods }}
							"{{ $method }}":{{ $v }},
						{{- end }}
					},
				{{- end }}
			},
			Resource: Resource{
				{{- range $role, $methods := .Roles.Resource }}
					v1.ResourceRole_{{ $role }}: map[string]struct{}{
						{{- range $method,$v := $methods }}
							"{{ $method }}":{{ $v }},
						{{- end }}
					},
				{{- end }}
			},
		},
		Methods:    map[string]struct{}{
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
			Tenant:    map[string]bool{
{{- range $key, $value := .Visibility.Tenant }}
	"{{ $key }}": {{ $value }} ,
{{- end }}
			},
			Project:    map[string]bool{
{{- range $key, $value := .Visibility.Project }}
	"{{ $key }}": {{ $value }} ,
{{- end }}
			},
			Resource:    map[string]bool{
{{- range $key, $value := .Visibility.Resource }}
	"{{ $key }}": {{ $value }} ,
{{- end }}
			},
		},
		Auditable:  map[string]bool{
{{- range $key, $value := .Auditable }}
	"{{ $key }}": {{ $value }} ,
{{- end }}
		},
		Resources:  map[string]v1.ResourceType{
{{- range $key, $value := .Resources }}
	"{{ $key }}": v1.ResourceType_{{ $value }} ,
{{- end }}
		},
		RoleContext: map[string]v1.RoleContext{
{{- range $key, $value := .RoleContext }}
	"{{ $key }}": v1.RoleContext_{{ $value }},
{{- end }}
		},
		Products: map[string]v1.Product{
{{- range $key, $value := .Products }}
	"{{ $key }}": v1.Product_{{ $value }},
{{- end }}
		},
		ResourceProducts: map[v1.ResourceType]v1.Product{
{{- range $key, $value := .ResourceProducts }}
	v1.ResourceType_{{ $key }}: v1.Product_{{ $value }},
{{- end }}
		},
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
	_, ok := GetServicePermissions().Visibility.Tenant[req.Spec().Procedure]
	return ok
}

func IsProjectScope(req connect.AnyRequest) bool {
	_, ok := GetServicePermissions().Visibility.Project[req.Spec().Procedure]
	return ok
}

func IsResourceScope(req connect.AnyRequest) bool {
	_, ok := GetServicePermissions().Visibility.Resource[req.Spec().Procedure]
	return ok
}

// GetResourceType returns the resource a resource scoped method acts on.
func GetResourceType(req connect.AnyRequest) (v1.ResourceType, bool) {
	resource, ok := GetServicePermissions().Resources[req.Spec().Procedure]
	return resource, ok
}

func IsAuditable(req connect.AnyRequest) bool {
	_, ok := GetServicePermissions().Auditable[req.Spec().Procedure]
	return ok
}

// GetRoleContext returns the role context the method's roles apply in.
// Methods without an explicit role context return ROLE_CONTEXT_UNSPECIFIED.
func GetRoleContext(req connect.AnyRequest) v1.RoleContext {
	return GetServicePermissions().RoleContext[req.Spec().Procedure]
}

// GetProduct returns the product the method's service belongs to.
// Methods of core services return PRODUCT_UNSPECIFIED.
func GetProduct(req connect.AnyRequest) v1.Product {
	return GetServicePermissions().Products[req.Spec().Procedure]
}

// GetTenantFromRequest returns the tenant of a tenant, project or resource scoped request.
// For project and resource scoped requests it is only found if the request carries a tenant.
func GetTenantFromRequest(req connect.AnyRequest) (string, bool) {
	if !IsTenantScope(req) && !IsProjectScope(req) && !IsResourceScope(req) {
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
