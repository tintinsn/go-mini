package flashcard

import "slices"

func CreateDeck(capacity int) []string {
	deck := make([]string, 0,capacity)
	return deck
}

func AddCard(deck []string, word string) []string {
	if !slices.Contains(deck, word) {
		deck = append(deck, word)
	}
	return deck
}
