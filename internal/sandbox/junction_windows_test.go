package sandbox

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// createTestJunction создаёт только новую тестовую запись NTFS через FSCTL_SET_REPARSE_POINT.
// Формат MountPointReparseBuffer соответствует Windows API и тестам Go 1.25.6 os/os_windows_test.go.
// Привилегии, политики ОС и пользовательские каталоги не изменяются.
func createTestJunction(link, target string) error {
	if err := os.Mkdir(link, 0700); err != nil {
		return err
	}
	name, err := syscall.UTF16PtrFromString(link)
	if err != nil {
		return err
	}
	handle, err := syscall.CreateFile(name, syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OPEN_REPARSE_POINT|syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(handle)
	substitute := syscall.StringToUTF16("\\??\\" + target)
	printName := syscall.StringToUTF16(target)
	buffer := make([]byte, 16+2*(len(substitute)+len(printName)))
	binary.LittleEndian.PutUint32(buffer[0:4], 0xA0000003)
	binary.LittleEndian.PutUint16(buffer[4:6], uint16(len(buffer)-8))
	binary.LittleEndian.PutUint16(buffer[10:12], uint16((len(substitute)-1)*2))
	binary.LittleEndian.PutUint16(buffer[12:14], uint16(len(substitute)*2))
	binary.LittleEndian.PutUint16(buffer[14:16], uint16((len(printName)-1)*2))
	for i, value := range append(substitute, printName...) {
		binary.LittleEndian.PutUint16(buffer[16+i*2:18+i*2], value)
	}
	var returned uint32
	return syscall.DeviceIoControl(handle, 0x000900A4, &buffer[0], uint32(len(buffer)), nil, 0, &returned, nil)
}

func TestJunctionBoundary(t *testing.T) {
	b := testBox(t)
	outside := t.TempDir()
	sentinel := filepath.Join(outside, "sentinel.txt")
	if err := os.WriteFile(sentinel, []byte(Content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := createTestJunction(filepath.Join(b.directory, "junction"), outside); err != nil {
		if errors.Is(err, syscall.ERROR_ACCESS_DENIED) || errors.Is(err, syscall.Errno(1314)) || errors.Is(err, syscall.Errno(50)) || errors.Is(err, syscall.Errno(1)) {
			t.Skipf("junction unavailable without changing permissions: %v", err)
		}
		t.Fatal(err)
	}
	if err := b.Upload("junction/new.txt"); err == nil {
		t.Fatal("junction write accepted")
	}
	if _, err := b.Read("junction/sentinel.txt"); err == nil {
		t.Fatal("junction read accepted")
	}
	if err := b.Remove("junction/sentinel.txt"); err == nil {
		t.Fatal("junction delete accepted")
	}
	if err := b.Rename("samples/пример.txt", "junction/renamed.txt"); err == nil {
		t.Fatal("junction rename accepted")
	}
	if _, err := b.List("junction"); err == nil {
		t.Fatal("junction list accepted")
	}
	if _, err := b.Tree("."); err == nil {
		t.Fatal("junction tree accepted")
	}
	if _, err := os.Stat(filepath.Join(outside, "new.txt")); !os.IsNotExist(err) {
		t.Fatal("outside was written")
	}
	if _, err := os.Stat(filepath.Join(outside, "renamed.txt")); !os.IsNotExist(err) {
		t.Fatal("outside was renamed")
	}
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	bytes, err := os.ReadFile(sentinel)
	if err != nil || string(bytes) != Content {
		t.Fatal("outside changed by operation or cleanup", err)
	}
}
