package main

import (
	"slices"
	"strings"

	"github.com/fi-ts/api/go/enum"
	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/fi-ts/api/go/permissions"
)

type (
	// permissionMatrixRow is a method together with the roles that may call it.
	permissionMatrixRow struct {
		Service string
		Method  string
		// Scope is how the subject of a request is determined: public, self, tenant, project or resource.
		Scope string
		// Admin, Editor, Viewer and Guest report whether the method allows the role of its scope.
		Admin, Editor, Viewer, Guest bool
		// Context is the role context the method requires, empty if any context is accepted.
		Context string
		// Resource is the resource type of resource scoped methods.
		Resource string
	}

	// permissionMatrixProduct groups the methods of a product.
	permissionMatrixProduct struct {
		// Name is the product, e.g. "mvm", or "core" for the core platform.
		Name string
		// Prefix is the application prefix of the product's realm role groups.
		Prefix string
		Enum   string
		Rows   []permissionMatrixRow
	}
)

// permissionMatrix groups all methods by product: the core platform first, then the products in enum order.
func permissionMatrix(sp *permissions.ServicePermissions) []permissionMatrixProduct {
	byProduct := map[v1.Product][]permissionMatrixRow{}

	for method := range sp.Methods {
		service, name, _ := strings.Cut(strings.TrimPrefix(method, "/"), "/")

		row := permissionMatrixRow{
			Service: service,
			Method:  name,
			Scope:   methodScope(sp, method),
		}

		has := func(tenant v1.TenantRole, project v1.ProjectRole, resource v1.ResourceRole) bool {
			_, t := sp.Roles.Tenant[tenant][method]
			_, p := sp.Roles.Project[project][method]
			_, r := sp.Roles.Resource[resource][method]
			return t || p || r
		}
		row.Admin = has(v1.TenantRole_TENANT_ROLE_ADMIN, v1.ProjectRole_PROJECT_ROLE_ADMIN, v1.ResourceRole_RESOURCE_ROLE_ADMIN)
		row.Editor = has(v1.TenantRole_TENANT_ROLE_EDITOR, v1.ProjectRole_PROJECT_ROLE_EDITOR, v1.ResourceRole_RESOURCE_ROLE_EDITOR)
		row.Viewer = has(v1.TenantRole_TENANT_ROLE_VIEWER, v1.ProjectRole_PROJECT_ROLE_VIEWER, v1.ResourceRole_RESOURCE_ROLE_VIEWER)
		row.Guest = has(v1.TenantRole_TENANT_ROLE_GUEST, v1.ProjectRole_PROJECT_ROLE_GUEST, v1.ResourceRole_RESOURCE_ROLE_UNSPECIFIED)

		if rc := sp.RoleContext[method]; rc != v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED {
			row.Context = strings.TrimPrefix(rc.String(), "ROLE_CONTEXT_")
		}
		if rt, ok := sp.Resources[method]; ok {
			row.Resource = strings.TrimPrefix(rt.String(), "RESOURCE_TYPE_")
		}

		product := sp.Products[method]
		byProduct[product] = append(byProduct[product], row)
	}

	products := make([]v1.Product, 0, len(byProduct))
	for product := range byProduct {
		products = append(products, product)
	}
	slices.Sort(products)

	result := make([]permissionMatrixProduct, 0, len(products))
	for _, product := range products {
		rows := byProduct[product]
		slices.SortFunc(rows, func(a, b permissionMatrixRow) int {
			if c := strings.Compare(a.Service, b.Service); c != 0 {
				return c
			}
			return strings.Compare(a.Method, b.Method)
		})

		group := permissionMatrixProduct{Name: "core", Prefix: "fco", Enum: product.String(), Rows: rows}
		if product != v1.Product_PRODUCT_UNSPECIFIED {
			if s, err := enum.GetStringValue(product); err == nil {
				group.Name, group.Prefix = *s, *s
			}
		}
		result = append(result, group)
	}

	return result
}

// methodScope is how the subject of a request to the method is determined.
func methodScope(sp *permissions.ServicePermissions, method string) string {
	switch {
	case sp.Visibility.Public[method]:
		return "public"
	case sp.Visibility.Self[method]:
		return "self"
	}

	var scopes []string
	if sp.Visibility.Tenant[method] {
		scopes = append(scopes, "tenant")
	}
	if sp.Visibility.Project[method] {
		scopes = append(scopes, "project")
	}
	if sp.Visibility.Resource[method] {
		scopes = append(scopes, "resource")
	}
	return strings.Join(scopes, ", ")
}
