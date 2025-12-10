package str

import "testing"

func TestCountWord(t *testing.T) {
	total := CountWord(" one two three ")
	expected := 3

	if total != expected {
		t.Errorf("expected %d but got %d", expected, total)
	}
}
