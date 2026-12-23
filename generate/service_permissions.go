package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/fi-ts/api/go/permissions"
	"github.com/fi-ts/api/go/tests/protoparser"
	"google.golang.org/protobuf/types/descriptorpb"
)

const (
	// serverReflectionInfo1alpha1 is always allowed to access to get a list of exposed services for example with grpcurl
	serverReflectionInfov1alpha1 = "/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo"
	// serverReflectionInfo is always allowed to access to get a list of exposed services for example with grpcurl
	serverReflectionInfo = "/grpc.reflection.v1.ServerReflection/ServerReflectionInfo"

	// coreApp is the app of the core platform
	coreApp = "fco"
	// tenantConfigApp is the app of the tenant configs, which live in the core package
	tenantConfigApp = "tcnf"
	// tenantConfigService is the only service of the core package which belongs to tenantConfigApp
	tenantConfigService = "ProviderTenantConfigService"
	corePackage         = "fits.api.v1"
)

// packageApps maps a proto package to the apps its permissions may belong to.
var packageApps = map[string][]string{
	"fits.api.mvm.v1":  {"mvm"},
	"fits.api.pcvm.v1": {"pcvm"},
	"fits.api.mvmc.v1": {"mvmc"},
	corePackage:        {coreApp, tenantConfigApp},
}

// methodOptions are the options of a method which are relevant for permissions.
type methodOptions struct {
	permission       string
	visibility       v1.Visibility
	auditing         v1.Auditing
	roleContext      v1.RoleContext
	scope            v1.Scope
	visibleFromBelow bool
	deferredCheck    bool
}

// parseMethodOptions reads the options of a method, the protos are not compiled, so the options are uninterpreted.
func parseMethodOptions(method *descriptorpb.MethodDescriptorProto) (methodOptions, error) {
	var opts methodOptions
	for _, opt := range method.GetOptions().GetUninterpretedOption() {
		if len(opt.GetName()) != 1 {
			// options of fields of an option are not used
			return opts, fmt.Errorf("unsupported option %s", optionName(opt))
		}
		namePart := opt.GetName()[0]
		if !namePart.GetIsExtension() {
			continue
		}

		// the option is either referenced fully qualified, e.g. (fits.api.v1.permission), or within the package, e.g. (permission)
		name := namePart.GetNamePart()
		if i := strings.LastIndex(name, "."); i >= 0 {
			name = name[i+1:]
		}

		enum := func(values map[string]int32) (int32, error) {
			value, ok := values[opt.GetIdentifierValue()]
			if !ok {
				return 0, fmt.Errorf("unknown %s value detected:%s", name, opt.GetIdentifierValue())
			}
			return value, nil
		}
		boolean := func() (bool, error) {
			switch opt.GetIdentifierValue() {
			case "true":
				return true, nil
			case "false":
				return false, nil
			}
			return false, fmt.Errorf("%s must be true or false, got:%q", name, opt.GetIdentifierValue())
		}

		var err error
		switch name {
		case "permission":
			if opt.StringValue == nil {
				return opts, fmt.Errorf("permission must be a string")
			}
			opts.permission = string(opt.GetStringValue())
		case "visibility":
			var v int32
			v, err = enum(v1.Visibility_value)
			opts.visibility = v1.Visibility(v)
		case "auditing":
			var v int32
			v, err = enum(v1.Auditing_value)
			opts.auditing = v1.Auditing(v)
		case "role_context":
			var v int32
			v, err = enum(v1.RoleContext_value)
			opts.roleContext = v1.RoleContext(v)
		case "scope":
			var v int32
			v, err = enum(v1.Scope_value)
			opts.scope = v1.Scope(v)
		case "visible_from_below":
			opts.visibleFromBelow, err = boolean()
		case "deferred_check":
			opts.deferredCheck, err = boolean()
		default:
			err = fmt.Errorf("unknown method option detected:%s", namePart.GetNamePart())
		}
		if err != nil {
			return opts, err
		}
	}
	return opts, nil
}

func optionName(opt *descriptorpb.UninterpretedOption) string {
	var names []string
	for _, part := range opt.GetName() {
		names = append(names, part.GetNamePart())
	}
	return strings.Join(names, ".")
}

