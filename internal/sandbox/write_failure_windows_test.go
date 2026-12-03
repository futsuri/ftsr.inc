package sandbox

import (
	"errors"
	"io"
	"os"
	"syscall"
	"testing"
)

type failedWriteFile struct {
	file     *os.File
	writeErr error
	closeErr error
	short    bool
	closed   bool
}

func (f *failedWriteFile) Write(data []byte) (int, error) {
	if f.writeErr != nil || f.short {
		n, err := f.file.Write(data[:3])
		if err != nil {
			return n, err
		}
		return n, f.writeErr
	}
	return f.file.Write(data)
}
func (f *failedWriteFile) Close() error {
	f.closed = true
	return errors.Join(f.file.Close(), f.closeErr)
}

func TestWriteFailuresCleanup(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		writeErr, errorOnClose, want error
		short                        bool
	}{
		{name: "disk_full", writeErr: syscall.Errno(112), want: syscall.Errno(112)},
		{name: "access_denied", writeErr: syscall.ERROR_ACCESS_DENIED, want: syscall.ERROR_ACCESS_DENIED},
		{name: "short_write", short: true, want: io.ErrShortWrite},
		{name: "close_error", errorOnClose: syscall.ERROR_ACCESS_DENIED, want: syscall.ERROR_ACCESS_DENIED},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := testBox(t)
			var fault *failedWriteFile
			b.createFile = func(name string) (io.WriteCloser, error) {
				f, err := b.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
				if err != nil {
					return nil, err
				}
				fault = &failedWriteFile{file: f, writeErr: tc.writeErr, closeErr: tc.errorOnClose, short: tc.short}
				return fault, nil
			}
			err := b.Upload("empty/partial.txt")
			if !errors.Is(err, tc.want) {
				t.Fatalf("error lost: %v", err)
			}
			if fault == nil || !fault.closed {
				t.Fatal("handle leaked")
			}
			if _, err = b.root.Lstat("empty/partial.txt"); !os.IsNotExist(err) {
				t.Fatal("failed upload left a file", err)
			}
			if got, err := b.Read("samples/пример.txt"); err != nil || got != Content {
				t.Fatal("other file changed", err)
			}
			b.createFile = nil
			if err = b.Upload("empty/recovery.txt"); err != nil {
				t.Fatal("did not recover", err)
			}
		})
	}
}
