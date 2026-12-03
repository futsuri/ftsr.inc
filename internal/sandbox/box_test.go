package sandbox

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testBox(t *testing.T) *Box {
	t.Helper()
	b, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := b.Close(); err != nil {
			t.Error(err)
		}
	})
	return b
}
func TestSyntheticLifecycle(t *testing.T) {
	b := testBox(t)
	s, err := b.Read("samples/пример.txt")
	if err != nil || s != Content {
		t.Fatalf("read %q %v", s, err)
	}
	list, err := b.List("empty")
	if err != nil || len(list) != 0 {
		t.Fatal("empty", err)
	}
	tree, err := b.Tree(".")
	if err != nil || len(tree) != 3 {
		t.Fatalf("tree %v %v", tree, err)
	}
	if err = b.Upload("empty/новый.txt"); err != nil {
		t.Fatal(err)
	}
	if err = b.Upload("empty/новый.txt"); err == nil {
		t.Fatal("overwrote")
	}
	if err = b.Rename("empty/новый.txt", "samples/пример.txt"); err == nil {
		t.Fatal("conflict")
	}
	if err = b.Rename("empty/новый.txt", "empty/копия.txt"); err != nil {
		t.Fatal(err)
	}
	if s, err = b.Read("empty/копия.txt"); err != nil || s != Content {
		t.Fatal(err)
	}
	if err = b.Remove("empty/копия.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err = b.Read("empty/копия.txt"); err == nil {
		t.Fatal("not removed")
	}
}
func TestBoundaryAndForeignData(t *testing.T) {
	b := testBox(t)
	outside := filepath.Join(b.parent, "outside.txt")
	if err := os.WriteFile(outside, []byte("НЕ ТРОГАТЬ"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"../outside.txt", "/absolute", "C:/outside.txt", `C:outside.txt`, "samples/../outside.txt", "samples/пример.txt:stream", "samples/CON", "samples/name.", "samples/name ", strings.Repeat("a", 241)} {
		t.Run(p, func(t *testing.T) {
			if err := b.Upload(p); err == nil {
				t.Fatal("path accepted")
			}
			if _, err := b.Read(p); err == nil {
				t.Fatal("read accepted")
			}
			if err := b.Remove(p); err == nil {
				t.Fatal("remove accepted")
			}
		})
	}
	if err := os.WriteFile(filepath.Join(b.directory, "foreign.txt"), []byte("not synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Read("foreign.txt"); err == nil {
		t.Fatal("foreign read")
	}
	if err := b.Remove("foreign.txt"); err == nil {
		t.Fatal("foreign removed")
	}
	got, err := os.ReadFile(outside)
	if err != nil || string(got) != "НЕ ТРОГАТЬ" {
		t.Fatal("outside changed")
	}
}
func TestSymlinkBoundary(t *testing.T) {
	b := testBox(t)
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(b.directory, "escape")); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if err := b.Upload("escape/file.txt"); err == nil {
		t.Fatal("symlink traversed")
	}
	if _, err := b.Tree("."); err == nil {
		t.Fatal("symlink listed")
	}
	if _, err := os.Stat(filepath.Join(outside, "file.txt")); !os.IsNotExist(err) {
		t.Fatal("outside written")
	}
}
func TestObjectLimit(t *testing.T) {
	b := testBox(t)
	for i := 0; i < 29; i++ {
		if err := b.Upload(fmt.Sprintf("empty/file-%02d.txt", i)); err != nil {
			t.Fatal(i, err)
		}
	}
	if err := b.Upload("overflow.txt"); err == nil {
		t.Fatal("limit ignored")
	}
}
