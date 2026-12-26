package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/irvan-putra/sumo/internal/backend"
	"github.com/irvan-putra/sumo/internal/config"
)

// fakeBackend records what run() asked for instead of opening ssh.
type fakeBackend struct {
	inited  []backend.InitOptions
	upped   []backend.UpOptions
	logs    []string
	follow  []bool
	lists   int
	removed []string
	err     error
}

func (f *fakeBackend) Init(_ context.Context, o backend.InitOptions) error {
	f.inited = append(f.inited, o)
	return f.err
}

func (f *fakeBackend) Up(_ context.Context, o backend.UpOptions) (backend.UpResult, error) {
	f.upped = append(f.upped, o)
	if f.err != nil {
		return backend.UpResult{}, f.err
	}
	return backend.UpResult{URL: "https://" + o.Name + ".example.com"}, nil
}

func (f *fakeBackend) Logs(_ context.Context, name string, follow bool) error {
	f.logs = append(f.logs, name)
	f.follow = append(f.follow, follow)
	return f.err
}

func (f *fakeBackend) List(context.Context) error { f.lists++; return f.err }

func (f *fakeBackend) Remove(_ context.Context, name string) error {
	f.removed = append(f.removed, name)
	return f.err
}

func useFake(t *testing.T) *fakeBackend {
	t.Helper()
	f := &fakeBackend{}
	old := newBackend
	newBackend = func(*config.Config) backend.Backend { return f }
	t.Cleanup(func() { newBackend = old })
	return f
}

// inDir runs the rest of the test from dir: the commands read sumo.json from
// the working directory, which is the folder being deployed.
func inDir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(old) })
}

func writeConfig(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, config.FileName), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// captureStdout collects what run() prints, and is read once at the end of
// the test that called it.
func captureStdout(t *testing.T) func() string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	done := make(chan string, 1)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	t.Cleanup(func() { os.Stdout = old })
	return func() string {
		w.Close()
		return <-done
	}
}

func TestRunWithoutArgsPrintsUsage(t *testing.T) {
	out := captureStdout(t)
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out(), "sumo init user@host") {
		t.Errorf("usage not printed: %q", out())
	}
}

func TestVersion(t *testing.T) {
	for _, arg := range []string{"version", "--version"} {
		out := captureStdout(t)
		if err := run([]string{arg}); err != nil {
			t.Fatal(err)
		}
		if got := out(); !strings.Contains(got, version) {
			t.Errorf("%s printed %q", arg, got)
		}
	}
}

func TestHelp(t *testing.T) {
	for _, arg := range []string{"help", "-h", "--help"} {
		out := captureStdout(t)
		if err := run([]string{arg}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out(), "sumo up") {
			t.Errorf("%s printed no usage", arg)
		}
	}
}

func TestUnknownCommand(t *testing.T) {
	err := run([]string{"nope"})
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("err = %v", err)
	}
}

func TestInitWritesConfigAndPreparesServer(t *testing.T) {
	dir := t.TempDir()
	inDir(t, dir)
	f := useFake(t)
	if err := run([]string{"init", "root@10.0.0.9", "--domain", "apps.example.com", "--ssh-port", "2222"}); err != nil {
		t.Fatal(err)
	}
	c, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c.Target != "root@10.0.0.9" || c.Domain != "apps.example.com" || c.SSHPort != 2222 {
		t.Errorf("saved %+v", c)
	}
	if len(f.inited) != 1 || f.inited[0].Domain != "apps.example.com" {
		t.Errorf("init calls: %+v", f.inited)
	}
}

func TestInitNeedsOneTarget(t *testing.T) {
	inDir(t, t.TempDir())
	useFake(t)
	err := run([]string{"init"})
	if err == nil || !strings.Contains(err.Error(), "usage: sumo init") {
		t.Fatalf("err = %v", err)
	}
}

func TestInitRejectsAnUnknownFlag(t *testing.T) {
	inDir(t, t.TempDir())
	useFake(t)
	if err := run([]string{"init", "root@10.0.0.9", "--nope"}); err == nil {
		t.Fatal("want a flag error")
	}
}

func TestInitRejectsAHostnameWithoutDomain(t *testing.T) {
	inDir(t, t.TempDir())
	useFake(t)
	err := run([]string{"init", "root@vps.example.com"})
	if err == nil || !strings.Contains(err.Error(), "IPv4") {
		t.Fatalf("err = %v", err)
	}
}

func TestInitReportsAServerFailure(t *testing.T) {
	inDir(t, t.TempDir())
	f := useFake(t)
	f.err = errors.New("ssh: no route to host")
	if err := run([]string{"init", "root@10.0.0.9"}); err == nil {
		t.Fatal("want the backend error")
	}
}

func TestUpDeploysTheCurrentFolder(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, `{"target":"root@10.0.0.9","port":4000}`)
	inDir(t, dir)
	f := useFake(t)
	out := captureStdout(t)
	if err := run([]string{"up"}); err != nil {
		t.Fatal(err)
	}
	if len(f.upped) != 1 {
		t.Fatalf("up calls: %+v", f.upped)
	}
	got := f.upped[0]
	if got.Name != config.AppName(filepath.Base(dir)) || got.Port != 4000 || got.Dir != dir {
		t.Errorf("up options: %+v", got)
	}
	if !strings.Contains(out(), "https://") {
		t.Errorf("no url printed: %q", out())
	}
}

func TestUpTakesNamePortAndEnv(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, `{"target":"root@10.0.0.9"}`)
	inDir(t, dir)
	f := useFake(t)
	captureStdout(t)
	if err := run([]string{"up", "--name", "Demo App", "--port", "8080", "--env", "A=1", "--env", "B=2"}); err != nil {
		t.Fatal(err)
	}
	got := f.upped[0]
	if got.Name != "demo-app" || got.Port != 8080 || len(got.Env) != 2 {
		t.Errorf("up options: %+v", got)
	}
}

