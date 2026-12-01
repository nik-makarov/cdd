// Package termtext prepares text and styles for terminal output.
package termtext

import (
	"strings"
	"unicode"
)

// Styles holds ANSI sequences for UI elements. Its zero value produces plain text.
type Styles struct {
	Muted, Strong, Accent, Directory, File, Link, Failure, Selected, Origin string
}

// Palette uses the terminal's own colors so light and dark themes keep their contrast.
// NO_COLOR suppresses colors, while emphasis and reverse selection remain useful.
func Palette(tty bool, terminal, noColor string) Styles {
	if !tty || terminal == "dumb" {
		return Styles{}
	}
	s := Styles{Muted: "\x1b[2m", Strong: "\x1b[1m", Selected: "\x1b[7m"}
	s.File = s.Muted
	s.Accent, s.Failure = s.Strong, s.Strong
	s.Origin = s.Muted
	if noColor == "" {
		s.Accent, s.Failure = "\x1b[1;36m", "\x1b[1;31m"
		s.Directory = "\x1b[36m"
		s.Link = "\x1b[35m"
	}
	return s
}

// UI arrows and box drawing use one cell. Reserve two for other non-ASCII runes
// to avoid wrapping filenames without a Unicode-width dependency. Combining
// marks and emoji sequences can leave unused space, but stay valid UTF-8.
func runeWidth(r rune) int {
	switch r {
	case '←', '→', '↑', '↓', '│', '─', '╭', '╮', '╰', '╯', '├', '└', '▸', '▾':
		return 1
	}
	if r > 127 {
		return 2
	}
	return 1
}

// Width estimates the terminal cells occupied by printable text.
func Width(s string) int {
	width := 0
	for _, r := range s {
		width += runeWidth(r)
	}
	return width
}

// Truncate returns the longest prefix that fits the given cell width.
func Truncate(s string, width int) string {
	cells := 0
	for i, r := range s {
		cost := runeWidth(r)
		if cells+cost > width {
			return s[:i]
		}
		cells += cost
	}
	return s
}

// Tail keeps the end of a clipped path visible when an ellipsis fits.
func Tail(s string, width int) string {
	if Width(s) <= width {
		return s
	}
	if width < 4 {
		return Truncate(s, width)
	}
	runes := []rune(s)
	start, cells := len(runes), 0
	for start > 0 {
		cost := runeWidth(runes[start-1])
		if cells+cost > width-3 {
			break
		}
		cells += cost
		start--
	}
	return "..." + string(runes[start:])
}

// Display replaces non-printable characters before writing untrusted text to a terminal.
func Display(s string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return '�'
		}
		return r
	}, s)
}