// protoFiles lists all proto files below root.
func protoFiles(root string) ([]string, error) {
	var files []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if strings.HasSuffix(info.Name(), ".proto") {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

// messageIndex indexes the fields of all messages by their fully qualified name with a leading dot.
type messageIndex map[string][]*descriptorpb.FieldDescriptorProto

func newMessageIndex(fds []*descriptorpb.FileDescriptorProto) messageIndex {
	messages := messageIndex{}
	for _, fd := range fds {
		for _, mt := range fd.GetMessageType() {
			messages["."+fd.GetPackage()+"."+mt.GetName()] = mt.GetField()
		}
	}
	return messages
}

// lookup finds a message by the name used in the package pkg, which may be relative or fully qualified.
func (m messageIndex) lookup(pkg, name string) ([]*descriptorpb.FieldDescriptorProto, bool) {
	if strings.HasPrefix(name, ".") {
		fields, ok := m[name]
		return fields, ok
	}
	if fields, ok := m["."+pkg+"."+name]; ok {
		return fields, true
	}
	fields, ok := m["."+name]
	return fields, ok
}

// topLevelFields returns the names of the top-level fields of the request message of a method.
func (m messageIndex) topLevelFields(pkg string, method *descriptorpb.MethodDescriptorProto) ([]string, bool) {
	fields, ok := m.lookup(pkg, method.GetInputType())
	names := make([]string, 0, len(fields))
	for _, field := range fields {
		names = append(names, field.GetName())
	}
	return names, ok
}

// nestedFields returns the names of all fields of the request message of a method, including the fields of the
// messages it embeds. Requests which only wrap another request (Validate*) carry their scope there.
func (m messageIndex) nestedFields(pkg string, method *descriptorpb.MethodDescriptorProto) []string {
	var (
		names   []string
		visited = map[string]bool{}
		walk    func(name string)
	)
	walk = func(name string) {
		if visited[name] {
			return
		}
		visited[name] = true
		fields, _ := m.lookup(pkg, name)
		for _, field := range fields {
			names = append(names, field.GetName())
			if field.GetTypeName() != "" {
				walk(field.GetTypeName())
			}
		}
	}
	walk(method.GetInputType())
	return names
}

// checkScopeFields checks that the request of a method carries, possibly nested, the fields its scope path is built from.
func checkScopeFields(scope v1.Scope, deferredCheck bool, fields []string) error {
	has := func(names ...string) bool {
		for _, name := range names {
			if slices.Contains(fields, name) {
				return true
			}
		}
		return false
	}

	switch scope {
	case v1.Scope_SCOPE_TENANT:
		if !has("tenant") {
			return errors.New("tenant scoped request has no tenant field")
		}
	case v1.Scope_SCOPE_PROJECT:
		if !has("project_uuid", "project") {
			return errors.New("project scoped request has no project_uuid field")
		}
	case v1.Scope_SCOPE_RESOURCE:
		if !has("uuid", "id") || !has("project_uuid", "project") {
			return errors.New("resource scoped request has no uuid or id and project_uuid field")
		}
	case v1.Scope_SCOPE_NAMESPACE:
		switch {
		case !has("tenant"):
			return errors.New("namespace scoped request has no tenant field")
		case deferredCheck && !has("uuid", "id"):
			return errors.New("namespace scoped request with a deferred check has no uuid or id field")
		case !deferredCheck && (!has("namespace") || !has("key")):
			return errors.New("namespace scoped request has no namespace and key field")
		}
	}
	return nil
}

// deriveScope derives the scope of a method from the top-level fields of its request message:
//
//	namespace (with tenant)                    namespace
//	uuid or id, together with project_uuid     resource
//	project_uuid or project                    project
//	tenant                                     tenant
//
// It fails if no scope can be derived or if the request is ambiguous, e.g. has both uuid and id.
// Requests which only wrap another request have to declare their scope with the scope option.
func deriveScope(fields []string) (v1.Scope, error) {
	has := func(name string) bool { return slices.Contains(fields, name) }

	if has("uuid") && has("id") {
		return v1.Scope_SCOPE_UNSPECIFIED, errors.New("request has a uuid and an id field, the resource is ambiguous, declare the scope option")
	}
	if has("project_uuid") && has("project") {
		return v1.Scope_SCOPE_UNSPECIFIED, errors.New("request has a project_uuid and a project field, the project is ambiguous, declare the scope option")
	}

	var (
		resource = has("uuid") || has("id")
		project  = has("project_uuid") || has("project")
	)
	switch {
	case has("namespace"):
		if !has("tenant") {
			return v1.Scope_SCOPE_UNSPECIFIED, errors.New("request has a namespace but no tenant field")
		}
		return v1.Scope_SCOPE_NAMESPACE, nil
	case resource && project:
		return v1.Scope_SCOPE_RESOURCE, nil
	case project:
		return v1.Scope_SCOPE_PROJECT, nil
	case has("tenant"):
		return v1.Scope_SCOPE_TENANT, nil
	}
	return v1.Scope_SCOPE_UNSPECIFIED, errors.New("no scope can be derived, the request has none of the fields namespace, uuid/id with project_uuid, project_uuid or tenant, declare the scope option")
}

// checkApp checks that the app of the permission fits the proto package of the method,
// e.g. only mvm permissions in fits.api.mvm.v1 and only tcnf permissions in the ProviderTenantConfigService.
func checkApp(pkg, service, permission string) error {
	allowed, ok := packageApps[pkg]
	if !ok {
		return fmt.Errorf("package %s has no app, add it to the generator", pkg)
	}

	app, _, _ := strings.Cut(permission, ".")
	if !slices.Contains(allowed, app) {
		return fmt.Errorf("permission %q belongs to app %q but package %s only allows %v", permission, app, pkg, allowed)
	}

	if pkg == corePackage {
		if service == tenantConfigService && app != tenantConfigApp {
			return fmt.Errorf("permission %q of %s must belong to app %q", permission, service, tenantConfigApp)
		}
		if service != tenantConfigService && app == tenantConfigApp {
			return fmt.Errorf("permission %q belongs to app %q which is only allowed in %s", permission, app, tenantConfigService)
		}
	}
	return nil
}

// checkMethod validates the options of a method and returns its scope.
func checkMethod(pkg, service string, opts methodOptions, fields []string, fieldsFound bool, nested []string) (v1.Scope, error) {
	var (
		public = opts.visibility == v1.Visibility_VISIBILITY_PUBLIC
		self   = opts.visibility == v1.Visibility_VISIBILITY_SELF
	)

	if !public && !self {
		if opts.permission == "" {
			return v1.Scope_SCOPE_UNSPECIFIED, errors.New("method is neither public nor self and has no permission")
		}
	} else {
		switch {
		case opts.permission != "":
			return v1.Scope_SCOPE_UNSPECIFIED, errors.New("public and self methods must not have a permission")
		case opts.visibleFromBelow, opts.deferredCheck, opts.scope != v1.Scope_SCOPE_UNSPECIFIED:
			return v1.Scope_SCOPE_UNSPECIFIED, errors.New("public and self methods must not have scope, visible_from_below or deferred_check")
		}
		return v1.Scope_SCOPE_UNSPECIFIED, nil
	}

	if !permissionRegex.MatchString(opts.permission) {
		return v1.Scope_SCOPE_UNSPECIFIED, fmt.Errorf("permission %q must have the form <app>.<resource>.<verb> in lowercase letters", opts.permission)
	}
	if err := checkApp(pkg, service, opts.permission); err != nil {
		return v1.Scope_SCOPE_UNSPECIFIED, err
	}

	verb := opts.permission[strings.LastIndex(opts.permission, ".")+1:]
	if opts.visibleFromBelow && verb != "get" && verb != "list" {
		return v1.Scope_SCOPE_UNSPECIFIED, fmt.Errorf("visible_from_below is only allowed on read methods (verb get or list), permission is %q", opts.permission)
	}

	scope := opts.scope
	if scope == v1.Scope_SCOPE_UNSPECIFIED {
		if !fieldsFound {
			return v1.Scope_SCOPE_UNSPECIFIED, errors.New("request message not found, declare the scope option")
		}
		var err error
		scope, err = deriveScope(fields)
		if err != nil {
			return v1.Scope_SCOPE_UNSPECIFIED, err
		}
	}

	app, _, _ := strings.Cut(opts.permission, ".")
	switch scope {
	case v1.Scope_SCOPE_RESOURCE:
		if app == coreApp || app == tenantConfigApp {
			return v1.Scope_SCOPE_UNSPECIFIED, fmt.Errorf("resource scope needs the permission of a product, not %q, the path of a resource contains the app", app)
		}
	case v1.Scope_SCOPE_NAMESPACE:
		if app != tenantConfigApp {
			return v1.Scope_SCOPE_UNSPECIFIED, fmt.Errorf("namespace scope is only allowed for %s permissions, not %q", tenantConfigApp, app)
		}
	}
	if opts.deferredCheck && scope != v1.Scope_SCOPE_NAMESPACE && scope != v1.Scope_SCOPE_RESOURCE {
		return v1.Scope_SCOPE_UNSPECIFIED, errors.New("deferred_check is only allowed for resource and namespace scoped methods")
	}

	if err := checkScopeFields(scope, opts.deferredCheck, nested); err != nil {
		return v1.Scope_SCOPE_UNSPECIFIED, err
	}

	return scope, nil
}

// servicePermissions reads the method options of all protos below protoRoot and the role catalog
// and returns the permission tables, it fails if any method or the catalog violates a rule.
func servicePermissions(protoRoot, catalogFile string) (*permissions.ServicePermissions, error) {
	files, err := protoFiles(protoRoot)
	if err != nil {
		return nil, err
	}

	fds := make([]*descriptorpb.FileDescriptorProto, 0, len(files))
	for _, filename := range files {
		fd, err := protoparser.Parse(filename)
		if err != nil {
			return nil, err
		}
		fds = append(fds, fd)
	}
	messages := newMessageIndex(fds)

	var (
		errs    []error
		methods = permissions.Methods{
			// Allow service reflection to list available methods
			serverReflectionInfov1alpha1: struct{}{},
			serverReflectionInfo:         struct{}{},
		}
		visibility = permissions.Visibility{
			Public: map[string]bool{
				// Allow service reflection to list available methods
				serverReflectionInfov1alpha1: true,
				serverReflectionInfo:         true,
			},
			Self: map[string]bool{},
		}
		permission       = map[string]string{}
		scope            = map[string]v1.Scope{}
		visibleFromBelow = map[string]bool{}
		deferredCheck    = map[string]bool{}
		auditable        = permissions.Auditable{
			serverReflectionInfov1alpha1: false,
			serverReflectionInfo:         false,
		}
		roleContext = permissions.RoleContext{}
		services    = []string{}
		declared    = map[string]bool{}
	)

	for _, fd := range fds {
		for _, serviceDesc := range fd.GetService() {
			services = append(services, fmt.Sprintf("%s.%s", fd.GetPackage(), serviceDesc.GetName()))

			for _, method := range serviceDesc.GetMethod() {
				methodName := fmt.Sprintf("/%s.%s/%s", fd.GetPackage(), serviceDesc.GetName(), method.GetName())

				opts, err := parseMethodOptions(method)
				if err != nil {
					return nil, fmt.Errorf("method %s: %w", methodName, err)
				}

				fields, found := messages.topLevelFields(fd.GetPackage(), method)
				methodScope, err := checkMethod(fd.GetPackage(), serviceDesc.GetName(), opts, fields, found, messages.nestedFields(fd.GetPackage(), method))
				if err != nil {
					errs = append(errs, fmt.Errorf("method %s: %w", methodName, err))
					continue
				}

				methods[methodName] = struct{}{}
				auditable[methodName] = opts.auditing != v1.Auditing_AUDITING_EXCLUDED

				switch opts.visibility {
				case v1.Visibility_VISIBILITY_PUBLIC:
					visibility.Public[methodName] = true
				case v1.Visibility_VISIBILITY_SELF:
					visibility.Self[methodName] = true
				}
				if opts.roleContext != v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED {
					roleContext[methodName] = opts.roleContext
				}
				if opts.permission != "" {
					permission[methodName] = opts.permission
					scope[methodName] = methodScope
					declared[opts.permission] = true
				}
				if opts.visibleFromBelow {
					visibleFromBelow[methodName] = true
				}
				if opts.deferredCheck {
					deferredCheck[methodName] = true
				}
			}
		}
	}
	if len(errs) > 0 {
		return nil, joinSorted(errs)
	}

	slices.Sort(services)
	allPermissions := make([]string, 0, len(declared))
	for p := range declared {
		allPermissions = append(allPermissions, p)
	}
	slices.Sort(allPermissions)

	c, err := loadCatalog(catalogFile)
	if err != nil {
		return nil, err
	}
	roles, err := c.expand(allPermissions)
	if err != nil {
		return nil, err
	}

	return &permissions.ServicePermissions{
		Methods:          methods,
		Visibility:       visibility,
		Permission:       permission,
		Scope:            scope,
		VisibleFromBelow: visibleFromBelow,
		DeferredCheck:    deferredCheck,
		RoleContext:      roleContext,
		Auditable:        auditable,
		Roles:            roles,
		Apps:             c.Apps,
		Permissions:      allPermissions,
		Services:         services,
	}, nil
}
