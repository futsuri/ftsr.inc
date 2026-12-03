package sandbox

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

// Content — единственное содержимое, принимаемое операцией загрузки.
const Content = "Учебный синтетический файл Complex. Никаких пользовательских данных.\n"

// Entry содержит только сведения о собственных учебных объектах.
type Entry struct {
	Path      string
	Directory bool
	Size      int64
}

// Box владеет новым каталогом и дескриптором os.Root; не потокобезопасен, доступ сериализует Engine.
type Box struct {
	createFile func(string) (io.WriteCloser, error)
	root       *os.Root
	directory  string
	parent     string
}

// New создаёт свежую область, никогда не принимает существующий пользовательский каталог как корень данных.
func New(parent string) (*Box, error) {
	absolute, err := filepath.Abs(parent)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(absolute, "complex-synthetic-")
	if err != nil {
		return nil, err
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		_ = os.Remove(dir)
		return nil, err
	}
	b := &Box{root: r, directory: dir, parent: absolute}
	if err = r.Mkdir("samples", 0700); err == nil {
		err = r.Mkdir("empty", 0700)
	}
	if err == nil {
		err = b.Upload("samples/пример.txt")
	}
	if err != nil {
		_ = b.Close()
		return nil, err
	}
	return b, nil
}
func valid(name string) bool {
	if len(name) > 240 || !fs.ValidPath(name) || strings.ContainsAny(name, `:`) {
		return false
	}
	if name == "." {
		return true
	}
	for _, part := range strings.Split(name, "/") {
		if len(part) > 80 || strings.TrimRight(part, " .") != part {
			return false
		}
		upper := strings.ToUpper(strings.Split(part, ".")[0])
		if upper == "CON" || upper == "PRN" || upper == "AUX" || upper == "NUL" || strings.HasPrefix(upper, "COM") && len(upper) == 4 || strings.HasPrefix(upper, "LPT") && len(upper) == 4 {
			return false
		}
	}
	return true
}
func (b *Box) check(name string, missing bool) error {
	if !valid(name) {
		return errors.New("запрещённый относительный путь")
	}
	parts := strings.Split(name, "/")
	current := ""
	for i, part := range parts {
		current = path.Join(current, part)
		info, err := b.root.Lstat(current)
		if err != nil {
			if missing && i == len(parts)-1 && os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("ссылки запрещены")
		}
		if data, ok := info.Sys().(*syscall.Win32FileAttributeData); ok && data.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return errors.New("reparse points запрещены")
		}
	}
	return nil
}

// CheckDirectory проверяет допустимость виртуального общего ресурса.
func (b *Box) CheckDirectory(name string) error {
	if err := b.check(name, false); err != nil {
		return err
	}
	st, err := b.root.Stat(name)
	if err != nil {
		return err
	}
	if !st.IsDir() {
		return errors.New("требуется учебный каталог")
	}
	return nil
}

// Upload записывает фиксированные учебные байты, отказываясь от перезаписи.
func (b *Box) Upload(name string) error {
	if err := b.check(name, true); err != nil {
		return err
	}
	entries, err := b.Tree(".")
	if err != nil {
		return err
	}
	if len(entries) >= 32 {
		return errors.New("лимит 32 учебных объектов")
	}
	var f io.WriteCloser
	if b.createFile != nil {
		f, err = b.createFile(name)
	} else {
		f, err = b.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	}
	if err != nil {
		return err
	}
	written, writeErr := io.WriteString(f, Content)
	if writeErr == nil && written != len(Content) {
		writeErr = io.ErrShortWrite
	}
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		removeErr := b.root.Remove(name)
		if os.IsNotExist(removeErr) {
			removeErr = nil
		}
		return errors.Join(writeErr, closeErr, removeErr)
	}
	return nil
}

// Read возвращает только проверенный синтетический файл, до 4096 байт.
func (b *Box) Read(name string) (string, error) {
	if err := b.check(name, false); err != nil {
		return "", err
	}
	f, err := b.root.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() || st.Size() > 4096 {
		return "", errors.New("неподдерживаемый учебный файл")
	}
	data, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil {
		return "", err
	}
	if string(data) != Content {
		return "", errors.New("не синтетическое содержимое")
	}
	return string(data), nil
}

// Rename не допускает конфликта и перемещает только учебные файлы.
func (b *Box) Rename(from, to string) error {
	if _, err := b.Read(from); err != nil {
		return err
	}
	if err := b.check(to, true); err != nil {
		return err
	}
	if _, err := b.root.Lstat(to); !os.IsNotExist(err) {
		return errors.New("новое имя уже существует")
	}
	return b.root.Rename(from, to)
}

// Remove удаляет лишь проверенный синтетический файл.
func (b *Box) Remove(name string) error {
	if _, err := b.Read(name); err != nil {
		return err
	}
	return b.root.Remove(name)
}

// List перечисляет только один уровень собственного каталога.
func (b *Box) List(name string) ([]Entry, error) {
	if err := b.CheckDirectory(name); err != nil {
		return nil, err
	}
	f, err := b.root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	items, err := f.ReadDir(33)
	if err != nil && err != io.EOF {
		return nil, err
	}
	if len(items) > 32 {
		return nil, errors.New("лимит учебных объектов")
	}
	result := []Entry{}
	for _, it := range items {
		p := path.Join(name, it.Name())
		if err = b.check(p, false); err != nil {
			return nil, err
		}
		info, err := it.Info()
		if err != nil {
			return nil, err
		}
		result = append(result, Entry{p, info.IsDir(), info.Size()})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Path < result[j].Path })
	return result, nil
}

// Tree строит ограниченное дерево, не следуя ссылкам.
func (b *Box) Tree(name string) ([]Entry, error) {
	out := []Entry{}
	var visit func(string, int) error
	visit = func(dir string, depth int) error {
		if depth > 8 {
			return errors.New("лимит глубины")
		}
		entries, err := b.List(dir)
		if err != nil {
			return err
		}
		for _, e := range entries {
			out = append(out, e)
			if len(out) > 32 {
				return errors.New("лимит объектов")
			}
			if e.Directory {
				if err = visit(e.Path, depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	}
	err := visit(name, 0)
	return out, err
}

// Close удаляет только созданную этим экземпляром область после проверки абсолютной границы.
func (b *Box) Close() error {
	if b.root == nil {
		return nil
	}
	err := b.root.Close()
	b.root = nil
	if filepath.Dir(b.directory) != b.parent || !strings.HasPrefix(filepath.Base(b.directory), "complex-synthetic-") {
		return errors.New("ошибка владения областью")
	}
	if err != nil {
		return err
	}
	return os.RemoveAll(b.directory)
}
