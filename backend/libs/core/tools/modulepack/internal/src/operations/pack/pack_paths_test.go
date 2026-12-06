package pack

import "testing"

func TestValidateConflictingPaths(t *testing.T) {
	if err := validateConflictingPaths([]string{"A.go", "a.go"}); err == nil {
		t.Fatal("case-colliding paths were accepted")
	}
	if err := validateConflictingPaths([]string{"A.go", "B.go"}); err != nil {
		t.Fatalf("distinct paths rejected: %v", err)
	}
}
