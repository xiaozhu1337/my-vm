package logging

import (
	"os"

	"golang.org/x/sys/unix"
)

func lockLog(f *os.File) error   { return unix.Flock(int(f.Fd()), unix.LOCK_EX) }
func unlockLog(f *os.File) error { return unix.Flock(int(f.Fd()), unix.LOCK_UN) }
