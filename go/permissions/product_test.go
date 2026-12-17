package permissions

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/known/emptypb"

	_ "github.com/fi-ts/api/go/fits/api/mvm/v1"  // registers the mvm service descriptors
	_ "github.com/fi-ts/api/go/fits/api/mvmc/v1" // registers the mvmc service descriptors
	_ "github.com/fi-ts/api/go/fits/api/pcvm/v1" // registers the pcvm service descriptors
	v1 "github.com/fi-ts/api/go/fits/api/v1"
)

// productPackages maps the proto packages of the products to their product.
// Every service in such a package must declare this product, every service
// in fits.api.v1 is a core service and must not declare a product.
var productPackages = map[protoreflect.FullName]v1.Product{
	"fits.api.mvm.v1":  v1.Product_PRODUCT_MVM,
	"fits.api.mvmc.v1": v1.Product_PRODUCT_MVMC,
	"fits.api.pcvm.v1": v1.Product_PRODUCT_PCVM,
	"fits.api.v1":      v1.Product_PRODUCT_UNSPECIFIED,
}

// TestProducts checks, for every service of the api packages, that the
// product service option is declared as the package demands and that the
// generated permissions report the declared product for every method.
// The services are read from the registered descriptors, so a new service is
// covered without changing the test.
func TestProducts(t *testing.T) {
	perms := GetServicePermissions()

	services := 0
	protoregistry.GlobalFiles.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		want, ok := productPackages[fd.Package()]
		if !ok {
			return true
		}

		for i := range fd.Services().Len() {
			sd := fd.Services().Get(i)
			services++

			declared, _ := proto.GetExtension(sd.Options(), v1.E_Product).(v1.Product)
			require.Equal(t, want, declared, "service %s declares the wrong product", sd.FullName())

			for j := range sd.Methods().Len() {
				procedure := "/" + string(sd.FullName()) + "/" + string(sd.Methods().Get(j).Name())

				got, ok := perms.Products[procedure]
				if want == v1.Product_PRODUCT_UNSPECIFIED {
					require.False(t, ok, "core method %s must not have a product, got %s", procedure, got)
					continue
				}
				require.True(t, ok, "method %s is missing its product", procedure)
				require.Equal(t, want, got, "method %s has the wrong product", procedure)
			}
		}
		return true
	})
	require.NotZero(t, services, "no services registered")

	// every generated product belongs to a known method of a product package
	for procedure, product := range perms.Products {
		require.Contains(t, perms.Methods, procedure, "product declared for unknown method")
		require.NotEqual(t, v1.Product_PRODUCT_UNSPECIFIED, product, "method %s lists the core product explicitly", procedure)

		pkg, _, _ := strings.Cut(strings.TrimPrefix(procedure, "/"), "/")
		pkg = pkg[:strings.LastIndex(pkg, ".")]
		require.Equal(t, productPackages[protoreflect.FullName(pkg)], product, "method %s has the wrong product", procedure)
	}

	require.Equal(t, v1.Product_PRODUCT_MVM, perms.Products["/fits.api.mvm.v1.ContactService/List"])
	require.Equal(t, v1.Product_PRODUCT_MVM, perms.Products["/fits.api.mvm.v1.MVMService/Create"])
	require.Equal(t, v1.Product_PRODUCT_PCVM, perms.Products["/fits.api.pcvm.v1.PublicCloudVMService/List"])
	require.NotContains(t, perms.Products, "/fits.api.v1.ProjectService/Get")
}

// TestResourceProducts checks that every resource type of a product service maps to its product
// and that resource types of core services are absent.
func TestResourceProducts(t *testing.T) {
	perms := GetServicePermissions()

	require.Equal(t, ResourceProducts{
		v1.ResourceType_RESOURCE_TYPE_MANAGED_VM:      v1.Product_PRODUCT_MVM,
		v1.ResourceType_RESOURCE_TYPE_PUBLIC_CLOUD_VM: v1.Product_PRODUCT_PCVM,
	}, perms.ResourceProducts)
	require.NotContains(t, perms.ResourceProducts, v1.ResourceType_RESOURCE_TYPE_TENANT_CONFIG)

	// a resource scoped method's product is the product of its resource type
	for procedure, resource := range perms.Resources {
		product, ok := perms.ResourceProducts[resource]
		if !ok {
			require.NotContains(t, perms.Products, procedure, "method %s acts on core resource %s but has a product", procedure, resource)
			continue
		}
		require.Equal(t, product, perms.Products[procedure], "method %s acts on %s of another product", procedure, resource)
	}
}

// TestGetProduct checks that GetProduct resolves the product from the procedure of a real connect request.
func TestGetProduct(t *testing.T) {
	tests := []struct {
		name      string
		procedure string
		want      v1.Product
	}{
		{name: "mvm resource service", procedure: "/fits.api.mvm.v1.MVMService/Get", want: v1.Product_PRODUCT_MVM},
		{name: "mvm lookup service", procedure: "/fits.api.mvm.v1.OSService/List", want: v1.Product_PRODUCT_MVM},
		{name: "pcvm service", procedure: "/fits.api.pcvm.v1.PublicCloudVMService/Create", want: v1.Product_PRODUCT_PCVM},
		{name: "mvmc service", procedure: "/fits.api.mvmc.v1.MVMCService/List", want: v1.Product_PRODUCT_MVMC},
		{name: "core service", procedure: "/fits.api.v1.ProjectService/Get", want: v1.Product_PRODUCT_UNSPECIFIED},
		{name: "unknown method", procedure: "/fits.api.v1.UnknownService/Get", want: v1.Product_PRODUCT_UNSPECIFIED},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, productOf(t, tt.procedure))
		})
	}
}

// productOf serves procedure in-process and returns the product
// GetProduct reports for the request the handler receives.
func productOf(t *testing.T, procedure string) v1.Product {
	t.Helper()

	var got v1.Product
	mux := http.NewServeMux()
	mux.Handle(procedure, connect.NewUnaryHandler(procedure,
		func(_ context.Context, req *connect.Request[emptypb.Empty]) (*connect.Response[emptypb.Empty], error) {
			got = GetProduct(req)
			return connect.NewResponse(&emptypb.Empty{}), nil
		},
	))
	server := httptest.NewServer(mux)
	defer server.Close()

	client := connect.NewClient[emptypb.Empty, emptypb.Empty](server.Client(), server.URL+procedure)
	_, err := client.CallUnary(context.Background(), connect.NewRequest(&emptypb.Empty{}))
	require.NoError(t, err)

	return got
}
