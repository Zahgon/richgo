package editor

import "regexp"

// RegexRepl : replacer
type RegexRepl struct {
	Exp  *regexp.Regexp
	Repl string
	Func func(string) string
}

// Replaces string with
func Replaces(str string, rs ...RegexRepl) string { _ = "STUB: not implemented"; return "" }
