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

// Test_APIScopes checks the method options of all protos: every method is either public, self or has exactly one
// permission, auditing is always specified and the options of the typed role model are gone.
// The generator additionally derives the scope of every method and checks the permissions against the role catalog.
func Test_APIScopes(t *testing.T) {
	err := validateProto("../../proto")
	require.NoError(t, err)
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

// retiredOptions are the options of the typed role model, their numbers must never be reused.
var retiredOptions = []string{"tenant_roles", "project_roles", "resource_roles", "resource_type", "product"}

// optionName returns the name of an option without its package, e.g. "permission" for (fits.api.v1.permission).
func optionName(opt *descriptorpb.UninterpretedOption) string {
	if len(opt.GetName()) == 0 {
		return ""
	}
	name := opt.GetName()[0].GetNamePart()
	return name[strings.LastIndex(name, ".")+1:]
}

func validateProto(root string) error {
	files, err := getProtos(root)
	if err != nil {
		return err
	}

	// Parse every proto up front so cross-file type references resolve.
	var fds []*descriptorpb.FileDescriptorProto
	messages := map[string][]*descriptorpb.FieldDescriptorProto{}
	// updateMetaReserved holds the messages which explicitly opt out of optimistic locking by reserving update_meta.
	updateMetaReserved := map[string]bool{}
	for _, filename := range files {
		fd, err := protoparser.Parse(filename)
		if err != nil {
			return err
		}
		fds = append(fds, fd)
		for _, mt := range fd.GetMessageType() {
			messages["."+fd.GetPackage()+"."+mt.GetName()] = mt.GetField()
			if slices.Contains(mt.GetReservedName(), "update_meta") {
				updateMetaReserved["."+fd.GetPackage()+"."+mt.GetName()] = true
			}
		}
	}

	var errs []error
	for _, fd := range fds {
		for _, serviceDesc := range fd.GetService() {
			for _, opt := range serviceDesc.GetOptions().GetUninterpretedOption() {
				if slices.Contains(retiredOptions, optionName(opt)) {
					errs = append(errs, fmt.Errorf("service %s.%s uses the retired option %s", fd.GetPackage(), serviceDesc.GetName(), optionName(opt)))
				}
			}

			for _, method := range serviceDesc.GetMethod() {
				var (
					methodName  = fmt.Sprintf("/%s.%s/%s", fd.GetPackage(), serviceDesc.GetName(), method.GetName())
					methodOpts  = method.GetOptions().GetUninterpretedOption()
					permissions int
					visibility  = getScopes(methodOpts, []string{
						v1.Visibility_VISIBILITY_PUBLIC.String(),
						v1.Visibility_VISIBILITY_SELF.String(),
					})
					auditing = getScopes(methodOpts, []string{
						v1.Auditing_AUDITING_INCLUDED.String(),
						v1.Auditing_AUDITING_EXCLUDED.String(),
					})
				)

				for _, opt := range methodOpts {
					switch name := optionName(opt); {
					case name == "permission":
						permissions++
					case slices.Contains(retiredOptions, name):
						errs = append(errs, fmt.Errorf("api service method: %q uses the retired option %s", methodName, name))
					}
				}

				// inputFields collects request payload fields including nested messages across files, so wrapped requests are checked too.
				// updateMetaOptOut is set if the request or a nested message reserves update_meta.
				var updateMetaOptOut bool
				inputFields := func() (fields []*descriptorpb.FieldDescriptorProto) {
					// fqn normalizes a type reference to a fully qualified name with a leading dot.
					fqn := func(name string) string {
						if strings.HasPrefix(name, ".") {
							return name
						}
						return "." + fd.GetPackage() + "." + name
					}
					visited := map[string]bool{}
					var walk func(name string)
					walk = func(name string) {
						key := fqn(name)
						if visited[key] {
							return
						}
						visited[key] = true
						if updateMetaReserved[key] {
							updateMetaOptOut = true
						}
						for _, f := range messages[key] {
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
					if strings.Contains(mt.GetName(), "UpdateRequest") && !updateMetaOptOut {
						var (
							hasUpdatedAtField bool
						)
						// Use inputFields (which walks nested messages) so that
						// Validate*UpdateRequest wrappers that embed the real
						// UpdateRequest are accepted as long as the nested message
						// carries the update_meta field.
						// Requests without optimistic locking support opt out by reserving update_meta.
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

				if len(auditing) != 1 {
					errs = append(errs, fmt.Errorf("api service method: %q must have exactly one auditing option", methodName))
				}

				switch {
				case len(visibility) > 1:
					errs = append(errs, fmt.Errorf("api service method: %q can not be public and self at the same time", methodName))
				case len(visibility) == 1 && permissions > 0:
					errs = append(errs, fmt.Errorf("api service method: %q is %s and must not have a permission", methodName, visibility[0]))
				case len(visibility) == 0 && permissions != 1:
					errs = append(errs, fmt.Errorf("api service method: %q is neither public nor self and must have exactly one permission, has %d", methodName, permissions))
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