func TestUpRejectsAnUnknownFlag(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, `{"target":"root@10.0.0.9"}`)
	inDir(t, dir)
	useFake(t)
	if err := run([]string{"up", "--nope"}); err == nil {
		t.Fatal("want a flag error")
	}
}

func TestUpNeedsAConfig(t *testing.T) {
	inDir(t, t.TempDir())
	useFake(t)
	if err := run([]string{"up"}); err == nil || !strings.Contains(err.Error(), "sumo init") {
		t.Fatalf("err = %v", err)
	}
}

func TestUpNeedsAName(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ÅÄ")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeConfig(t, dir, `{"target":"root@10.0.0.9"}`)
	inDir(t, dir)
	useFake(t)
	err := run([]string{"up"})
	if err == nil || !strings.Contains(err.Error(), "could not derive an app name") {
		t.Fatalf("err = %v", err)
	}
}

func TestUpReportsADeployFailure(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, `{"target":"root@10.0.0.9"}`)
	inDir(t, dir)
	f := useFake(t)
	f.err = errors.New("ssh: connection refused")
	captureStdout(t)
	if err := run([]string{"up"}); err == nil {
		t.Fatal("want the backend error")
	}
}

func TestLogs(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, `{"target":"root@10.0.0.9","name":"demo"}`)
	inDir(t, dir)
	f := useFake(t)
	if err := run([]string{"logs", "-f"}); err != nil {
		t.Fatal(err)
	}
	if len(f.logs) != 1 || f.logs[0] != "demo" || !f.follow[0] {
		t.Errorf("logs calls: %v %v", f.logs, f.follow)
	}
	if err := run([]string{"logs", "other"}); err != nil {
		t.Fatal(err)
	}
	if f.logs[1] != "other" || f.follow[1] {
		t.Errorf("logs calls: %v %v", f.logs, f.follow)
	}
}

func TestLsAndRm(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, `{"target":"root@10.0.0.9"}`)
	inDir(t, dir)
	f := useFake(t)
	if err := run([]string{"ls"}); err != nil {
		t.Fatal(err)
	}
	if f.lists != 1 {
		t.Errorf("list calls: %d", f.lists)
	}
	if err := run([]string{"rm", "demo"}); err != nil {
		t.Fatal(err)
	}
	if len(f.removed) != 1 || f.removed[0] != "demo" {
		t.Errorf("remove calls: %v", f.removed)
	}
	if err := run([]string{"rm"}); err != nil {
		t.Fatal(err)
	}
	if f.removed[1] != config.AppName(filepath.Base(dir)) {
		t.Errorf("remove with no name: %v", f.removed)
	}
}

func TestLogsRejectsAnUnknownFlag(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, `{"target":"root@10.0.0.9"}`)
	inDir(t, dir)
	useFake(t)
	if err := run([]string{"logs", "--nope"}); err == nil {
		t.Fatal("want a flag error")
	}
}

func TestLogsWithoutConfig(t *testing.T) {
	inDir(t, t.TempDir())
	useFake(t)
	if err := run([]string{"logs"}); err == nil {
		t.Fatal("want the config error")
	}
}

func TestLsWithoutConfig(t *testing.T) {
	inDir(t, t.TempDir())
	useFake(t)
	if err := run([]string{"ls"}); err == nil {
		t.Fatal("want the config error")
	}
}

func TestNewBackendIsTheSSHBackend(t *testing.T) {
	b := newBackend(&config.Config{Target: "u@h", SSHPort: 2222})
	vps, ok := b.(*backend.SSHVPS)
	if !ok {
		t.Fatalf("newBackend returned %T", b)
	}
	if vps.Cfg.Target != "u@h" {
		t.Errorf("config not passed through: %+v", vps.Cfg)
	}
}

func TestRmWithoutConfig(t *testing.T) {
	inDir(t, t.TempDir())
	useFake(t)
	if err := run([]string{"rm", "demo"}); err == nil {
		t.Fatal("want the config error")
	}
}

func TestAppForNeedsAName(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ÅÄ")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeConfig(t, dir, `{"target":"root@10.0.0.9"}`)
	if _, _, err := appFor(dir, ""); err == nil || !strings.Contains(err.Error(), "no app name") {
		t.Fatalf("err = %v", err)
	}
}

func TestReorder(t *testing.T) {
	got := reorder([]string{"host", "--domain", "x", "-f", "--port=22", "other"})
	want := []string{"--domain", "x", "-f", "--port=22", "host", "other"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("reorder = %v, want %v", got, want)
	}
}

func TestFirstArgOrStrOrInt(t *testing.T) {
	if firstArg(nil) != "" || firstArg([]string{"a", "b"}) != "a" {
		t.Error("firstArg")
	}
	if orStr("a", "b") != "a" || orStr("", "b") != "b" {
		t.Error("orStr")
	}
	if orInt(1, 2) != 1 || orInt(0, 2) != 2 {
		t.Error("orInt")
	}
}

func TestMultiFlag(t *testing.T) {
	var m multi
	if err := m.Set("A=1"); err != nil {
		t.Fatal(err)
	}
	if err := m.Set("B=2"); err != nil {
		t.Fatal(err)
	}
	if m.String() != "A=1,B=2" {
		t.Errorf("String = %q", m.String())
	}
}

func TestUsageMentionsTheCommands(t *testing.T) {
	for _, want := range []string{"sumo init", "sumo up", "sumo logs", "sumo ls", "sumo rm", "sslip.io"} {
		if !strings.Contains(usage, want) {
			t.Errorf("usage does not mention %q", want)
		}
	}
}
