package main

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/fi-ts/api/go/tests/protoparser"
	sprig "github.com/go-task/slim-sprig/v3"

	_ "embed"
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
	//go:embed permission_matrix.tpl
	permissionMatrixTpl string
	//go:embed ts_permissions.tpl
	tsPermissionsTpl string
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

	perms, err := servicePermissions("../proto", "../roles.yaml")
	if err != nil {
		panic(err)
	}

	err = writeTemplate("../go/permissions/servicepermissions.go", servicePermissionsTpl, perms, sprig.FuncMap())
	if err != nil {
		panic(err)
	}

	fmt.Println("generating typescript permissions")

	err = writeTemplate("../js/permissions.ts", tsPermissionsTpl, tsPermissions(perms), sprig.FuncMap())
	if err != nil {
		panic(err)
	}

	fmt.Println("generating permission matrix")

	err = writeTemplate("../doc/permissions.md", permissionMatrixTpl, permissionMatrix(perms), sprig.FuncMap())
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
