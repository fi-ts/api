package apitests

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/fi-ts/api/go/tests/protoparser"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/descriptorpb"
)

type (
	tenant     struct{}
	project    struct{}
	visibility struct{}
)

func (tenant) Get(methodOpts []*descriptorpb.UninterpretedOption) (scopes []string) {
	scopes = getScopes(methodOpts, []string{
		v1.TenantRole_TENANT_ROLE_ADMIN.String(),
		v1.TenantRole_TENANT_ROLE_EDITOR.String(),
		v1.TenantRole_TENANT_ROLE_VIEWER.String(),
	})
	return
}

func (project) Get(methodOpts []*descriptorpb.UninterpretedOption) (scopes []string) {
	scopes = getScopes(methodOpts, []string{
		v1.ProjectRole_PROJECT_ROLE_ADMIN.String(),
		v1.ProjectRole_PROJECT_ROLE_EDITOR.String(),
		v1.ProjectRole_PROJECT_ROLE_VIEWER.String(),
	})
	return
}

func (visibility) Get(methodOpts []*descriptorpb.UninterpretedOption) (scopes []string) {
	scopes = getScopes(methodOpts, []string{
		v1.Visibility_VISIBILITY_PUBLIC.String(),
		v1.Visibility_VISIBILITY_SELF.String(),
	})
	return
}

func getScopes(methodOpts []*descriptorpb.UninterpretedOption, identifiers []string) (scopes []string) {
	for _, methodOpt := range methodOpts {
		for _, namePart := range methodOpt.GetName() {
			if !namePart.GetIsExtension() {
				continue
			}
			if slices.Contains(identifiers, methodOpt.GetIdentifierValue()) {
				scopes = append(scopes, methodOpt.GetIdentifierValue())
			}
		}
	}
	return
}

func getProtos(root string) ([]string, error) {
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
	)

	files, err := walk(root)
	if err != nil {
		return nil, err
	}
	return files, nil
}

func Test_APIScopes(t *testing.T) {
	err := validateProto("../../proto")
	require.NoError(t, err)
	// err = validateProto("./testproto")

	// errs := errors.Join(
	// 	errors.New("api service method: \"/fits.api.v1.WrongProjectService/Add\" has apiv1.TenantRole but request payload \"WrongProjectServiceAddRequest\" does not have a tenant field"),
	// 	errors.New("api service method: \"/fits.api.v1.WrongProjectService/Get\" has apiv1.ProjectRole but request payload \"WrongProjectServiceGetRequest\" does not have a project field"),
	// 	errors.New("api service method: \"/fits.api.v1.WrongProjectService/List\" has no scope defined. one scope needs to be defined though. use one of the following scopes: [apiv1.ProjectRole apiv1.TenantRole apiv1.Visibility]"),
	// 	errors.New("api service method: \"/fits.api.v1.WrongProjectService/Update\" does not have a update_meta field in WrongProjectServiceUpdateRequest"),
	// 	errors.New("api service method: \"/fits.api.v1.WrongProjectService/Update\" can not have apiv1.ProjectRole ([PROJECT_ROLE_ADMIN]) and apiv1.Visibility ([VISIBILITY_PUBLIC]) at the same time. only one scope is allowed."),
	// 	errors.New("api service method: \"/fits.api.v1.WrongProjectService/Delete\" has apiv1.ProjectRole but request payload \"WrongProjectServiceDeleteRequest\" does not have a project field"),
	// 	errors.New("api service method: \"/fits.api.v1.WrongProjectService/Delete\" can not have apiv1.ProjectRole ([PROJECT_ROLE_ADMIN]) and apiv1.Visibility ([VISIBILITY_PUBLIC]) at the same time. only one scope is allowed."),
	// 	errors.New("api service method: \"/fits.api.v1.WrongProjectService/Charge\" has no scope defined. one scope needs to be defined though. use one of the following scopes: [apiv1.ProjectRole apiv1.TenantRole apiv1.Visibility]"),
	// )

	// require.Equal(t, err, errs)
}

