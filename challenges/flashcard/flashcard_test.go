package flashcard

import "testing"

func TestFlashcard(t *testing.T) {
	t.Run("create deck", func(t *testing.T) {
		got := CreateDeck(10)
		want := 10

		if cap(got) != want {
			t.Errorf("want %d cap but got %d cap", want, cap(got))
		}
	})
}
