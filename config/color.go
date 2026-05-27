package config

import (
	"errors"
	"regexp"

	"github.com/morikuni/aec"
)

// Color is the color in the ANSI for configuration
type Color struct {
	Type ColorType

	Value8 uint8

	ValueR uint8
	ValueG uint8
	ValueB uint8

	Name ColorName
}

// MarshalYAML implements Marshaler
func (c Color) MarshalYAML() (interface{}, error) { _ = "STUB: not implemented"; return nil, nil }

// MarshalJSON implements Marshaler
func (c Color) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// UnmarshalYAML implements Unmarshaler
func (c *Color) UnmarshalYAML(unmarshal func(interface{}) error) error {
	_ = "STUB: not implemented"
	return nil
}

var errInvalidFormat = errors.New("invalid format")

var reg8Bit = regexp.MustCompile(`(?mi)^(\d{1,3})$`)

func (c *Color) unmarshalAs8Bit(str string) error { _ = "STUB: not implemented"; return nil }

var reg8BitHex = regexp.MustCompile(`(?mi)^(0[xX][[:xdigit:]]{1,2})$`)

func (c *Color) unmarshalAs8BitHex(str string) error { _ = "STUB: not implemented"; return nil }

var regRGB = regexp.MustCompile(`(?mi)^#([[:xdigit:]]{2})([[:xdigit:]]{2})([[:xdigit:]]{2})$`)

func (c *Color) unmarshalAs24BitRGB(str string) error { _ = "STUB: not implemented"; return nil }

var regRGBFunc = regexp.MustCompile(`(?mi)^rgb\((0x[[:xdigit:]]{2}|\d{1,3}), *(0x[[:xdigit:]]{2}|\d{1,3}), *(0x[[:xdigit:]]{2}|\d{1,3})\)$`)

func (c *Color) unmarshalAsRGBFunc(str string) error { _ = "STUB: not implemented"; return nil }

// UnmarshalJSON implements Unmarshaler
func (c *Color) UnmarshalJSON(raw []byte) error { _ = "STUB: not implemented"; return nil }

func (c *Color) unmarshal(str string, unquote bool) error { _ = "STUB: not implemented"; return nil }

func atoi(s string) (uint8, error) { _ = "STUB: not implemented"; return 0, nil }

func atoiCore(s string) (uint64, error) { _ = "STUB: not implemented"; return 0, nil }

var backColors = map[ColorName]aec.ANSI{
	Black:        aec.BlackB,
	Red:          aec.RedB,
	Green:        aec.GreenB,
	Yellow:       aec.YellowB,
	Blue:         aec.BlueB,
	Magenta:      aec.MagentaB,
	Cyan:         aec.CyanB,
	White:        aec.WhiteB,
	LightBlack:   aec.LightBlackB,
	LightRed:     aec.LightRedB,
	LightGreen:   aec.LightGreenB,
	LightYellow:  aec.LightYellowB,
	LightBlue:    aec.LightBlueB,
	LightMagenta: aec.LightMagentaB,
	LightCyan:    aec.LightCyanB,
	LightWhite:   aec.LightWhiteB,
}

var emptyColor aec.ANSI

func init() {
	emptyColor = aec.EmptyBuilder.ANSI
}

// B gets background ANSI color
func (c *Color) B() aec.ANSI { _ = "STUB: not implemented"; return *new(aec.ANSI) }

var frontColors = map[ColorName]aec.ANSI{
	Black:        aec.BlackF,
	Red:          aec.RedF,
	Green:        aec.GreenF,
	Yellow:       aec.YellowF,
	Blue:         aec.BlueF,
	Magenta:      aec.MagentaF,
	Cyan:         aec.CyanF,
	White:        aec.WhiteF,
	LightBlack:   aec.LightBlackF,
	LightRed:     aec.LightRedF,
	LightGreen:   aec.LightGreenF,
	LightYellow:  aec.LightYellowF,
	LightBlue:    aec.LightBlueF,
	LightMagenta: aec.LightMagentaF,
	LightCyan:    aec.LightCyanF,
	LightWhite:   aec.LightWhiteF,
}

// F gets foreground ANSI color
func (c *Color) F() aec.ANSI { _ = "STUB: not implemented"; return *new(aec.ANSI) }
