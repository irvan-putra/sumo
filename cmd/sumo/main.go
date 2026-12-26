// sumo deploys a project to a Sumopod VPS over SSH.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/irvan-putra/sumo/internal/backend"
	"github.com/irvan-putra/sumo/internal/config"
	"github.com/irvan-putra/sumo/internal/remote"
)

const version = "0.1.0"

const usage = `sumo: deploy a project to your Sumopod VPS

  sumo init user@host [--domain example.com] [--ssh-port N]   prepare the server, write sumo.json
  sumo up [--name n] [--port 3000] [--env K=V ...]            build and deploy the current folder
  sumo logs [-f] [name]                                       show app logs
  sumo ls                                                     list apps on the server
  sumo rm [name]                                              remove an app
  sumo version

The server needs Linux, root or sudo, and ports 80/443 open. Auth is plain ssh
(key or password prompt). Without --domain the app lives at
<name>.<ip-with-dashes>.sslip.io, which only works for an IPv4 target.
`

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "sumo:", err)
		os.Exit(1)
	}
}

// newBackend is a variable so a test can put a fake in its place: the real
// one opens ssh to the server, which no test should do.
var newBackend = func(c *config.Config) backend.Backend {
	return &backend.SSHVPS{Cfg: c, Runner: remote.SSH{Target: c.Target, Port: c.SSHPort}, Log: os.Stderr}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Print(usage)
		return nil
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cwd, _ := os.Getwd()
	switch args[0] {
	case "version", "--version":
		fmt.Println("sumo", version)
	case "help", "-h", "--help":
		fmt.Print(usage)
	case "init":
		fs := flag.NewFlagSet("init", flag.ContinueOnError)
		domain := fs.String("domain", "", "base domain with wildcard DNS to the VPS")
		port := fs.Int("ssh-port", 22, "ssh port")
		rest := reorder(args[1:])
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if fs.NArg() != 1 {
			return fmt.Errorf("usage: sumo init user@host [--domain d]")
		}
		c := &config.Config{Target: fs.Arg(0), Domain: *domain, SSHPort: *port}
		if _, err := c.BaseDomain(); err != nil {
			return err
		}
		if err := newBackend(c).Init(ctx, backend.InitOptions{Domain: *domain}); err != nil {
			return err
		}
		return c.Save(cwd)
	case "up":
		c, err := config.Load(cwd)
		if err != nil {
			return err
		}
		fs := flag.NewFlagSet("up", flag.ContinueOnError)
		name := fs.String("name", c.Name, "app name (default: folder name)")
		port := fs.Int("port", orInt(c.Port, 3000), "port the app listens on")
		var env multi
		fs.Var(&env, "env", "KEY=VALUE, repeatable")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		n := config.AppName(orStr(*name, filepath.Base(cwd)))
		if n == "" {
			return fmt.Errorf("could not derive an app name, pass --name")
		}
		start := time.Now()
		res, err := newBackend(c).Up(ctx, backend.UpOptions{Name: n, Port: *port, Dir: cwd, Env: env})
		if err != nil {
			return err
		}
		fmt.Printf("%s (%s)\n", res.URL, time.Since(start).Round(time.Second))
	case "logs":
		fs := flag.NewFlagSet("logs", flag.ContinueOnError)
		follow := fs.Bool("f", false, "follow")
		if err := fs.Parse(reorder(args[1:])); err != nil {
			return err
		}
		c, n, err := appFor(cwd, fs.Arg(0))
		if err != nil {
			return err
		}
		return newBackend(c).Logs(ctx, n, *follow)
	case "ls":
		c, err := config.Load(cwd)
		if err != nil {
			return err
		}
		return newBackend(c).List(ctx)
	case "rm":
		c, n, err := appFor(cwd, firstArg(args[1:]))
		if err != nil {
			return err
		}
		return newBackend(c).Remove(ctx, n)
	default:
		return fmt.Errorf("unknown command %q (try `sumo help`)", args[0])
	}
	return nil
}

func appFor(cwd, arg string) (*config.Config, string, error) {
	c, err := config.Load(cwd)
	if err != nil {
		return nil, "", err
	}
	n := config.AppName(orStr(arg, orStr(c.Name, filepath.Base(cwd))))
	if n == "" {
		return nil, "", fmt.Errorf("no app name")
	}
	return c, n, nil
}

// reorder moves flags before positionals so `init host --domain x` works.
func reorder(a []string) []string {
	var fl, pos []string
	for i := 0; i < len(a); i++ {
		if strings.HasPrefix(a[i], "-") {
			fl = append(fl, a[i])
			if !strings.Contains(a[i], "=") && a[i] != "-f" && i+1 < len(a) && !strings.HasPrefix(a[i+1], "-") {
				fl = append(fl, a[i+1])
				i++
			}
		} else {
			pos = append(pos, a[i])
		}
	}
	return append(fl, pos...)
}

func firstArg(a []string) string {
	if len(a) > 0 {
		return a[0]
	}
	return ""
}
func orStr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
func orInt(a, b int) int {
	if a != 0 {
		return a
	}
	return b
}
