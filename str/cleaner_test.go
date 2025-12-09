package str

import (
	"fmt"
	"testing"
)

func TestCleaner(t *testing.T) {
	cleaned := Cleaner(" TinTin ")
	expected := "tintin"

	if expected != cleaned {
		t.Errorf("expected %q but got %q", expected, cleaned)
	}
}

func ExampleCleaner() {
	cleaned := Cleaner(" developer ")
	fmt.Println(cleaned)
	// Output: developer
}
