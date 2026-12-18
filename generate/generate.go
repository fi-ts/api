package main

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"text/template"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/fi-ts/api/go/permissions"
	"github.com/fi-ts/api/go/tests/protoparser"
	sprig "github.com/go-task/slim-sprig/v3"
	"google.golang.org/protobuf/types/descriptorpb"

	_ "embed"
)

const (
	// serverReflectionInfo1alpha1 is always allowed to access to get a list of exposed services for example with grpcurl
	serverReflectionInfov1alpha1 = "/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo"
	// serverReflectionInfo is always allowed to access to get a list of exposed services for example with grpcurl
	serverReflectionInfo = "/grpc.reflection.v1.ServerReflection/ServerReflectionInfo"
)

var (
	//go:embed go_servicepermissions.tpl
	servicePermissionsTpl string
	//go:embed go_client.tpl
	clientTpl string
	//go:embed ts_client.tpl
	tsClientTpl string
	//go:embed python_client.tpl
	pythonClientTpl string
)

type api struct {
	Name        string
	ConnectName string
	Services    []struct {
		Name     string
		FileName string
	}
	Path string
}

func main() {
	fmt.Println("generating service permissions")

	perms, err := servicePermissions("../proto")
	if err != nil {
		panic(err)
	}

	err = writeTemplate("../go/permissions/servicepermissions.go", servicePermissionsTpl, perms, sprig.FuncMap())
	if err != nil {
		panic(err)
	}

	fmt.Println("generating clients")

	svcs, err := svcs("../proto")
	if err != nil {
		panic(err)
	}

	funcs := sprig.FuncMap()
	funcs["lowerFirst"] = func(s string) string {
		if len(s) == 0 {
			return s
		}
		// If the string is all uppercase (e.g. "IP", "VPN", "BMC"), lowercase the entire thing
		if s == strings.ToUpper(s) {
			return strings.ToLower(s)
		}
		return strings.ToLower(s[:1]) + s[1:]
	}

	err = writeTemplate("../go/client/client.go", clientTpl, svcs, funcs)
	if err != nil {
		panic(err)
	}

	err = writeTemplate("../js/client.ts", tsClientTpl, svcs, funcs)
	if err != nil {
		panic(err)
	}

	err = writePythonTemplate("../python/fits/client/client.py", pythonClientTpl, svcs)
	if err != nil {
		panic(err)
	}
}

func servicePermissions(root string) (*permissions.ServicePermissions, error) {
	var (
		walk = func(root string) ([]string, error) {
			var files []string
			err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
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
		roles = permissions.Roles{
			Tenant:   permissions.Tenant{},
			Project:  permissions.Project{},
			Resource: permissions.Resource{},
		}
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
			Self:     map[string]bool{},
			Tenant:   map[string]bool{},
			Project:  map[string]bool{},
			Resource: map[string]bool{},
		}
		auditable = permissions.Auditable{
			// Reflection is allowed for tooling but must not be audited.
			serverReflectionInfov1alpha1: false,
			serverReflectionInfo:         false,
		}
		services    = []string{}
		resources   = permissions.Resources{}
		roleContext = permissions.RoleContext{}
	)

	files, err := walk(root)
	if err != nil {
		return nil, err
	}

	for _, filename := range files {
		fd, err := protoparser.Parse(filename)
		if err != nil {
			return nil, err
		}
		for _, serviceDesc := range fd.GetService() {
			services = append(services, fmt.Sprintf("%s.%s", *fd.Package, *serviceDesc.Name))

			serviceResource, err := serviceResourceType(serviceDesc)
			if err != nil {
				return nil, fmt.Errorf("service %s.%s: %w", *fd.Package, *serviceDesc.Name, err)
			}

			for _, method := range serviceDesc.GetMethod() {
				methodName := fmt.Sprintf("/%s.%s/%s", *fd.Package, *serviceDesc.Name, *method.Name)
				if serviceResource != v1.ResourceType_RESOURCE_TYPE_UNSPECIFIED {
					resources[methodName] = serviceResource
				}
				methodOpts := method.Options.GetUninterpretedOption()
				for _, methodOpt := range methodOpts {
					for _, namePart := range methodOpt.Name {
						if !*namePart.IsExtension {
							continue
						}
						// Default to auditable unless an earlier option already decided,
						// otherwise options after AUDITING_EXCLUDED would override it.
						if _, ok := auditable[methodName]; !ok {
							auditable[methodName] = true
						}
						// Tenant
						switch role := *methodOpt.IdentifierValue; role {
						case v1.TenantRole_TENANT_ROLE_ADMIN.String(), v1.TenantRole_TENANT_ROLE_EDITOR.String(), v1.TenantRole_TENANT_ROLE_VIEWER.String(), v1.TenantRole_TENANT_ROLE_GUEST.String():
							apirole := v1.TenantRole(v1.TenantRole_value[role])
							if methods := roles.Tenant[apirole]; methods == nil {
								roles.Tenant[apirole] = permissions.Methods{}
							}
							roles.Tenant[apirole][methodName] = struct{}{}
							visibility.Tenant[methodName] = true
						case v1.TenantRole_TENANT_ROLE_UNSPECIFIED.String():
							// noop
						// Project
						case v1.ProjectRole_PROJECT_ROLE_ADMIN.String(), v1.ProjectRole_PROJECT_ROLE_EDITOR.String(), v1.ProjectRole_PROJECT_ROLE_VIEWER.String(), v1.ProjectRole_PROJECT_ROLE_GUEST.String():
							apirole := v1.ProjectRole(v1.ProjectRole_value[role])
							if methods := roles.Project[apirole]; methods == nil {
								roles.Project[apirole] = permissions.Methods{}
							}
							roles.Project[apirole][methodName] = struct{}{}
							visibility.Project[methodName] = true
						case v1.ProjectRole_PROJECT_ROLE_UNSPECIFIED.String():
							// noop
						// Resource
						case v1.ResourceRole_RESOURCE_ROLE_ADMIN.String(), v1.ResourceRole_RESOURCE_ROLE_EDITOR.String(), v1.ResourceRole_RESOURCE_ROLE_VIEWER.String():
							apirole := v1.ResourceRole(v1.ResourceRole_value[role])
							if methods := roles.Resource[apirole]; methods == nil {
								roles.Resource[apirole] = permissions.Methods{}
							}
							roles.Resource[apirole][methodName] = struct{}{}
							visibility.Resource[methodName] = true
						case v1.ResourceRole_RESOURCE_ROLE_UNSPECIFIED.String():
							// noop
						// Visibility
						case v1.Visibility_VISIBILITY_PUBLIC.String():
							visibility.Public[methodName] = true
						case v1.Visibility_VISIBILITY_SELF.String():
							visibility.Self[methodName] = true
						case v1.Visibility_VISIBILITY_UNSPECIFIED.String():
							// noop
						// Auditable
						case v1.Auditing_AUDITING_EXCLUDED.String():
							auditable[methodName] = false
						case v1.Auditing_AUDITING_INCLUDED.String():
							auditable[methodName] = true
						case v1.Auditing_AUDITING_UNSPECIFIED.String():
							auditable[methodName] = true
						// RoleContext
						case v1.RoleContext_ROLE_CONTEXT_PROVIDER.String(), v1.RoleContext_ROLE_CONTEXT_ON_BEHALF.String():
							roleContext[methodName] = v1.RoleContext(v1.RoleContext_value[role])
						case v1.RoleContext_ROLE_CONTEXT_UNSPECIFIED.String():
							// noop
						default:
							return nil, fmt.Errorf("unknown method identifier value detected:%s", *methodOpt.IdentifierValue)

						}
						methods[methodName] = struct{}{}
					}
				}
			}
		}
	}
	for methodName := range visibility.Resource {
		if _, ok := resources[methodName]; !ok {
			return nil, fmt.Errorf("method %s has resource_roles but its service does not declare a resource_type", methodName)
		}
	}

	slices.Sort(services)
	sp := &permissions.ServicePermissions{
		Roles:       roles,
		Methods:     methods,
		Visibility:  visibility,
		Auditable:   auditable,
		Services:    services,
		Resources:   resources,
		RoleContext: roleContext,
	}

	return sp, nil
}

