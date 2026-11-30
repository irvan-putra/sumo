// Package remote runs commands on the VPS over the system ssh client.
package remote

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// Runner runs a shell command on the server. stdin may be nil.
type Runner interface {
	Run(ctx context.Context, cmd string, stdin io.Reader) error
}

// SSH uses the user's ssh client, so keys, agents and password prompts work
// as they do for plain `ssh`. A control socket keeps one connection open, so
// a password is asked once per command.
type SSH struct {
	Target string
	Port   int
	Stdout io.Writer
	Stderr io.Writer
}

func (s SSH) args(cmd string) []string {
	sock := filepath.Join(os.TempDir(), fmt.Sprintf("sumo-ssh-%d-%s", os.Getuid(), safe(s.Target)))
	a := []string{
		"-o", "StrictHostKeyChecking=accept-new",
		"-o", "ControlMaster=auto",
		"-o", "ControlPath=" + sock,
		"-o", "ControlPersist=60",
	}
	if s.Port != 0 && s.Port != 22 {
		a = append(a, "-p", strconv.Itoa(s.Port))
	}
	return append(a, s.Target, cmd)
}

func safe(s string) string {
	out := []byte(s)
	for i, c := range out {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			out[i] = '_'
		}
	}
	return string(out)
}

func (s SSH) Run(ctx context.Context, cmd string, stdin io.Reader) error {
	c := exec.CommandContext(ctx, "ssh", s.args(cmd)...)
	c.Stdin = stdin
	c.Stdout = orDefault(s.Stdout, os.Stdout)
	c.Stderr = orDefault(s.Stderr, os.Stderr)
	return c.Run()
}

func orDefault(w io.Writer, d io.Writer) io.Writer {
	if w == nil {
		return d
	}
	return w
}
