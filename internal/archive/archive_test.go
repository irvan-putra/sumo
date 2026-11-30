package archive

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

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
