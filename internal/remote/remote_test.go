package remote

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestArgsKeepOneConnectionOpen(t *testing.T) {
	s := SSH{Target: "u@10.0.0.9"}
	got := strings.Join(s.args("echo hi"), " ")
	for _, want := range []string{
		"-o StrictHostKeyChecking=accept-new",
		"-o ControlMaster=auto",
		"-o ControlPersist=60",
		"u@10.0.0.9 echo hi",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("args %q does not contain %q", got, want)
		}
	}
	if strings.Contains(got, " -p ") {
		t.Errorf("default port should not be passed: %q", got)
	}
	if s := (SSH{Target: "u@h", Port: 22}); strings.Contains(strings.Join(s.args("x"), " "), " -p ") {
		t.Error("port 22 should not be passed")
	}
	if got := strings.Join((SSH{Target: "u@h", Port: 2222}).args("x"), " "); !strings.Contains(got, "-p 2222") {
		t.Errorf("custom port missing: %q", got)
	}
}

func TestSafeStripsEverythingButLettersAndDigits(t *testing.T) {
	if got := safe("u@10.0.0.9"); got != "u_10_0_0_9" {
		t.Errorf("safe = %q", got)
	}
}

func TestOrDefault(t *testing.T) {
	var buf bytes.Buffer
	if orDefault(nil, os.Stdout) != os.Stdout {
		t.Error("nil writer should fall back")
	}
	if orDefault(&buf, os.Stdout) != &buf {
		t.Error("a set writer should be used")
	}
}

// TestRunUsesTheSystemSSH puts a fake `ssh` first on PATH, so the command
// line and the streams are checked without a network or a server.
func TestRunUsesTheSystemSSH(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$FAKE_SSH_LOG\"\ncat >> \"$FAKE_SSH_LOG\"\nexit ${FAKE_SSH_EXIT:-0}\n"
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	log := filepath.Join(dir, "log")
	t.Setenv("FAKE_SSH_LOG", log)

	var out, errOut bytes.Buffer
	s := SSH{Target: "u@h", Stdout: &out, Stderr: &errOut}
	if err := s.Run(context.Background(), "echo hi", strings.NewReader("payload")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	recorded := string(b)
	if !strings.Contains(recorded, "u@h") || !strings.Contains(recorded, "echo hi") {
		t.Errorf("ssh was called with %q", recorded)
	}
	if !strings.Contains(recorded, "payload") {
		t.Errorf("stdin was not passed to ssh: %q", recorded)
	}

	t.Setenv("FAKE_SSH_EXIT", "3")
	if err := s.Run(context.Background(), "echo hi", nil); err == nil {
		t.Fatal("a failing ssh should return an error")
	}
}

func TestRunFallsBackToTheProcessStreams(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\necho from-ssh\necho to-stderr >&2\n"
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	// No Stdout/Stderr set: the command writes to this process's streams.
	if err := (SSH{Target: "u@h"}).Run(context.Background(), "x", nil); err != nil {
		t.Fatal(err)
	}
}
