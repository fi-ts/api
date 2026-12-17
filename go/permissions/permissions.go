package permissions

import (
	_ "embed"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
)

type (
	ServicePermissions struct {
		Roles      Roles      `json:"roles"`
		Methods    Methods    `json:"methods"`
		Visibility Visibility `json:"visibility"`
		Auditable  Auditable  `json:"auditable,omitempty"`
		Resources  Resources  `json:"resources,omitempty"`
		// RoleContext maps a method to the role context its roles apply in.
		// Methods without an explicit role context are absent and therefore
		// resolve to v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED.
		RoleContext RoleContext `json:"role_context,omitempty"`
		// Products maps a method to the product of its service.
		// Methods of core services are absent and therefore resolve to v1.Product_PRODUCT_UNSPECIFIED.
		Products Products `json:"products,omitempty"`
		// ResourceProducts maps a resource type to the product of the services acting on it.
		// Resource types of core services are absent.
		ResourceProducts ResourceProducts `json:"resource_products,omitempty"`
		Services         []string         `json:"services,omitempty"`
	}

	Methods map[string]struct{}

	Auditable map[string]bool

	Tenant           map[v1.TenantRole]Methods
	Project          map[v1.ProjectRole]Methods
	Resource         map[v1.ResourceRole]Methods
	Resources        map[string]v1.ResourceType
	RoleContext      map[string]v1.RoleContext
	Products         map[string]v1.Product
	ResourceProducts map[v1.ResourceType]v1.Product

	// Roles
	Roles struct {
		Tenant   Tenant   `json:"tenant,omitempty"`
		Project  Project  `json:"project,omitempty"`
		Resource Resource `json:"resource,omitempty"`
	}

	Visibility struct {
		Public   map[string]bool `json:"public,omitempty"`
		Self     map[string]bool `json:"self,omitempty"`
		Tenant   map[string]bool `json:"tenant,omitempty"`
		Project  map[string]bool `json:"project,omitempty"`
		Resource map[string]bool `json:"resource,omitempty"`
	}
)
