package test

import (
	"regexp"

	"github.com/kyoh86/richgo/config"
	"github.com/kyoh86/richgo/editor"
)

// New will format lines as `go test` output
func New() editor.Editor { _ = "STUB: not implemented"; return *new(editor.Editor) }

// test through output raw.
type test struct {
	prevLineStyle *config.Style
	additional    []editor.RegexRepl
}

const noTestPattern = `[ \t]+\[(?:no test files|no tests to run)\]`

var (
	runhead    = regexp.MustCompile(`(?m)^=== RUN   Test.*`)
	passtail   = regexp.MustCompile(`(?m)^([ \t]*)--- PASS: Test.*`)
	skiptail   = regexp.MustCompile(`(?m)^([ \t]*)--- SKIP: Test.*`)
	failtail   = regexp.MustCompile(`(?m)^([ \t]*)--- FAIL: Test.*`)
	passlonely = regexp.MustCompile(`(?m)^PASS[ \t]*$`)
	faillonely = regexp.MustCompile(`(?m)^FAIL[ \t]*$`)

	okPath     = regexp.MustCompile(`(?m)^ok[ \t]+([^ \t]+)[ \t]*(?:[\d\.]+\w+|\(cached\))?[ \t]*(?:[ \t]+(coverage:[ \t]+\d+\.\d+% of statements)[ \t]*)?(?:` + noTestPattern + `)?$`)
	failPath   = regexp.MustCompile(`(?m)^FAIL[ \t]+[^ \t]+[ \t]+(?:[\d\.]+\w+|\[build failed\])$`)
	notestPath = regexp.MustCompile(`(?m)^\?[ \t]+[^ \t]+` + noTestPattern + `$`)

	coverage = regexp.MustCompile(`(?m)^coverage: ((\d+)\.\d)+% of statements?$`)

	filename   = regexp.MustCompile(`(?m)([^\s:]+\.go)((?::\d+){1,2})`)
	emptyline  = regexp.MustCompile(`(?m)^[ \t]*\r?\n`)
	importpath = regexp.MustCompile(`(?m)^# ([^ ]+)(?: \[[^ \[\]]+\])?$`)

	any = regexp.MustCompile(`.*`)
)

func (e *test) Edit(line string) (string, error) { _ = "STUB: not implemented"; return "", nil }
