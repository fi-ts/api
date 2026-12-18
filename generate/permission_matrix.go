package main

import (
	"slices"
	"strings"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/fi-ts/api/go/permissions"
)

type (
	// permissionMatrixMethod is a method with the permission it requires.
	permissionMatrixMethod struct {
		Service    string
		Method     string
		Permission string
		// Scope is the kind of scope path of the request.
		Scope string
		// Context is the role context the method requires, empty if any context is accepted.
		Context          string
		VisibleFromBelow bool
		DeferredCheck    bool
	}

	// permissionMatrixPermission is a permission with the roles that contain it.
	permissionMatrixPermission struct {
		Permission string
		// Roles reports for each role of the section whether it contains the permission.
		Roles []bool
	}

	// permissionMatrixApp groups the methods and permissions of an app.
	permissionMatrixApp struct {
		// Name is the app, e.g. "mvm", or "fco" for the core platform.
		Name string
		// Groups are the group prefixes of the app, e.g. "mvm" for groups like "<tenant>_mvm-all-all-view".
		Groups      []string
		Methods     []permissionMatrixMethod
		Roles       []string
		Permissions []permissionMatrixPermission
	}

	// permissionMatrixData is the data of the permission matrix template.
	permissionMatrixData struct {
		Apps []permissionMatrixApp
		// Scopeless are the public and self methods.
		Scopeless []permissionMatrixMethod
	}
)

// permissionMatrix groups all methods and permissions by app: the core platform first, then the other apps sorted.
func permissionMatrix(sp *permissions.ServicePermissions) permissionMatrixData {
	var (
		data      permissionMatrixData
		byApp     = map[string][]permissionMatrixMethod{}
		scopeless []permissionMatrixMethod
	)

	for method := range sp.Methods {
		service, name, _ := strings.Cut(strings.TrimPrefix(method, "/"), "/")
		row := permissionMatrixMethod{
			Service:          service,
			Method:           name,
			Permission:       sp.Permission[method],
			VisibleFromBelow: sp.VisibleFromBelow[method],
			DeferredCheck:    sp.DeferredCheck[method],
		}
		if rc := sp.RoleContext[method]; rc != v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED {
			row.Context = strings.TrimPrefix(rc.String(), "ROLE_CONTEXT_")
		}

		switch {
		case sp.Visibility.Public[method]:
			row.Scope = "public"
			scopeless = append(scopeless, row)
		case sp.Visibility.Self[method]:
			row.Scope = "self"
			scopeless = append(scopeless, row)
		default:
			row.Scope = strings.ToLower(strings.TrimPrefix(sp.Scope[method].String(), "SCOPE_"))
			app, _, _ := strings.Cut(row.Permission, ".")
			byApp[app] = append(byApp[app], row)
		}
	}

	sortMethods := func(rows []permissionMatrixMethod) {
		slices.SortFunc(rows, func(a, b permissionMatrixMethod) int {
			if c := strings.Compare(a.Service, b.Service); c != 0 {
				return c
			}
			return strings.Compare(a.Method, b.Method)
		})
	}
	sortMethods(scopeless)
	data.Scopeless = scopeless

	apps := make([]string, 0, len(byApp))
	for app := range byApp {
		apps = append(apps, app)
	}
	slices.SortFunc(apps, func(a, b string) int {
		// the core platform first
		if (a == coreApp) != (b == coreApp) {
			if a == coreApp {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	})

	for _, app := range apps {
		rows := byApp[app]
		sortMethods(rows)

		section := permissionMatrixApp{Name: app, Methods: rows}
		for group, groupApp := range sp.Apps {
			if groupApp == app {
				section.Groups = append(section.Groups, group)
			}
		}
		slices.Sort(section.Groups)

		// the roles of the app, and the core roles which include them
		for _, a := range []string{app, coreApp} {
			for _, level := range roleLevels {
				role := a + "." + level
				if !slices.Contains(section.Roles, role) {
					section.Roles = append(section.Roles, role)
				}
			}
		}

		var appPermissions []string
		for _, permission := range sp.Permissions {
			if a, _, _ := strings.Cut(permission, "."); a == app {
				appPermissions = append(appPermissions, permission)
			}
		}
		for _, permission := range appPermissions {
			row := permissionMatrixPermission{Permission: permission}
			for _, role := range section.Roles {
				row.Roles = append(row.Roles, slices.Contains(sp.Roles[role], permission))
			}
			section.Permissions = append(section.Permissions, row)
		}

		data.Apps = append(data.Apps, section)
	}

	return data
}
