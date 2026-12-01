package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadViewPreference(t *testing.T) {
	for _, tt := range []struct {
		name, value string
		want        string
	}{
		{"panes", "panes\n", "panes"},
		{"tree", "tree\n", "tree"},
		{"removed list", "list\n", "tree"},
		{"whitespace", " tree\r\n", "tree"},
		{"unknown", "removed-view\n", "tree"},
		{"old ordinal", "1\n", "tree"},
		{"empty", "", "tree"},
		{"malformed", "tree\x00list", "tree"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "last-view")
			if err := os.WriteFile(path, []byte(tt.value), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := ReadView(path); got != tt.want {
				t.Fatalf("mode = %s, want %s", got, tt.want)
			}
		})
	}
	for _, path := range []string{"", t.TempDir(), filepath.Join(t.TempDir(), "missing")} {
		if ReadView(path) != "tree" {
			t.Fatal("missing or unreadable preferences must use the default view")
		}
	}
}
