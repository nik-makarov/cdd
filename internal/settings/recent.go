package settings

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/sys/unix"
)

const recentLimit = 50

// ReadRecent returns distinct absolute paths in most-recent-first order.
func ReadRecent(path string) ([]string, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var places []string
	// NUL is the only byte that cannot occur in a Unix path.
	for dir := range strings.SplitSeq(string(data), "\x00") {
		if filepath.IsAbs(dir) {
			dir = filepath.Clean(dir)
			if !slices.Contains(places, dir) {
				places = append(places, dir)
				if len(places) == recentLimit {
					break
				}
			}
		}
	}
	return places, nil
}

// RecordRecent merges a selection with those already saved by other shells.
func RecordRecent(path, dir string) error {
	if path == "" {
		return nil
	}
	if !filepath.IsAbs(dir) || strings.IndexByte(dir, 0) >= 0 {
		return errors.New("recent places require an absolute directory path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	// Lock a separate, stable inode while merging selections from other shells.
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	for {
		err = unix.Flock(int(lock.Fd()), unix.LOCK_EX)
		if !errors.Is(err, unix.EINTR) {
			break
		}
	}
	if err != nil {
		return err
	}
	places, err := ReadRecent(path)
	if err != nil {
		return err
	}
	dir = filepath.Clean(dir)
	places = slices.DeleteFunc(places, func(p string) bool { return p == dir })
	places = append([]string{dir}, places[:min(len(places), recentLimit-1)]...)
	return writeStateFile(path, strings.Join(places, "\x00")+"\x00")
}