func Test_FieldNumbering(t *testing.T) {
	files, err := getProtos("../../proto")
	require.NoError(t, err)
	var errs []error

	for _, filename := range files {
		fd, err := protoparser.Parse(filename)
		require.NoError(t, err)

		for _, mt := range fd.GetMessageType() {
			var (
				firstField = true
				lastNumber int32
			)

			// reserved collects the field numbers marked reserved on this message; gaps over them are allowed.
			reserved := map[int32]bool{}
			for _, rr := range mt.GetReservedRange() {
				// Reserved ranges are [start, end) with end exclusive.
				for n := rr.GetStart(); n < rr.GetEnd(); n++ {
					reserved[n] = true
				}
			}

			for _, field := range mt.GetField() {
				if field.Number != nil {
					if firstField {
						// Enable if the first field must start with 1
						// if *field.Number != 1 {
						// 	errs = append(errs, fmt.Errorf("%s %s %s %d != %d", filename, *mt.Name, *field.Name, 1, *field.Number))
						// }
						firstField = false
					} else {
						// Skip reserved slots so a reserved gap is not a violation.
						expected := lastNumber + 1
						for reserved[expected] {
							expected++
						}
						if expected != *field.Number {
							errs = append(errs, fmt.Errorf("%s %s %s %d != %d", filename, *mt.Name, *field.Name, expected, *field.Number))
						}
					}
					lastNumber = *field.Number
				}
			}
		}

		for _, et := range fd.GetEnumType() {
			var (
				firstField = true
				lastNumber int32
			)

			for _, value := range et.GetValue() {
				if value.Number != nil {
					if firstField {
						if *value.Number != 0 {
							errs = append(errs, fmt.Errorf("%s %s %s %d != %d", filename, *et.Name, *value.Name, 0, *value.Number))
						}
						firstField = false
					} else {
						if lastNumber+1 != *value.Number {
							errs = append(errs, fmt.Errorf("%s %s %s %d != %d", filename, *et.Name, *value.Name, lastNumber+1, *value.Number))
						}
					}
					lastNumber = *value.Number
				}
			}
		}
	}
	require.NoError(t, errors.Join(errs...))
}

func validateProto(root string) error {
	var (
		tr v1.TenantRole
		pr v1.ProjectRole
		vr v1.Visibility

		trs = fmt.Sprintf("%T", tr)
		prs = fmt.Sprintf("%T", pr)
		vrs = fmt.Sprintf("%T", vr)

		// add all *rs from above here
		scopeKeys = []string{
			trs, prs, vrs,
		}
	)
	slices.Sort(scopeKeys)
	files, err := getProtos(root)
	if err != nil {
		return err
	}

	// Parse every proto up front so cross-file type references resolve.
	// messagesByFQN is keyed by fully qualified name with a leading dot, matching the TypeName format.
	var fds []*descriptorpb.FileDescriptorProto
	messagesByFQN := map[string][]*descriptorpb.FieldDescriptorProto{}
	for _, filename := range files {
		fd, err := protoparser.Parse(filename)
		if err != nil {
			return err
		}
		fds = append(fds, fd)
		pkg := fd.GetPackage()
		for _, mt := range fd.GetMessageType() {
			messagesByFQN["."+pkg+"."+mt.GetName()] = mt.GetField()
		}
	}

	var errs []error
	for _, fd := range fds {
		pkg := fd.GetPackage()
		for _, serviceDesc := range fd.GetService() {
			for _, method := range serviceDesc.GetMethod() {
				var (
					methodName  = fmt.Sprintf("/%s.%s/%s", fd.GetPackage(), serviceDesc.GetName(), method.GetName())
					methodOpts  = method.GetOptions().GetUninterpretedOption()
					methodScope = ""
					scopes      = map[string][]string{
						trs: tenant{}.Get(methodOpts),
						prs: project{}.Get(methodOpts),
						vrs: visibility{}.Get(methodOpts),
					}
					allScopeNames = func() (names []string) {
						for name := range scopes {
							names = append(names, name)
						}
						return
					}()
				)

				var auditingSpecified bool
				for _, methodOpt := range methodOpts {
					if *methodOpt.IdentifierValue == v1.Auditing_AUDITING_EXCLUDED.String() || *methodOpt.IdentifierValue == v1.Auditing_AUDITING_INCLUDED.String() {
						auditingSpecified = true
					}
				}
				if !auditingSpecified {
					errs = append(errs, fmt.Errorf("api service method: %q does not have auditing specified", methodName))
				}

				// Sort all to have stable results
				slices.Sort(allScopeNames)

				// inputFields collects request payload fields including nested messages across files, so wrapped requests are checked too.
				inputFields := func() (fields []*descriptorpb.FieldDescriptorProto) {
					// fqn normalizes a type reference to a fully qualified name with a leading dot.
					fqn := func(name string) string {
						if strings.HasPrefix(name, ".") {
							return name
						}
						return "." + pkg + "." + name
					}
					visited := map[string]bool{}
					var walk func(name string)
					walk = func(name string) {
						key := fqn(name)
						if visited[key] {
							return
						}
						visited[key] = true
						for _, f := range messagesByFQN[key] {
							fields = append(fields, f)
							if tn := f.GetTypeName(); tn != "" {
								walk(tn)
							}
						}
					}
					walk(method.GetInputType())
					return fields
				}()

				for _, mt := range fd.GetMessageType() {
					if mt.GetName() != method.GetInputType() {
						continue
					}
					var (
						updateRequest string
					)
					if strings.Contains(mt.GetName(), "UpdateRequest") {
						var (
							hasUpdatedAtField bool
						)
						// Use inputFields (which walks nested messages) so that
						// Validate*UpdateRequest wrappers that embed the real
						// UpdateRequest are accepted as long as the nested message
						// carries the update_meta field.
						for _, field := range inputFields {
							if field.GetName() == "update_meta" {
								hasUpdatedAtField = true
							}
						}
						updateRequest = mt.GetName()
						if !hasUpdatedAtField {
							errs = append(errs, fmt.Errorf("api service method: %q does not have a update_meta field in %s", methodName, updateRequest))
						}
					}
				}

				for _, name := range scopeKeys {
					s := scopes[name]
					if len(s) == 0 {
						continue
					}
					if methodScope != "" {
						errs = append(errs, fmt.Errorf("api service method: %q can not have %s and %s (%s) at the same time. only one scope is allowed.", methodName, methodScope, name, s))
					}
					methodScope = fmt.Sprintf("%s (%s)", name, s)

					if name == prs {
						projectFound := false
						// TODO: all services should use project_uuid; drop the
						// "project" fallback once every request is streamlined.
						for _, field := range inputFields {
							if field.GetName() == "project" || field.GetName() == "project_uuid" {
								projectFound = true
							}
						}
						if !projectFound {
							errs = append(errs, fmt.Errorf("api service method: %q has %s but request payload %q does not have a project field", methodName, prs, method.GetInputType()))
						}
					}
					if name == trs {
						tenantFound := false
						for _, field := range inputFields {
							if field.GetName() == "tenant" {
								tenantFound = true
							}
						}
						if !tenantFound {
							errs = append(errs, fmt.Errorf("api service method: %q has %s but request payload %q does not have a tenant field", methodName, trs, method.GetInputType()))
						}
					}
				}

				if methodScope == "" {
					errs = append(errs, fmt.Errorf("api service method: %q has no scope defined. one scope needs to be defined though. use one of the following scopes: %s", methodName, allScopeNames))
				}
			}
		}
	}
	return errors.Join(errs...)
}

