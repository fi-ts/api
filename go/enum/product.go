package enum

import (
	apiv1 "github.com/fi-ts/api/go/fits/api/v1"
)

// ProductFromString returns the product whose enum_string_value equals s, e.g. "mvm" for PRODUCT_MVM.
// The string is the application prefix of the product in realm role groups.
//
// The core platform (PRODUCT_UNSPECIFIED) has no string value and is never returned, ok is false then.
// The caller decides which prefix denotes the core platform (e.g. "fco").
func ProductFromString(s string) (apiv1.Product, bool) {
	if s == "" {
		return apiv1.Product_PRODUCT_UNSPECIFIED, false
	}

	product, err := GetEnum[apiv1.Product](s)
	if err != nil || product == apiv1.Product_PRODUCT_UNSPECIFIED {
		return apiv1.Product_PRODUCT_UNSPECIFIED, false
	}

	return product, true
}
