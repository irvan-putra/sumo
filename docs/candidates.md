# Prior art: open-source deploy tools

Checked 30 Nov 2026. Numbers come from the GitHub API on that day; "commits, last 30 days" counts commits since 31 Oct 2026 on the default branch. Stars and activity change daily.

| | Coolify | Dokploy | CapRover | Dokku |
|---|---|---|---|---|
| Repo | [coollabsio/coolify](https://github.com/coollabsio/coolify) | [Dokploy/dokploy](https://github.com/Dokploy/dokploy) | [caprover/caprover](https://github.com/caprover/caprover) | [dokku/dokku](https://github.com/dokku/dokku) |
| Stars / forks | 67.3k / 6.1k | 38.8k / 3.2k | 15.2k / 1.0k | 32.2k / 2.1k |
| Created | Jan 2021 | Apr 2024 | Oct 2017 | Jun 2013 |
| Latest release | v4.7.10 (28 Nov 2026) | v0.31.6 (30 Nov 2026) | v1.16.1 (18 Nov 2026) | v0.38.34 (30 Oct 2026) |
| Commits, last 30 days | 620 | 364 | 49 | 285 |
| Open issues (GitHub count, includes PRs) | 46 | 819 | 178 | 22 |
| License | Apache-2.0 | Apache-2.0 with a carve-out, see below | Apache-2.0 (file header; GitHub shows "Other") | MIT |
| Main language | PHP | TypeScript | TypeScript | Go (plus shell plugins) |
| Stack | Laravel, Livewire, Postgres, Redis, Docker | Next.js, tRPC, Drizzle, dockerode, ssh2 | Node, Docker Swarm, nginx | Docker, buildpacks, git push |
| UI | Web dashboard | Web dashboard | Web dashboard + CLI | CLI only (plugins add more) |
| Multi-server | Yes, over SSH | Yes (Docker Swarm, remote servers) | Yes (Swarm) | Single host by design |
| Has CLI/API | OpenAPI file in repo; separate Go CLI ([coolify-cli](https://github.com/coollabsio/coolify-cli), MIT) | OpenAPI file in repo; separate CLI ([Dokploy/cli](https://github.com/Dokploy/cli), MIT) | `caprover` CLI | The CLI is the product |

## Fork-ability notes

The question was whether to fork one of these instead of writing a CLI. The answer is no, see [recommendation.md](recommendation.md).

- **Coolify**: Apache-2.0, nothing the README says is paywalled ("Nothing is locked behind a paywall"). Biggest community, 360+ one-click services. But it is a large Laravel/Livewire app that changes about 20 commits a day. A fork would fall behind or turn into a permanent rebase.
- **Dokploy**: root `LICENSE.MD` is Apache-2.0 except any `/proprietary` directory, which is under a separate "source available" license that bars production use without a commercial agreement. I saw no `proprietary` directory at the repo root, `apps/` or `apps/dokploy/` on 30 Nov; I did not search deeper, so that is **unverified**. The repo also has a `TERMS_AND_CONDITIONS.md` I did not read. A company-run project with a stated carve-out is the riskiest base to fork.
- **CapRover**: Apache-2.0, mature, but only 49 commits in 30 days and a Swarm + nginx design from 2017. A fork would inherit that age.
- **Dokku**: MIT, tiny, CLI-first, closest to the `sumo up` idea ("Docker powered mini-Heroku", its README says). Single host only. Plugins are the extension point, so forking is rarely needed.

## Building blocks if building

- [Railpack](https://github.com/railwayapp/railpack): MIT, Go, builds an image from source with no Dockerfile. 1.3k stars, pushed 30 Nov 2026.
- [Nixpacks](https://github.com/railwayapp/nixpacks): MIT, Rust, 3.6k stars, last push 2 Oct 2026 (quieter than Railpack).
- [Kamal](https://github.com/basecamp/kamal): MIT, Ruby, 14.8k stars. Deploys containers over SSH with zero-downtime proxying, no control plane. A good reference for the "no dashboard" approach.
- [piku](https://github.com/piku/piku): MIT, Python, 6.6k stars, git push to a plain Linux box, last push 4 Sep 2026.

## Sources

- https://api.github.com/repos/coollabsio/coolify , /Dokploy/dokploy , /caprover/caprover , /dokku/dokku (stars, forks, license field, language, dates), plus `/releases/latest` and `/commits?since=2026-10-31` for each
- https://raw.githubusercontent.com/coollabsio/coolify/v4.x/TECH_STACK.md and `composer.json`
- https://raw.githubusercontent.com/coollabsio/coolify/v4.x/README.md
- https://raw.githubusercontent.com/Dokploy/dokploy/canary/LICENSE.MD , `LICENSE_PROPRIETARY.md`, `README.md`, `apps/dokploy/package.json`
- https://raw.githubusercontent.com/caprover/caprover/master/README.md and `LICENSE`
- https://raw.githubusercontent.com/dokku/dokku/master/README.md
- GitHub API for railpack, nixpacks, kamal, piku, coolify-cli, Dokploy/cli

Not verified: real-world deploy speed of any of these, Coolify's build tool defaults, Dokploy's build tool list.