// Test_RoleContext enforces that the role_context option only appears in files suffixed with the matching context.
func Test_RoleContext(t *testing.T) {
	err := validateRoleContext("../../proto")
	require.NoError(t, err)
}

// Test_ServiceResource enforces that every service of a resource package declares the matching resource type.
func Test_ServiceResource(t *testing.T) {
	err := validateServiceResource("../../proto")
	require.NoError(t, err)
}

// serviceResourceByPackage maps each resource package to the resource type its services must declare.
var serviceResourceByPackage = map[string]string{
	"fits.api.mvm.v1":  v1.ResourceType_RESOURCE_TYPE_MANAGED_VM.String(),
	"fits.api.pcvm.v1": v1.ResourceType_RESOURCE_TYPE_PUBLIC_CLOUD_VM.String(),
}

func validateServiceResource(root string) error {
	resourceValues := []string{
		v1.ResourceType_RESOURCE_TYPE_MANAGED_VM.String(),
		v1.ResourceType_RESOURCE_TYPE_PUBLIC_CLOUD_VM.String(),
	}

	files, err := getProtos(root)
	if err != nil {
		return err
	}

	var errs []error
	for _, filename := range files {
		fd, err := protoparser.Parse(filename)
		if err != nil {
			return err
		}
		want, ok := serviceResourceByPackage[fd.GetPackage()]
		if !ok {
			continue
		}
		for _, serviceDesc := range fd.GetService() {
			serviceName := fmt.Sprintf("%s.%s", fd.GetPackage(), serviceDesc.GetName())
			declared := getScopes(serviceDesc.GetOptions().GetUninterpretedOption(), resourceValues)
			if len(declared) != 1 || declared[0] != want {
				errs = append(errs, fmt.Errorf("api service %q must declare exactly option (fits.api.v1.resource_type) = %s, found %v", serviceName, want, declared))
			}
		}
	}
	return errors.Join(errs...)
}

// roleContextFileSuffix maps each role context to the file-name suffix allowed to declare it.
var roleContextFileSuffix = map[string]string{
	v1.RoleContext_ROLE_CONTEXT_PROVIDER.String():  "_provider.proto",
	v1.RoleContext_ROLE_CONTEXT_ON_BEHALF.String(): "_on_behalf.proto",
}

func validateRoleContext(root string) error {
	// roleContextValues are the non-UNSPECIFIED role context identifiers; UNSPECIFIED is treated as absent.
	roleContextValues := []string{
		v1.RoleContext_ROLE_CONTEXT_PROVIDER.String(),
		v1.RoleContext_ROLE_CONTEXT_ON_BEHALF.String(),
	}

	files, err := getProtos(root)
	if err != nil {
		return err
	}

	var errs []error
	for _, filename := range files {
		fd, err := protoparser.Parse(filename)
		if err != nil {
			return err
		}
		base := filepath.Base(filename)
		for _, serviceDesc := range fd.GetService() {
			for _, method := range serviceDesc.GetMethod() {
				for _, context := range getScopes(method.GetOptions().GetUninterpretedOption(), roleContextValues) {
					wantSuffix := roleContextFileSuffix[context]
					if strings.HasSuffix(base, wantSuffix) {
						continue
					}
					methodName := fmt.Sprintf("/%s.%s/%s", fd.GetPackage(), serviceDesc.GetName(), method.GetName())
					errs = append(errs, fmt.Errorf("api service method: %q in %q declares %s but may only be set in a %q file. "+
						"move the method to the matching role context file or remove the option",
						methodName, base, context, wantSuffix))
				}
			}
		}
	}
	return errors.Join(errs...)
}
