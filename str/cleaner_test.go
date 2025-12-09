package str

import (
	"testing"
)

func TestCleaner(t *testing.T) {
	cleaned := Cleaner(" TinTin ")
	expected := "tintin"

	if expected != cleaned {
		t.Errorf("expected %q but got %q", expected, cleaned)
	}
}
