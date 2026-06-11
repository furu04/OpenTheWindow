package service

import "image/color"

var (
	ThemeSurface       = hexColor("#11131A")
	ThemeSurfaceAlt    = hexColor("#1B1E29")
	ThemeSurfaceRaised = hexColor("#23273A")
	ThemePrimary       = hexColor("#6D5EF8")
	ThemePrimarySoft   = hexColor("#A99DFF")
	ThemeAccent        = hexColor("#22D3B5")
	ThemeWarning       = hexColor("#FB923C")
	ThemeDanger        = hexColor("#F87171")
	ThemeTextPrimary   = hexColor("#F5F6FA")
	ThemeTextSecondary = hexColor("#9CA3AF")
)

func hexColor(hex string) color.RGBA {
	var r, g, b uint8
	if len(hex) == 7 {
		r = hexByte(hex[1:3])
		g = hexByte(hex[3:5])
		b = hexByte(hex[5:7])
	}
	return color.RGBA{R: r, G: g, B: b, A: 255}
}

func hexByte(s string) uint8 {
	hi := hexNibble(s[0])
	lo := hexNibble(s[1])
	return hi<<4 | lo
}

func hexNibble(c byte) uint8 {
	switch {
	case c >= '0' && c <= '9':
		return uint8(c - '0')
	case c >= 'a' && c <= 'f':
		return uint8(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return uint8(c-'A') + 10
	default:
		return 0
	}
}
