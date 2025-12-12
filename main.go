package main

import (
	"fmt"

	"github.com/tintinsn/go-mini/challenges/flashcard"
)

func main() {
	// fmt.Println("Hello, World")
	myDeck := flashcard.CreateDeck(10)

	myDeck = flashcard.AddCard(myDeck, "Test1")
	myDeck = flashcard.AddCard(myDeck, "Test2")
	myDeck = flashcard.AddCard(myDeck, "Test3")
	myDeck = flashcard.AddCard(myDeck, "Test4")

	quiz := flashcard.GetRandomSubset(myDeck, 3)
	fmt.Println(quiz)
}
