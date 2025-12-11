package main

import "testing"

func TestCountWordOccurrences(t *testing.T) {
	t.Run("with list of words", func(t *testing.T) {
		got := CountWordOccurrences([]string{"the", "impact", "of", "technology", "on", "the", "environment", "is", "the", "main", "topic"}, "the")
		want := 3

		if got != want {
			t.Errorf("want %d but got %d", want, got)
		}
	})

	t.Run("with no word match", func(t *testing.T) {
		got := CountWordOccurrences([]string{"hello", "world"}, "the")
		want := 0

		if got != want {
			t.Errorf("want %d but got %d", want, got)
		}
	})

	t.Run("with empty slice", func(t *testing.T) {
		got := CountWordOccurrences([]string{}, "the")
		want := 0

		if got != want {
			t.Errorf("want %d but got %d", want, got)
		}
	})
}
