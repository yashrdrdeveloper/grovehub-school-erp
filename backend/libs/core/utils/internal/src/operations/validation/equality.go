package validation

// IsEqual compares values using Go's native equality semantics.
func IsEqual[T comparable](left, right T) bool {
	return left == right
}

// IsNotEqual is the inverse of IsEqual.
func IsNotEqual[T comparable](left, right T) bool {
	return !IsEqual(left, right)
}
