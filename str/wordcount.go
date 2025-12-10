package str

import "strings"

// CountWord return total word in sentence
func CountWord(sentence string) int {
	words := strings.Fields(sentence)
	return len(words)
}
