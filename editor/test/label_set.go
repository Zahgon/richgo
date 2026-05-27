package test

import (
	"github.com/kyoh86/richgo/config"
)

type labelSet struct {
	build  string
	start  string
	pass   string
	fail   string
	skip   string
	cover  string
	anonym string
}

var labelSets = map[config.LabelType]labelSet{
	config.LabelTypeLong:  newLabelSet("| ", "BUILD", "START", "PASS", "FAIL", "SKIP", "COVER"),
	config.LabelTypeShort: newLabelSet(" ", "!!", ">", "o", "x", "-", "%"),
	config.LabelTypeNone:  newLabelSet("", "", "", "", "", "", ""),
}

func labels() labelSet { _ = "STUB: not implemented"; return *new(labelSet) }

func maxInt(numbers ...int) int { _ = "STUB: not implemented"; return 0 }

func newLabelSet(suffix, build, start, pass, fail, skip, cover string) labelSet {
	_ = "STUB: not implemented"
	return *new(labelSet)
}

func (s labelSet) Build() string { _ = "STUB: not implemented"; return "" }

func (s labelSet) Start() string { _ = "STUB: not implemented"; return "" }

func (s labelSet) Pass() string { _ = "STUB: not implemented"; return "" }

func (s labelSet) Fail() string { _ = "STUB: not implemented"; return "" }

func (s labelSet) Skip() string { _ = "STUB: not implemented"; return "" }

func (s labelSet) Cover() string { _ = "STUB: not implemented"; return "" }

func (s labelSet) Anonym() string { _ = "STUB: not implemented"; return "" }
