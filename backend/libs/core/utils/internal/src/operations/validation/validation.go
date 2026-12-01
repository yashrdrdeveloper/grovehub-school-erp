package validation

import "reflect"

// IsNull detects nil interfaces and typed nil values without treating zero
// numbers, false or empty non-nil collections as null.
func IsNull(value any) bool {
	if value == nil {
		return true
	}

	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return v.IsNil()
	default:
		return false
	}
}

// IsEmpty detects nil or zero-length strings and collections. It never trims
// strings or interprets numeric zero and false as empty.
func IsEmpty(value any) bool {
	if IsNull(value) {
		return true
	}

	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String, reflect.Array, reflect.Slice, reflect.Map, reflect.Chan:
		return v.Len() == 0
	default:
		return false
	}
}
