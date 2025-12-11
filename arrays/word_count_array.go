package main

// CountWordOccurences take list of word and return amount of target word in list
func CountWordOccurrences(words []string, target string) int {
	count := 0

	for _, word := range words {
		if target == word {
			count++
		}
	}
	return count
}
