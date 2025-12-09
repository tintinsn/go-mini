package str

import "strings"

// Cleaner returns the username lowercase and trimmed
func Cleaner(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}
