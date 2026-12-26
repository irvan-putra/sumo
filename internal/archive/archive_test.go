package archive

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestHasFile(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "a.js"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(d, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{
		"a.js":     true,
		"missing":  false,
		"sub":      false, // a directory is not a file
		"sub/a.js": false, // a name is a name, not a path
	} {
		if got := HasFile(d, name); got != want {
			t.Errorf("HasFile(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestPackSkipsSymlinks(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "a.js"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("a.js", filepath.Join(d, "link.js")); err != nil {
		t.Skip("this filesystem has no symlinks:", err)
	}
	var b bytes.Buffer
	n, err := Pack(d, &b)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	gz, err := gzip.NewReader(&b)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Name == "link.js" {
			t.Error("a symlink was packed")
		}
	}
}

func TestPackReportsAMissingFolder(t *testing.T) {
	if _, err := Pack(filepath.Join(t.TempDir(), "gone"), &bytes.Buffer{}); err == nil {
		t.Fatal("want the walk error")
	}
}

func TestPackReportsAnEntryItCannotRead(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "a.js"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := infoOf
	infoOf = func(fs.DirEntry) (fs.FileInfo, error) { return nil, errors.New("vanished") }
	t.Cleanup(func() { infoOf = old })
	if _, err := Pack(d, &bytes.Buffer{}); err == nil {
		t.Fatal("want the info error")
	}
}

func TestPackReportsAFileItCannotOpen(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "a.js"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := openFile
	openFile = func(string) (io.ReadCloser, error) { return nil, errors.New("permission denied") }
	t.Cleanup(func() { openFile = old })
	if _, err := Pack(d, &bytes.Buffer{}); err == nil {
		t.Fatal("want the open error")
	}
}

// unnamedOwner is a regular file whose owner the system cannot name, which is
// what tar.FileInfoHeader reports as an error (a failed NSS or LDAP lookup).
type unnamedOwner struct{ fs.FileInfo }

func (unnamedOwner) Gname() (string, error) { return "", errors.New("no name service") }
func (unnamedOwner) Uname() (string, error) { return "", nil }

func TestPackReportsAFileWhoseOwnerCannotBeNamed(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "a.js"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := infoOf
	infoOf = func(e fs.DirEntry) (fs.FileInfo, error) {
		info, err := e.Info()
		if err != nil || info.IsDir() {
			return info, err
		}
		return unnamedOwner{info}, nil
	}
	t.Cleanup(func() { infoOf = old })
	if _, err := Pack(d, &bytes.Buffer{}); err == nil {
		t.Fatal("want the header error")
	}
}

// countingWriter records how many writes a successful pack makes.
type countingWriter struct {
	calls int
	data  bytes.Buffer
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.calls++
	return w.data.Write(p)
}

// failAtWriter fails on one chosen write, so every write of a pack - the
// header, the file bytes, the tar trailer and the gzip footer - is seen to
// report its failure instead of a truncated archive being returned.
type failAtWriter struct {
	call   int
	failAt int
}

func (w *failAtWriter) Write(p []byte) (int, error) {
	w.call++
	if w.call == w.failAt {
		return 0, errors.New("disk full")
	}
	return len(p), nil
}

func TestPackReportsEveryWriteFailure(t *testing.T) {
	d := t.TempDir()
	// Incompressible bytes: a megabyte of "x" compresses to a few hundred
	// bytes, so the gzip writer would never flush while the file is copied.
	blob := make([]byte, 1<<20)
	rand.New(rand.NewSource(1)).Read(blob)
	if err := os.WriteFile(filepath.Join(d, "a.js"), blob, 0o644); err != nil {
		t.Fatal(err)
	}
	cw := &countingWriter{}
	if _, err := Pack(d, cw); err != nil {
		t.Fatal(err)
	}
	if cw.calls < 4 {
		t.Fatalf("a pack wrote %d times, too few to cover every step", cw.calls)
	}
	for at := 1; at <= cw.calls; at++ {
		if _, err := Pack(d, &failAtWriter{failAt: at}); err == nil {
			t.Errorf("write %d of %d failed silently", at, cw.calls)
		}
	}
}

func TestPackSkips(t *testing.T) {
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "node_modules", "x"), 0o755)
	os.MkdirAll(filepath.Join(d, ".git"), 0o755)
	os.MkdirAll(filepath.Join(d, "src"), 0o755)
	for _, f := range []string{"node_modules/x/a.js", ".git/HEAD", "sumo.json", "src/a.js", "Dockerfile"} {
		os.WriteFile(filepath.Join(d, f), []byte("x"), 0o644)
	}
	var b bytes.Buffer
	n, err := Pack(d, &b)
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	gz, _ := gzip.NewReader(&b)
	tr := tar.NewReader(gz)
	got := map[string]bool{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		got[h.Name] = true
	}
	if !got["src/a.js"] || !got["Dockerfile"] || got["sumo.json"] || got["node_modules/x/a.js"] {
		t.Errorf("%v", got)
	}
}
