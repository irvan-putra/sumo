// Package archive packs a project folder into a tar.gz stream.
package archive

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// infoOf and openFile are the two steps in Pack that can fail for a reason the
// walk has already reported: an entry that vanishes between the directory read
// and the read of its details, and a file this process may not open. They are
// variables so a test can make those failures happen.
var (
	infoOf   = func(d fs.DirEntry) (fs.FileInfo, error) { return d.Info() }
	openFile = func(name string) (io.ReadCloser, error) { return os.Open(name) }
)

var skipDirs = map[string]bool{".git": true, "node_modules": true, ".venv": true, "__pycache__": true, "vendor/bundle": true}
var skipFiles = map[string]bool{"sumo.json": true, ".DS_Store": true}

// Pack writes dir as tar.gz to w. Returns the number of files packed.
func Pack(dir string, w io.Writer) (int, error) {
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	n, err := addTree(dir, tw)
	// Both writers are closed whatever the walk did, so the caller is never
	// handed a stream that was left open. A failure while closing is reported
	// only when nothing earlier already failed: the walk's error says more.
	return n, firstErr(err, tw.Close(), gz.Close())
}

// firstErr returns the first error that is not nil.
func firstErr(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// addTree walks dir into tw, and reports how many files it packed.
func addTree(dir string, tw *tar.Writer) (int, error) {
	n := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if rel == "." {
			return nil
		}
		if d.IsDir() && skipDirs[d.Name()] {
			return filepath.SkipDir
		}
		if !d.IsDir() && skipFiles[d.Name()] {
			return nil
		}
		info, err := infoOf(d)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() && !info.IsDir() {
			return nil // skip symlinks and devices
		}
		h, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		h.Name = filepath.ToSlash(rel)
		if info.IsDir() {
			h.Name += "/"
		}
		h.Uid, h.Gid, h.Uname, h.Gname = 0, 0, "", ""
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		f, err := openFile(p)
		if err != nil {
			return err
		}
		defer f.Close()
		if _, err := io.Copy(tw, f); err != nil {
			return err
		}
		n++
		return nil
	})
	return n, err
}

// HasFile reports whether dir contains a regular file with this name.
func HasFile(dir, name string) bool {
	st, err := os.Stat(filepath.Join(dir, name))
	return err == nil && st.Mode().IsRegular() && !strings.Contains(name, "/")
}
