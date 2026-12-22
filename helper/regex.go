package helper

import "regexp"

var ReValidId = regexp.MustCompile(`[^a-zA-Z0-9_]`)
var Capitals = regexp.MustCompile(`([A-Z])`)
