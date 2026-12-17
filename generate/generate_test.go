package main

import (
	"testing"

	v1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/fi-ts/api/go/permissions"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/descriptorpb"
)

func serviceWithOptions(opts ...[2]string) *descriptorpb.ServiceDescriptorProto {
	var uninterpreted []*descriptorpb.UninterpretedOption
	for _, o := range opts {
		uninterpreted = append(uninterpreted, &descriptorpb.UninterpretedOption{
			Name: []*descriptorpb.UninterpretedOption_NamePart{
				{NamePart: new(o[0]), IsExtension: new(true)},
			},
			IdentifierValue: new(o[1]),
		})
	}
	return &descriptorpb.ServiceDescriptorProto{
		Name:    new("TestService"),
		Options: &descriptorpb.ServiceOptions{UninterpretedOption: uninterpreted},
	}
}

func Test_serviceOptions(t *testing.T) {
	tests := []struct {
		name         string
		service      *descriptorpb.ServiceDescriptorProto
		wantResource v1.ResourceType
		wantProduct  v1.Product
		wantErr      string
	}{
		{
			name:    "core service without options",
			service: serviceWithOptions(),
		},
		{
			name:         "resource type and product fully qualified",
			service:      serviceWithOptions([2]string{"fits.api.v1.resource_type", "RESOURCE_TYPE_MANAGED_VM"}, [2]string{"fits.api.v1.product", "PRODUCT_MVM"}),
			wantResource: v1.ResourceType_RESOURCE_TYPE_MANAGED_VM,
			wantProduct:  v1.Product_PRODUCT_MVM,
		},
		{
			name:         "options within the package",
			service:      serviceWithOptions([2]string{"resource_type", "RESOURCE_TYPE_TENANT_CONFIG"}),
			wantResource: v1.ResourceType_RESOURCE_TYPE_TENANT_CONFIG,
		},
		{
			name:        "product only",
			service:     serviceWithOptions([2]string{"fits.api.v1.product", "PRODUCT_PCVM"}),
			wantProduct: v1.Product_PRODUCT_PCVM,
		},
		{
			name:    "unknown product",
			service: serviceWithOptions([2]string{"fits.api.v1.product", "PRODUCT_FOO"}),
			wantErr: "unknown product value detected:PRODUCT_FOO",
		},
		{
			name:    "product value on resource type",
			service: serviceWithOptions([2]string{"fits.api.v1.resource_type", "PRODUCT_MVM"}),
			wantErr: "unknown resource_type value detected:PRODUCT_MVM",
		},
		{
			name:    "unknown option",
			service: serviceWithOptions([2]string{"fits.api.v1.foo", "BAR"}),
			wantErr: "unknown service option detected:fits.api.v1.foo",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resource, product, err := serviceOptions(tt.service)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.wantResource, resource)
			require.Equal(t, tt.wantProduct, product)
		})
	}
}

func Test_addResourceProduct(t *testing.T) {
	var (
		mvm     = v1.ResourceType_RESOURCE_TYPE_MANAGED_VM
		tcnf    = v1.ResourceType_RESOURCE_TYPE_TENANT_CONFIG
		mvmProd = v1.Product_PRODUCT_MVM
	)

	rp := permissions.ResourceProducts{}
	require.NoError(t, addResourceProduct(rp, v1.ResourceType_RESOURCE_TYPE_UNSPECIFIED, mvmProd), "services without resource type are ignored")
	require.Empty(t, rp)

	require.NoError(t, addResourceProduct(rp, mvm, mvmProd))
	require.NoError(t, addResourceProduct(rp, mvm, mvmProd), "several services of a product may act on the same resource type")
	require.EqualError(t, addResourceProduct(rp, mvm, v1.Product_PRODUCT_PCVM),
		"resource type RESOURCE_TYPE_MANAGED_VM belongs to product PRODUCT_MVM and PRODUCT_PCVM, a resource type must belong to exactly one product")

	require.NoError(t, addResourceProduct(rp, tcnf, v1.Product_PRODUCT_UNSPECIFIED))
	require.Error(t, addResourceProduct(rp, tcnf, mvmProd), "a core resource type must not be used by a product service")
}

// Test_servicePermissions_products runs the generator on the real protos.
func Test_servicePermissions_products(t *testing.T) {
	sp, err := servicePermissions("../proto")
	require.NoError(t, err)

	require.Equal(t, v1.Product_PRODUCT_MVM, sp.Products["/fits.api.mvm.v1.ContactService/List"])
	require.Equal(t, v1.Product_PRODUCT_PCVM, sp.Products["/fits.api.pcvm.v1.PublicCloudVMService/Delete"])
	require.NotContains(t, sp.Products, "/fits.api.v1.ProjectService/Delete")
	require.Equal(t, permissions.ResourceProducts{
		v1.ResourceType_RESOURCE_TYPE_MANAGED_VM:      v1.Product_PRODUCT_MVM,
		v1.ResourceType_RESOURCE_TYPE_PUBLIC_CLOUD_VM: v1.Product_PRODUCT_PCVM,
	}, sp.ResourceProducts)
}

// Test_permissionMatrix checks the generated permission matrix on the real protos.
func Test_permissionMatrix(t *testing.T) {
	sp, err := servicePermissions("../proto")
	require.NoError(t, err)

	matrix := permissionMatrix(sp)

	var names []string
	rows := map[string]permissionMatrixRow{}
	total := 0
	for _, p := range matrix {
		names = append(names, p.Name)
		for _, r := range p.Rows {
			rows["/"+r.Service+"/"+r.Method] = r
			total++
		}
	}

	require.Equal(t, []string{"core", "mvm", "pcvm", "mvmc"}, names, "core first, then the products in enum order")
	require.Equal(t, len(sp.Methods), total, "every method is listed exactly once")
	require.Equal(t, "core", matrix[0].Name)
	require.Equal(t, "fco", matrix[0].Prefix)
	require.Equal(t, "mvm", matrix[1].Prefix)

	require.Equal(t, permissionMatrixRow{
		Service: "fits.api.mvm.v1.MVMService", Method: "Delete", Scope: "resource", Admin: true, Resource: "MANAGED_VM",
	}, rows["/fits.api.mvm.v1.MVMService/Delete"])
	require.Equal(t, permissionMatrixRow{
		Service: "fits.api.mvm.v1.ContactService", Method: "List", Scope: "tenant", Admin: true, Editor: true, Viewer: true, Guest: true,
	}, rows["/fits.api.mvm.v1.ContactService/List"])
	require.Equal(t, "ON_BEHALF", rows["/fits.api.mvm.v1.OnBehalfMVMService/Create"].Context)
	require.Equal(t, "self", rows["/fits.api.v1.MethodService/TokenScopedList"].Scope)
	require.Equal(t, "public", rows["/fits.api.v1.MethodService/List"].Scope)
}
