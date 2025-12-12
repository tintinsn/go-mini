package flashcard

import (
	"slices"
	"testing"
)

func TestFlashcard(t *testing.T) {
	t.Run("create deck", func(t *testing.T) {
		got := CreateDeck(10)
		want := 10

		if cap(got) != want {
			t.Errorf("want %d cap but got %d cap", want, cap(got))
		}
	})

	t.Run("Add card to deck", func(t *testing.T) {
		got := AddCard([]string{}, "eloquent")
		want := []string{"eloquent"}

		if !slices.Equal(got, want) {
			t.Errorf("want %v but got %v", want, got)
		}
	})

	t.Run("Duplicate check", func(t *testing.T) {
		got := AddCard([]string{"eloquent"}, "eloquent")
		want := []string{"eloquent"}

		if !slices.Equal(got, want) {
			t.Errorf("want %v but got %v", want, got)
		}
	})

	t.Run("Delete card", func(t *testing.T) {
		got := RemoveCard([]string{"pragmatic", "meticulous"}, "eloquent")
		want := []string{"pragmatic", "meticulous"}

		if !slices.Equal(got, want) {
			t.Errorf("want %v but got %v", want, got)
		}
	})

	t.Run("Random card for quiz", func(t *testing.T) {
		got := GetRandomSubset([]string{"eloquent", "pragmatic", "meticulous"}, 2)
		want := []string{"pragmatic", "meticulous"}

		if !slices.Equal(got, want) {
			t.Errorf("want %v but got %v", want, got)
		}
	})
}
