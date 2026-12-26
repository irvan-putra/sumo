//go:build unix

package config

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// Save wrote 0644 before this package was rewritten to encode into a file, and
// os.Create's 0666 would have been a regression: with a permissive umask the
// config would come out world-writable. The umask is set here so the check
// does not depend on the one the test happens to run under.
func TestSaveKeepsTheFileAt0644UnderAPermissiveUmask(t *testing.T) {
	old := syscall.Umask(0)
	defer syscall.Umask(old)
	dir := t.TempDir()
	if err := (&Config{Target: "root@10.0.0.9"}).Save(dir); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if perm := st.Mode().Perm(); perm != 0o644 {
		t.Errorf("sumo.json came out %04o, want 0644", perm)
	}
}
