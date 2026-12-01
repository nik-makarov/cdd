package platform

import "golang.org/x/sys/unix"

func RenameExclusive(from, to string) error {
	return renameExclusiveAt(unix.AT_FDCWD, from, to)
}

func renameExclusiveAt(dir int, from, to string) error {
	return unix.RenameatxNp(dir, from, dir, to, unix.RENAME_EXCL)
}