// serviceResourceType returns the resource type declared on a service with the resource_type option.
func serviceResourceType(serviceDesc *descriptorpb.ServiceDescriptorProto) (v1.ResourceType, error) {
	resource := v1.ResourceType_RESOURCE_TYPE_UNSPECIFIED
	for _, opt := range serviceDesc.GetOptions().GetUninterpretedOption() {
		for _, namePart := range opt.Name {
			if !namePart.GetIsExtension() {
				continue
			}
			value, ok := v1.ResourceType_value[opt.GetIdentifierValue()]
			if !ok {
				return resource, fmt.Errorf("unknown service identifier value detected:%s", opt.GetIdentifierValue())
			}
			resource = v1.ResourceType(value)
		}
	}
	return resource, nil
}

func svcs(root string) (map[string]api, error) {
	var (
		result = map[string]api{}
		walk   = func(root string) ([]string, error) {
			var files []string
			err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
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
	)

	files, err := walk(root)
	if err != nil {
		return nil, err
	}

	for _, filename := range files {
		fd, err := protoparser.Parse(filename)
		if err != nil {
			return nil, err
		}
		_, name, _ := strings.Cut(*fd.Package, "fits.")
		name = strings.ReplaceAll(name, ".", "")

		segs := strings.Split(*fd.Package, ".")
		connectName := strings.Join(segs[len(segs)-2:], "")

		a, ok := result[name]
		if !ok {
			a = api{
				Name:        name,
				ConnectName: connectName,
				Path:        path.Dir(strings.TrimPrefix(filename, root)),
			}
		}
		for _, serviceDesc := range fd.GetService() {
			a.Services = append(a.Services, struct {
				Name     string
				FileName string
			}{
				Name:     *serviceDesc.Name,
				FileName: path.Base(filename),
			})
		}
		result[name] = a
	}

	return result, nil
}

func writeTemplate(dest, text string, data any, funcs template.FuncMap) error {
	t, err := template.New("").Funcs(funcs).Parse(text)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return err
	}

	var p []byte
	if strings.HasSuffix(dest, ".go") {
		var ferr error
		p, ferr = format.Source(buf.Bytes())
		if ferr != nil {
			return ferr
		}
	} else {
		p = buf.Bytes()
	}

	fmt.Println("wrote " + dest)

	return os.WriteFile(dest, p, 0755) // nolint:gosec
}

func writePythonTemplate(dest, text string, data any) error {
	t, err := template.New("").Funcs(sprig.FuncMap()).Parse(text)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return err
	}

	fmt.Println("wrote " + dest)

	return os.WriteFile(dest, buf.Bytes(), 0755) // nolint:gosec
}
