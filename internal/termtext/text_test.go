package termtext

import (
	"testing"
	"unicode/utf8"
)

func TestDisplayReplacesControlCharacters(t *testing.T) {
	if got := Display("bad\x1b[31m\nname"); got != "bad\ufffd[31m\ufffdname" {
		t.Fatalf("unexpected printable text: %q", got)
	}
}

func TestTruncateUnicode(t *testing.T) {
	for _, tt := range []struct {
		input string
		width int
		want  string
	}{
		{"abcdef", 3, "abc"}, {"\u0420\u0443\u0441\u0441\u043a\u0438\u0439", 5, "\u0420\u0443"},
		{"a\u754cb", 3, "a\u754c"}, {"x\U0001f642y", 3, "x\U0001f642"},
		{"\u256d\u2500\u256e", 3, "\u256d\u2500\u256e"}, {"\u2190 ..", 4, "\u2190 .."},
		{"anything", 0, ""},
	} {
		if got := Truncate(tt.input, tt.width); got != tt.want || !utf8.ValidString(got) {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.width, got, tt.want)
		}
	}
}

func TestTailKeepsCurrentDirectory(t *testing.T) {
	for _, tt := range []struct {
		name, path, want string
		width            int
	}{
		{"fits", "/tmp/project", "/tmp/project", 20},
		{"deep path", "/very/long/parent/project", ".../project", 11},
		{"wide name", "/parent/\u754c\u754c", "...\u754c\u754c", 7},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := Tail(tt.path, tt.width); got != tt.want {
				t.Fatalf("tail = %q, want %q", got, tt.want)
			}
		})
	}
}
