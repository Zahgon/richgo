package editor

// Parrot will not change input
func Parrot() Editor {
	_ = "STUB: not implemented"

	// parrot through output raw.
	return *new(Editor)
}

type parrot struct{}

func (e *parrot) Edit(line string) (string, error) { _ = "STUB: not implemented"; return "", nil }
