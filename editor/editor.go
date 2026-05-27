package editor

import (
	"io"
)

// Editor is the line-processor interface
type Editor interface {
	Edit(line string) (string, error)
}

// Stream build io.WriteCloser that process lines with editor and write to base io.Writer
func Stream(base io.Writer, editor ...Editor) io.WriteCloser {
	_ = "STUB: not implemented"
	return *new(io.WriteCloser)
}

type stream struct {
	editors []Editor
	base    io.Writer
	buffer  []byte
}

func (s *stream) writeLines(lines [][]byte) error { _ = "STUB: not implemented"; return nil }

func (s *stream) Write(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (s *stream) Close() error { _ = "STUB: not implemented"; return nil }
