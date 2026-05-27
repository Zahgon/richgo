package config

// LabelType is the type of line-labels
type LabelType string

const (
	// LabelTypeNone suppress line-labels
	LabelTypeNone = LabelType("none")
	// LabelTypeShort prints single-character line-label
	LabelTypeShort = LabelType("short")
	// LabelTypeLong prints text line-label
	LabelTypeLong = LabelType("long")
)

func (l LabelType) String() string {
	_ = "STUB: not implemented"

	// MarshalJSON implements Marshaler
	return ""
}

func (l LabelType) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// UnmarshalJSON implements Unmarshaler
func (l *LabelType) UnmarshalJSON(raw []byte) error { _ = "STUB: not implemented"; return nil }

// LabelTypes defines the possible values of LabelType
func LabelTypes() []LabelType { _ = "STUB: not implemented"; return nil }
