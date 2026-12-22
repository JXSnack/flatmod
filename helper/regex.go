package helper

import (
	"regexp"
	"strings"
)

var ReValidId = regexp.MustCompile(`[^a-zA-Z0-9_]`)

var snakeCase = regexp.MustCompile(`([A-Z]+)([A-Z][a-z])|([a-z0-9])([A-Z])`)

// ToSnakeCase turns any string into snake case
func ToSnakeCase(s string) string {
	s = snakeCase.ReplaceAllString(s, `${1}${3}_${2}${4}`)
	return strings.ToLower(s)
}
