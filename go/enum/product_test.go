package enum

import (
	"testing"

	apiv1 "github.com/fi-ts/api/go/fits/api/v1"
	"github.com/stretchr/testify/require"
)

func TestProductFromString(t *testing.T) {
	tests := []struct {
		in     string
		want   apiv1.Product
		wantOk bool
	}{
		{in: "mvm", want: apiv1.Product_PRODUCT_MVM, wantOk: true},
		{in: "pcvm", want: apiv1.Product_PRODUCT_PCVM, wantOk: true},
		{in: "mvmc", want: apiv1.Product_PRODUCT_MVMC, wantOk: true},
		// the core platform has no string value, the caller maps its prefix
		{in: "fco", want: apiv1.Product_PRODUCT_UNSPECIFIED},
		{in: "foo", want: apiv1.Product_PRODUCT_UNSPECIFIED},
		{in: "MVM", want: apiv1.Product_PRODUCT_UNSPECIFIED},
		{in: "PRODUCT_MVM", want: apiv1.Product_PRODUCT_UNSPECIFIED},
		{in: "", want: apiv1.Product_PRODUCT_UNSPECIFIED},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, ok := ProductFromString(tt.in)
			require.Equal(t, tt.wantOk, ok)
			require.Equal(t, tt.want, got)
		})
	}
}

// TestProductStringValues ensures every product except the core platform has a group prefix,
// and the prefix round-trips, so a new product cannot be added without one.
func TestProductStringValues(t *testing.T) {
	for number, name := range apiv1.Product_name {
		product := apiv1.Product(number)
		if product == apiv1.Product_PRODUCT_UNSPECIFIED {
			_, err := GetStringValue(product)
			require.Error(t, err, "the core product must not have a string value")
			continue
		}

		s, err := GetStringValue(product)
		require.NoError(t, err, "product %s has no enum_string_value", name)

		got, ok := ProductFromString(*s)
		require.True(t, ok)
		require.Equal(t, product, got)
	}
}
