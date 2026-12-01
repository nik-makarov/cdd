package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestRecentPlacesOrderLimitAndLiteralPaths(t *testing.T) {
	file := filepath.Join(t.TempDir(), "cdd", "recent-dirs")
	want := make([]string, 0, recentLimit+1)
	for i := range recentLimit + 1 {
		path := fmt.Sprintf("/projects/%02d", i)
		if err := RecordRecent(file, path); err != nil {
			t.Fatal(err)
		}
		want = append(want, path)
	}
	slices.Reverse(want)
	want = want[:recentLimit]
	assertPlaces := func() {
		t.Helper()
		got, err := ReadRecent(file)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("recent places: %q, want %q (%v)", got, want, err)
		}
	}
	assertPlaces()
	revisit := want[20]
	if err := RecordRecent(file, revisit+"/."); err != nil {
		t.Fatal(err)
	}
	want = append([]string{revisit}, slices.Delete(want, 20, 21)...)
	assertPlaces()
	literal := "/projects/'$()\n\u754c\xff"
	if err := RecordRecent(file, literal); err != nil {
		t.Fatal(err)
	}
	want = append([]string{literal}, want[:recentLimit-1]...)
	assertPlaces()
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("expected a private history file: %v, %v", info, err)
	}
}

func TestConcurrentRecentSelections(t *testing.T) {
	file := filepath.Join(t.TempDir(), "recent-dirs")
	const sessions = 12
	done := make(chan error, sessions)
	for i := range sessions {
		go func() { done <- RecordRecent(file, fmt.Sprintf("/projects/%d", i)) }()
	}
	for range sessions {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	got, err := ReadRecent(file)
	if err != nil || len(got) != sessions {
		t.Fatalf("lost a concurrent selection: %q, %v", got, err)
	}
}
