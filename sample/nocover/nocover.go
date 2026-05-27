//go:build sample
// +build sample

package nocover

// Nocover will not be covered
func Nocover() string { _ = "STUB: not implemented"; return "" }
