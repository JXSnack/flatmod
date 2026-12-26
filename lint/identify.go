package lint

import "strings"

// IsEmptyOrComment checks if a string is empty or a valid Java comment
func IsEmptyOrComment(text string) bool {
	text = strings.TrimSpace(text)

	if text == "" {
		return true
	}

	if strings.HasPrefix(text, "//") {
		return true
	}

	if strings.HasPrefix(text, "/*") {
		return true
	}

	return false
}
