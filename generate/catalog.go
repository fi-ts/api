package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

var (
	// roleLevels are the levels every app has, the group grammar of the identity provider knows nothing else.
	roleLevels = []string{"viewer", "editor", "admin"}

	roleNameRegex       = regexp.MustCompile(`^[a-z]+\.(viewer|editor|admin)$`)
	permissionRegex     = regexp.MustCompile(`^[a-z]+(\.[a-z]+){2}$`)
	permissionGlobRegex = regexp.MustCompile(`^([a-z]+|\*)(\.([a-z]+|\*)){2}$`)
)

// catalog is the role catalog read from roles.yaml.
type catalog struct {
	// Apps maps the app of a group (<tenant>_<app>-...) to the app, the prefix of roles and permissions.
	Apps map[string]string `yaml:"apps"`
	// Roles maps a role to its entries: permissions, globs and other roles.
	Roles map[string][]string `yaml:"roles"`
}

// loadCatalog reads the role catalog.
func loadCatalog(filename string) (*catalog, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	c := &catalog{}
	dec := yaml.NewDecoder(strings.NewReader(string(content)))
	dec.KnownFields(true)
	if err := dec.Decode(c); err != nil {
		return nil, fmt.Errorf("unable to parse role catalog %s: %w", filename, err)
	}

	return c, nil
}

// expand resolves the role includes and the globs of the catalog against the declared permissions.
//
// A glob matches segment by segment, "*" matches exactly one segment, so "mvm.*.get" does not match "mvmc.hosts.get".
// A "*" on its own matches every permission. Globs must match at least one permission.
//
// The result maps every role to its concrete permissions, sorted. It fails on
//   - role names which are not <app>.<viewer|editor|admin> or of an app which is not declared in apps
//   - apps without exactly the roles viewer, editor and admin
//   - unknown roles or permissions, include cycles and globs which match nothing
//   - declared permissions which no role contains, and declared permissions of an unknown app
func (c *catalog) expand(declared []string) (map[string][]string, error) {
	var errs []error

	apps := map[string]bool{}
	for _, app := range c.Apps {
		apps[app] = true
	}
	if len(apps) == 0 {
		return nil, fmt.Errorf("role catalog does not declare any app")
	}

	for name := range c.Roles {
		if !roleNameRegex.MatchString(name) {
			errs = append(errs, fmt.Errorf("role %q must have the form <app>.<viewer|editor|admin>", name))
			continue
		}
		if app, _, _ := strings.Cut(name, "."); !apps[app] {
			errs = append(errs, fmt.Errorf("role %q belongs to app %q which is not declared in apps", name, app))
		}
	}
	for app := range apps {
		for _, level := range roleLevels {
			if _, ok := c.Roles[app+"."+level]; !ok {
				errs = append(errs, fmt.Errorf("app %q has no role %s.%s, every app needs exactly viewer, editor and admin", app, app, level))
			}
		}
	}
	for _, permission := range declared {
		app, _, _ := strings.Cut(permission, ".")
		if !apps[app] {
			errs = append(errs, fmt.Errorf("permission %q belongs to app %q which is not declared in apps", permission, app))
		}
	}
	if len(errs) > 0 {
		return nil, joinSorted(errs)
	}

	var (
		expanded = map[string][]string{}
		state    = map[string]int{} // 1: in progress, 2: done
		resolve  func(role string, path []string) ([]string, error)
	)
	resolve = func(role string, path []string) (_ []string, err error) {
		switch state[role] {
		case 2:
			return expanded[role], nil
		case 1:
			return nil, fmt.Errorf("role include cycle: %s", strings.Join(append(slices.Clone(path), role), " -> "))
		}
		state[role] = 1
		defer func() {
			// a role which failed is done, its error is reported once and not again by every role which includes it
			if err != nil {
				state[role] = 2
			}
		}()

		permissions := map[string]bool{}
		for _, entry := range c.Roles[role] {
			switch {
			case entry == "*":
				for _, permission := range declared {
					permissions[permission] = true
				}
			case strings.Contains(entry, "*"):
				if !permissionGlobRegex.MatchString(entry) {
					return nil, fmt.Errorf("role %s: glob %q must have the form <app>.<resource>.<verb> where each segment may be *", role, entry)
				}
				matched := false
				for _, permission := range declared {
					if globMatches(entry, permission) {
						permissions[permission] = true
						matched = true
					}
				}
				if !matched {
					return nil, fmt.Errorf("role %s: glob %q does not match any permission", role, entry)
				}
			case roleNameRegex.MatchString(entry):
				if _, ok := c.Roles[entry]; !ok {
					return nil, fmt.Errorf("role %s: unknown role %q", role, entry)
				}
				included, err := resolve(entry, append(slices.Clone(path), role))
				if err != nil {
					return nil, err
				}
				for _, permission := range included {
					permissions[permission] = true
				}
			case permissionRegex.MatchString(entry):
				if !slices.Contains(declared, entry) {
					return nil, fmt.Errorf("role %s: unknown permission %q, it is not declared on any method", role, entry)
				}
				permissions[entry] = true
			default:
				return nil, fmt.Errorf("role %s: entry %q is neither a permission, a glob nor a role", role, entry)
			}
		}

		result := make([]string, 0, len(permissions))
		for permission := range permissions {
			result = append(result, permission)
		}
		slices.Sort(result)

		expanded[role] = result
		state[role] = 2
		return result, nil
	}

	roles := make([]string, 0, len(c.Roles))
	for role := range c.Roles {
		roles = append(roles, role)
	}
	slices.Sort(roles)

	for _, role := range roles {
		if _, err := resolve(role, nil); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return nil, joinSorted(errs)
	}

	for _, permission := range declared {
		used := false
		for _, permissions := range expanded {
			if slices.Contains(permissions, permission) {
				used = true
				break
			}
		}
		if !used {
			errs = append(errs, fmt.Errorf("permission %q is declared on a method but no role contains it", permission))
		}
	}
	if len(errs) > 0 {
		return nil, joinSorted(errs)
	}

	return expanded, nil
}

// globMatches reports whether permission matches the glob segment by segment.
// Both must have the same number of segments, "*" matches exactly one segment.
func globMatches(glob, permission string) bool {
	var (
		globSegments       = strings.Split(glob, ".")
		permissionSegments = strings.Split(permission, ".")
	)
	if len(globSegments) != len(permissionSegments) {
		return false
	}
	for i, segment := range globSegments {
		if segment != "*" && segment != permissionSegments[i] {
			return false
		}
	}
	return true
}

// joinSorted joins the errors in a stable order.
func joinSorted(errs []error) error {
	slices.SortFunc(errs, func(a, b error) int {
		return strings.Compare(a.Error(), b.Error())
	})
	return errors.Join(errs...)
}
