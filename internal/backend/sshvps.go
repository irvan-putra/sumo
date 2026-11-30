package backend

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/irvan-putra/sumo/internal/archive"
	"github.com/irvan-putra/sumo/internal/config"
	"github.com/irvan-putra/sumo/internal/remote"
)

// SSHVPS deploys to a plain Linux VPS: Docker, Caddy for HTTPS routing,
// BuildKit and Railpack for builds that need no Dockerfile.
type SSHVPS struct {
	Cfg    *config.Config
	Runner remote.Runner
	Log    io.Writer
}

const sudoLine = `SUDO=""; [ "$(id -u)" = 0 ] || SUDO=sudo`

// ShQuote single-quotes s for a POSIX shell.
func ShQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func (b *SSHVPS) logf(f string, a ...any) {
	if b.Log != nil {
		fmt.Fprintf(b.Log, f+"\n", a...)
	}
}

func (b *SSHVPS) script(body string) string {
	return "bash -s <<'SUMO_EOF'\nset -eu\n" + sudoLine + "\n" + body + "\nSUMO_EOF\n"
}

// InitScript prepares a fresh server. Safe to run again.
func InitScript() string {
	return `command -v docker >/dev/null 2>&1 || curl -fsSL https://get.docker.com | $SUDO sh
$SUDO docker network inspect sumo >/dev/null 2>&1 || $SUDO docker network create sumo >/dev/null
$SUDO mkdir -p /srv/sumo/caddy/sites /srv/sumo/apps
printf 'import /etc/caddy/sites/*.caddy\n' | $SUDO tee /srv/sumo/caddy/Caddyfile >/dev/null
if ! $SUDO docker inspect sumo-caddy >/dev/null 2>&1; then
  $SUDO docker run -d --name sumo-caddy --restart unless-stopped --network sumo \
    -p 80:80 -p 443:443 -v /srv/sumo/caddy:/etc/caddy -v sumo_caddy_data:/data caddy:2 >/dev/null
fi
if ! $SUDO docker inspect sumo-buildkit >/dev/null 2>&1; then
  $SUDO docker run -d --privileged --restart unless-stopped --name sumo-buildkit moby/buildkit >/dev/null
fi
command -v railpack >/dev/null 2>&1 || curl -sSL https://railpack.com/install.sh | $SUDO sh
echo "sumo: server ready"`
}

func (b *SSHVPS) Init(ctx context.Context, o InitOptions) error {
	b.logf("Preparing %s (Docker, Caddy, BuildKit, Railpack). This can take a few minutes on a new server.", b.Cfg.Target)
	return b.Runner.Run(ctx, b.script(InitScript()), nil)
}

func appDir(name string) string { return "/srv/sumo/apps/" + name }

// UpScript builds the new image, swaps the container, and rolls back if the
// new container does not stay running. Names must already be sanitized.
func UpScript(name string, port int, host string, env []string) string {
	var e strings.Builder
	e.WriteString(fmt.Sprintf(" -e PORT=%d", port))
	for _, kv := range env {
		e.WriteString(" -e " + ShQuote(kv))
	}
	return fmt.Sprintf(`NAME=%[1]s
HOST=%[3]s
TAG="sumo-$NAME:$(date +%%s)"
cd /srv/sumo/apps/$NAME/src
if [ -f Dockerfile ]; then
  $SUDO docker build -t "$TAG" .
else
  $SUDO env BUILDKIT_HOST=docker-container://sumo-buildkit railpack build --name "$TAG" .
fi
$SUDO docker rm -f "sumo-$NAME-old" >/dev/null 2>&1 || true
HAD_OLD=0
if $SUDO docker inspect "sumo-$NAME" >/dev/null 2>&1; then
  $SUDO docker rename "sumo-$NAME" "sumo-$NAME-old"; HAD_OLD=1
fi
$SUDO docker run -d --name "sumo-$NAME" --network sumo --restart unless-stopped --label sumo.app="$NAME"%[2]s "$TAG" >/dev/null
sleep 3
if [ "$($SUDO docker inspect -f '{{.State.Running}}' "sumo-$NAME")" != "true" ]; then
  echo "sumo: new container is not running, rolling back. Last logs:" >&2
  $SUDO docker logs --tail 30 "sumo-$NAME" >&2 || true
  $SUDO docker rm -f "sumo-$NAME" >/dev/null 2>&1 || true
  [ "$HAD_OLD" = 1 ] && $SUDO docker rename "sumo-$NAME-old" "sumo-$NAME"
  exit 1
fi
$SUDO docker rm -f "sumo-$NAME-old" >/dev/null 2>&1 || true
printf '%%s {\n  reverse_proxy sumo-%%s:%[4]d\n}\n' "$HOST" "$NAME" | $SUDO tee "/srv/sumo/caddy/sites/$NAME.caddy" >/dev/null
$SUDO docker exec sumo-caddy caddy reload --config /etc/caddy/Caddyfile
echo "sumo: live at https://$HOST"`, ShQuote(name), e.String(), ShQuote(host), port)
}

func (b *SSHVPS) Up(ctx context.Context, o UpOptions) (UpResult, error) {
	base, err := b.Cfg.BaseDomain()
	if err != nil {
		return UpResult{}, err
	}
	host := o.Name + "." + base
	var buf bytes.Buffer
	n, err := archive.Pack(o.Dir, &buf)
	if err != nil {
		return UpResult{}, err
	}
	b.logf("Uploading %d files (%d KB)...", n, buf.Len()/1024)
	d := appDir(o.Name)
	prep := fmt.Sprintf(`bash -c '%s; $SUDO rm -rf %s/src && $SUDO mkdir -p %s/src && $SUDO tar -xzf - -C %s/src'`, sudoLine, d, d, d)
	if err := b.Runner.Run(ctx, prep, &buf); err != nil {
		return UpResult{}, fmt.Errorf("upload: %w", err)
	}
	b.logf("Building and starting %s...", o.Name)
	if err := b.Runner.Run(ctx, b.script(UpScript(o.Name, o.Port, host, o.Env)), nil); err != nil {
		return UpResult{}, fmt.Errorf("deploy: %w", err)
	}
	return UpResult{URL: "https://" + host}, nil
}

func (b *SSHVPS) Logs(ctx context.Context, name string, follow bool) error {
	f := ""
	if follow {
		f = " -f"
	}
	return b.Runner.Run(ctx, b.script(fmt.Sprintf(`$SUDO docker logs --tail 100%s %s`, f, ShQuote("sumo-"+name))), nil)
}

func (b *SSHVPS) List(ctx context.Context) error {
	return b.Runner.Run(ctx, b.script(`$SUDO docker ps -a --filter label=sumo.app --format 'table {{.Label "sumo.app"}}\t{{.Status}}\t{{.Image}}'`), nil)
}

func (b *SSHVPS) Remove(ctx context.Context, name string) error {
	return b.Runner.Run(ctx, b.script(fmt.Sprintf(`NAME=%s
$SUDO docker rm -f "sumo-$NAME" >/dev/null 2>&1 || true
$SUDO rm -f "/srv/sumo/caddy/sites/$NAME.caddy"; $SUDO rm -rf "/srv/sumo/apps/$NAME"
$SUDO docker exec sumo-caddy caddy reload --config /etc/caddy/Caddyfile
echo "sumo: removed $NAME"`, ShQuote(name))), nil)
}
