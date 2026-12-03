package logging

import (
	"errors"
	"io"
	"os"
)

// All writers keep the active file open, so rotation copies the retained tail
// before truncating the same file under a cross-process lock.
type boundedLog struct {
	file  *os.File
	limit int64
}

func (w *boundedLog) Write(p []byte) (n int, err error) {
	if err = lockLog(w.file); err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, unlockLog(w.file)) }()
	size, err := w.file.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, err
	}
	for len(p) > 0 {
		if size > 0 && int64(len(p)) > w.limit-size {
			if err := w.rotate(size); err != nil {
				return n, err
			}
			size = 0
		}
		chunk := p[:min(int64(len(p)), w.limit)]
		written, err := w.file.Write(chunk)
		n += written
		if err != nil {
			return n, err
		}
		size += int64(written)
		p = p[written:]
	}
	return n, nil
}

func (w *boundedLog) rotate(size int64) error {
	backup, err := os.OpenFile(w.file.Name()+".1", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	length := min(size, w.limit)
	_, err = io.CopyN(backup, io.NewSectionReader(w.file, size-length, length), length)
	if err == nil {
		err = backup.Sync()
	}
	if err = errors.Join(err, backup.Close()); err != nil {
		return err
	}
	if err = w.file.Truncate(0); err != nil {
		return err
	}
	_, err = w.file.Seek(0, io.SeekStart)
	return err
}
