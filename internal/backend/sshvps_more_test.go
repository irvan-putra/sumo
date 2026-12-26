package backend

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/irvan-putra/sumo/internal/config"
)

// errRunner fails on a chosen call, so both failure points of Up - the upload
// and the deploy - are exercised.
type errRunner struct {
	call   int
	failAt int
	cmds   []string
}

func (r *errRunner) Run(_ context.Context, cmd string, _ io.Reader) error {
	r.call++
	r.cmds = append(r.cmds, cmd)
	if r.call == r.failAt {
		return errors.New("ssh failed")
	}
	return nil
}

func TestInitRunsTheInitScript(t *testing.T) {
	r := &fakeRunner{}
	var log bytes.Buffer
	b := &SSHVPS{Cfg: &config.Config{Target: "root@1.2.3.4"}, Runner: r, Log: &log}
	if err := b.Init(context.Background(), InitOptions{Domain: "apps.example.com"}); err != nil {
		t.Fatal(err)
	}
	if len(r.cmds) != 1 || !strings.Contains(r.cmds[0], "sumo: server ready") {
		t.Fatalf("init commands: %v", r.cmds)
	}
	if !strings.Contains(log.String(), "Preparing root@1.2.3.4") {
		t.Errorf("no progress line: %q", log.String())
	}
}

func TestInitIsQuietWithoutALogWriter(t *testing.T) {
	b := &SSHVPS{Cfg: &config.Config{Target: "root@1.2.3.4"}, Runner: &fakeRunner{}}
	if err := b.Init(context.Background(), InitOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestLogsFollowAndTail(t *testing.T) {
	r := &fakeRunner{}
	b := &SSHVPS{Cfg: &config.Config{Target: "root@1.2.3.4"}, Runner: r}
	if err := b.Logs(context.Background(), "demo", true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.cmds[0], "docker logs --tail 100 -f 'sumo-demo'") {
		t.Errorf("follow command: %s", r.cmds[0])
	}
	if err := b.Logs(context.Background(), "demo", false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(r.cmds[1], " -f ") {
		t.Errorf("the no-follow command still follows: %s", r.cmds[1])
	}
}

func TestListAndRemove(t *testing.T) {
	r := &fakeRunner{}
	b := &SSHVPS{Cfg: &config.Config{Target: "root@1.2.3.4"}, Runner: r}
	if err := b.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.cmds[0], "label=sumo.app") {
		t.Errorf("list command: %s", r.cmds[0])
	}
	if err := b.Remove(context.Background(), "demo"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.cmds[1], `NAME='demo'`) || !strings.Contains(r.cmds[1], `"/srv/sumo/apps/$NAME"`) {
		t.Errorf("remove command: %s", r.cmds[1])
	}
}

func TestUpReportsAnUploadFailure(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.js"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := &SSHVPS{Cfg: &config.Config{Target: "root@1.2.3.4"}, Runner: &errRunner{failAt: 1}}
	_, err := b.Up(context.Background(), UpOptions{Name: "demo", Port: 3000, Dir: dir})
	if err == nil || !strings.Contains(err.Error(), "upload:") {
		t.Fatalf("err = %v", err)
	}
}

func TestUpReportsADeployFailure(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.js"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := &SSHVPS{Cfg: &config.Config{Target: "root@1.2.3.4"}, Runner: &errRunner{failAt: 2}}
	_, err := b.Up(context.Background(), UpOptions{Name: "demo", Port: 3000, Dir: dir})
	if err == nil || !strings.Contains(err.Error(), "deploy:") {
		t.Fatalf("err = %v", err)
	}
}

func TestUpReportsAFolderThatCannotBePacked(t *testing.T) {
	b := &SSHVPS{Cfg: &config.Config{Target: "root@1.2.3.4"}, Runner: &fakeRunner{}}
	_, err := b.Up(context.Background(), UpOptions{Name: "demo", Port: 3000,
		Dir: filepath.Join(t.TempDir(), "gone")})
	if err == nil {
		t.Fatal("want the archive error")
	}
}

func TestAppDir(t *testing.T) {
	if got := appDir("demo"); got != "/srv/sumo/apps/demo" {
		t.Errorf("appDir = %q", got)
	}
}

func TestScriptWrapsTheBody(t *testing.T) {
	s := (&SSHVPS{}).script("echo hi")
	for _, want := range []string{"bash -s <<'SUMO_EOF'", "set -eu", "echo hi", "SUMO_EOF"} {
		if !strings.Contains(s, want) {
			t.Errorf("script does not contain %q: %s", want, s)
		}
	}
}
