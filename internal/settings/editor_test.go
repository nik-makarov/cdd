package settings

import (
	"reflect"
	"testing"
)

func TestParseEditorCommand(t *testing.T) {
	for _, tt := range []struct {
		command string
		want    [][]string
	}{
		{"", nil},
		{" \t ", nil},
		{"zed --new||code --new-window", [][]string{{"zed", "--new"}, {"code", "--new-window"}}},
		{`'/opt/My Editor/code' --profile "Work Space" ''`, [][]string{{"/opt/My Editor/code", "--profile", "Work Space", ""}}},
		{`custom\ editor --flag='literal $() || ; *'`, [][]string{{"custom editor", "--flag=literal $() || ; *"}}},
		{`editor "a\"b" 'a\b'`, [][]string{{"editor", "a\"b", `a\b`}}},
	} {
		got, err := parseEditorCommand(tt.command)
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("%q: got=%q, want=%q, error=%v", tt.command, got, tt.want, err)
		}
	}
	for _, command := range []string{"zed ||", "|| code", "zed || || code", "''", "zed || ''", `zed "`, `zed \`, "zed | code", "zed && code", "zed; code", "zed > file", "zed $(code)", "zed `code`", "zed\ncode", "\n", "zed\x00"} {
		if _, err := parseEditorCommand(command); err == nil {
			t.Fatalf("accepted invalid command %q", command)
		}
	}
}
