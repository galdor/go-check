package check

import (
	"reflect"

	"github.com/google/go-cmp/cmp"
)

func isInteger(v any) bool {
	rv := reflect.ValueOf(v)
	return rv.IsValid() && (rv.CanInt() || rv.CanUint())
}

func integersEqual(v1, v2 any) bool {
	rv1 := reflect.ValueOf(v1)
	rv2 := reflect.ValueOf(v2)

	switch {
	case rv1.CanInt() && rv2.CanInt():
		return rv1.Int() == rv2.Int()
	case rv1.CanUint() && rv2.CanUint():
		return rv1.Uint() == rv2.Uint()
	}

	if rv1.CanInt() {
		rv1, rv2 = rv2, rv1
	}

	return rv2.Int() >= 0 && uint64(rv2.Int()) == rv1.Uint()
}

var IntegerEqualityFilter = cmp.FilterValues(
	func(v1, v2 any) bool {
		return isInteger(v1) && isInteger(v2)
	},
	cmp.Comparer(integersEqual),
)
