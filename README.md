# sumo

A CLI that deploys a project onto [Sumopod](https://sumopod.com/) infrastructure: run `sumo up` in a project folder and get a live URL.

Live page: https://vanipy.com/sumo/

## Use (planned flow)

```
go build -o sumo ./cmd/sumo
sumo init root@<vps-ip>          # installs Docker, Caddy, BuildKit, Railpack on the VPS; writes sumo.json
sumo up                          # packs this folder, builds, swaps the container, prints the URL
sumo logs -f | sumo ls | sumo rm
```

How `sumo up` works: it uploads the folder over ssh, builds with the folder's Dockerfile or else with [Railpack](https://railpack.com/), starts the new container next to the old one, rolls back if it does not stay running, then adds a Caddy route so the app is served over HTTPS at `<name>.<ip-with-dashes>.sslip.io` (or `<name>.<your-domain>` with `--domain`). Auth is whatever your `ssh` already does. Apps must listen on `$PORT` (default 3000).

Known limits: one server, no zero-downtime guarantee beyond the quick swap, no env file support yet (`--env K=V` only), the default sslip.io hostnames depend on a shared public DNS service, and Railpack's local-image output on the server is assumed from its docs, not yet confirmed.


## Roadmap

### Status


- Early stage. Research on what Sumopod offers and how a CLI could deploy to it: [docs/recommendation.md](docs/recommendation.md).
- Prior art (open-source deploy tools, for reference): [docs/candidates.md](docs/candidates.md).
- Code (v0.1.0): the SSH backend is written and unit-tested with a fake server connection. It has **not** been run against a real server yet, so treat every command as untested until it has.
- Not affiliated with or endorsed by Sumopod. Everything here comes from Sumopod's public documentation, read on 30 Nov 2026.

- [#1 Run sumo against a real server once, and keep the transcript](https://github.com/irvan-putra/sumo/issues/1)
- [#1 Run sumo against a real server once, and keep the transcript](https://github.com/irvan-putra/sumo/issues/1)
- [#2 Record the coverage point: the Go profile is measured and thrown away](https://github.com/irvan-putra/sumo/issues/2)

## License

AGPL-3.0, following Irvan's stated preference for strong copyleft on new work. Easy to change while the repo is small.

---

Built with AI assistance (Instinct and others). Not everything has been reviewed by Irvan.
