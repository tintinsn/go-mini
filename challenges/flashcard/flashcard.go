package flashcard

import (
	"math/rand"
	"slices"
)

func CreateDeck(capacity int) []string {
	deck := make([]string, 0, capacity)
	return deck
}

func AddCard(deck []string, word string) []string {
	if !slices.Contains(deck, word) {
		deck = append(deck, word)
	}
	return deck
}

func RemoveCard(deck []string, word string) []string {
	for i, card := range deck {
		if card == word {
			deck = append(deck[:i], deck[i+1:]...)
		}
	}
	return deck
}

func GetRandomSubset(deck []string, n int) []string {
	var result []string

	for len(result) < n {
		rand := rand.Intn(len(deck))
		if !slices.Contains(result, deck[rand]) {
			result = append(result, deck[rand])
		}
	}
	return result
}
