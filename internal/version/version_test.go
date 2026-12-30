package version

import "testing"

func TestStringReturnsHardcodedVersion(t *testing.T) {
	if got := String(); got != "0.1.0" {
		t.Fatalf("String() = %q, want 0.1.0", got)
	}
}
