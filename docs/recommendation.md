# Sumopod as the backend

Written 30 Nov 2026 from Sumopod's public docs. Route 1 was chosen by Irvan; the code for it exists but has not been run on a real server.

## What Sumopod offers (documented)

Source: https://docs.sumopod.com/introduction

- Account by Google or email code. Billing is a prepaid balance topped up from the dashboard (presets 50.000, 100.000, 200.000).
- **Apps (Services)**: pick a template, a name, a region and a package, review the cost, click Deploy. Templates seen in the docs: n8n, Hermes, QwenPaw. Reached afterwards at a service URL.
- **VPS**: IP, username and password, reachable by SSH or a web console.
- Also listed: AI (OpenAI-compatible API with keys), databases, email SMTP, domains, object storage, "API services".

Source: https://docs.sumopod.com/guides/services/configure-app

- An existing app has a Configuration tab where the Docker image/version and the environment variables can be edited, and a "Recent Deployments" history. Both edits are flagged "Advanced users only".

## What I could not find

- A public API or CLI for creating or updating Apps or VPS. The public docs describe the dashboard only. A page at https://api-services-docs.sumopod.com/ exists, but it did not render in my fetch, so I do not know what it covers (unverified).
- Whether Sumopod's terms allow driving the dashboard automatically. Terms page: https://sumopod.com/terms (not reviewed for this).
- Whether Apps can run an arbitrary Docker image or only template images.

## Three ways a CLI could deploy to Sumopod

| Route | How | Works today | Risk |
|---|---|---|---|
| 1. VPS + SSH | Buy a Sumopod VPS once. `sumo init` installs Docker and a reverse proxy. `sumo up` builds and ships over SSH. | Yes, uses only documented access | Costs a VPS; Sumopod is then just the host, so little is Sumopod-specific |
| 2. Apps via the dashboard's own web API | Drive whatever the dashboard calls to set the Docker image and env vars, then redeploy | Unknown, needs inspection while signed in | Undocumented, can break without notice, terms unchecked |
| 3. An official Sumopod API/CLI | Sumopod exposes deploy endpoints and tokens | Not found | Depends on Sumopod |

## Recommendation

Build a thin CLI in Go and start with **route 1**, because it needs nothing that Sumopod has not documented. Keep the backend behind one interface so route 2 or 3 can be added if an API turns out to exist.

Proposed commands: `sumo init <host>`, `sumo up`, `sumo logs`, `sumo ls`, `sumo rm`. Builds: [Railpack](https://github.com/railwayapp/railpack) (MIT) when there is no Dockerfile. On the server: Docker plus a reverse proxy; Dokku (MIT) is the ready-made option, see [candidates.md](candidates.md). Go and the command names are suggestions, not decisions.

Forking an open-source platform (Coolify, Dokploy, CapRover) is not recommended: they are dashboards and control planes, and the CLI is the part that is missing. Reasons and numbers are in [candidates.md](candidates.md).

## Open questions for Irvan

1. Does he have a Sumopod account and balance, and is a test VPS or App approved as spend?
2. VPS (route 1) or Apps (route 2)? Apps looks closer to "just `sumo up`" but nothing documented supports it.
3. Is it acceptable to inspect the dashboard's own web calls from a signed-in account, after checking Sumopod's terms, to learn whether route 2 is possible?
4. License (AGPL-3.0 now), language (Go) and command name (`sumo up`).
