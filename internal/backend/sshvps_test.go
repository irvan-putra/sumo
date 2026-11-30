package backend

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/irvan-putra/sumo/internal/config"
)

type fakeRunner struct {
	cmds   []string
	stdins []int
}

func (f *fakeRunner) Run(_ context.Context, cmd string, stdin io.Reader) error {
	f.cmds = append(f.cmds, cmd)
	n := -1
	if stdin != nil {
		b, _ := io.ReadAll(stdin)
		n = len(b)
	}
	f.stdins = append(f.stdins, n)
	return nil
}

func TestScriptsAreValidBash(t *testing.T) {
	for name, s := range map[string]string{
		"init": InitScript(),
		"up":   UpScript("my-app", 3000, "my-app.1-2-3-4.sslip.io", []string{"A=b c", "Q=it's"}),
	} {
		cmd := exec.Command("bash", "-n")
		cmd.Stdin = strings.NewReader("SUDO=''\n" + s)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s: bash -n failed: %v\n%s", name, err, out)
		}
	}
}

func TestUpScriptContent(t *testing.T) {
	s := UpScript("my-app", 8080, "my-app.example.com", []string{"Q=it's"})
	for _, want := range []string{
		"-e PORT=8080",
		`-e 'Q=it'\''s'`,
		"reverse_proxy sumo-%s:8080",
		"railpack build",
		"docker build",
		"rolling back",
		"caddy reload",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestUpFlow(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.js"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "sumo.json"), []byte("{}"), 0o644)
	r := &fakeRunner{}
	b := &SSHVPS{Cfg: &config.Config{Target: "root@1.2.3.4"}, Runner: r}
	res, err := b.Up(context.Background(), UpOptions{Name: "demo", Port: 3000, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if res.URL != "https://demo.1-2-3-4.sslip.io" {
		t.Errorf("url = %s", res.URL)
	}
	if len(r.cmds) != 2 || r.stdins[0] <= 0 || r.stdins[1] != -1 {
		t.Errorf("unexpected calls: %v %v", len(r.cmds), r.stdins)
	}
	if !strings.Contains(r.cmds[0], "/srv/sumo/apps/demo") {
		t.Errorf("upload target wrong: %s", r.cmds[0])
	}
}

func TestUpNeedsDomainForHostname(t *testing.T) {
	b := &SSHVPS{Cfg: &config.Config{Target: "root@vps.example.com"}, Runner: &fakeRunner{}}
	if _, err := b.Up(context.Background(), UpOptions{Name: "a", Port: 1, Dir: t.TempDir()}); err == nil {
		t.Fatal("want error")
	}
}

func TestShQuote(t *testing.T) {
	out, err := exec.Command("bash", "-c", "printf %s "+ShQuote("a'b $(x) \"c\"")).Output()
	if err != nil || !bytes.Equal(out, []byte(`a'b $(x) "c"`)) {
		t.Fatalf("%q %v", out, err)
	}
}
