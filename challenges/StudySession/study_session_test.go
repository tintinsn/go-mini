package main

import "testing"

func TestStudySession(t *testing.T) {
	accuracy := StudySession{"Reading", 45, 32, 40}
	got := accuracy.Accuracy()
	want := 80.00

	if got != want {
		t.Errorf("got %.2f but want %.2f", got, want)
	}
}
