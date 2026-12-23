package main

import (
	"slices"
	"strings"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/fi-ts/api/go/permissions"
)

type (
	// tsMethod is a method in the form the typescript template needs it.
	tsMethod struct {
		Name       string
		Permission string
		// Scope is the name of the member of the typescript enum Scope, e.g. TENANT.
		Scope            string
		VisibleFromBelow bool
		DeferredCheck    bool
		// RoleContext is the name of the member of the typescript enum RoleContext, e.g. ON_BEHALF.
		RoleContext string
		// Visibility is public or self.
		Visibility string
		Auditable  bool
	}

	// tsPermissionsData is the data of the typescript permissions template.
	tsPermissionsData struct {
		Methods     []tsMethod
		Roles       map[string][]string
		Apps        map[string]string
		Permissions []string
		Services    []string
	}
)

// tsPermissions converts the permission tables for the typescript template, methods are sorted by name.
func tsPermissions(sp *permissions.ServicePermissions) tsPermissionsData {
	methods := make([]tsMethod, 0, len(sp.Methods))
	for name := range sp.Methods {
		m := tsMethod{
			Name:             name,
			Permission:       sp.Permission[name],
			VisibleFromBelow: sp.VisibleFromBelow[name],
			DeferredCheck:    sp.DeferredCheck[name],
			Auditable:        sp.Auditable[name],
		}
		if m.Permission != "" {
			m.Scope = strings.TrimPrefix(sp.Scope[name].String(), "SCOPE_")
		}
		if rc := sp.RoleContext[name]; rc != v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED {
			m.RoleContext = strings.TrimPrefix(rc.String(), "ROLE_CONTEXT_")
		}
		switch {
		case sp.Visibility.Public[name]:
			m.Visibility = "public"
		case sp.Visibility.Self[name]:
			m.Visibility = "self"
		}
		methods = append(methods, m)
	}
	slices.SortFunc(methods, func(a, b tsMethod) int {
		return strings.Compare(a.Name, b.Name)
	})

	return tsPermissionsData{
		Methods:     methods,
		Roles:       sp.Roles,
		Apps:        sp.Apps,
		Permissions: sp.Permissions,
		Services:    sp.Services,
	}
}
