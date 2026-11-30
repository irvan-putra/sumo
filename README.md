# sumo

A CLI that deploys a project onto [Sumopod](https://sumopod.com/) infrastructure: run `sumo up` in a project folder and get a live URL.

Live page: https://vanipy.com/sumo/

## Status

- Concept stage. Research on what Sumopod offers and how a CLI could deploy to it: [docs/recommendation.md](docs/recommendation.md).
- Prior art (open-source deploy tools, for reference): [docs/candidates.md](docs/candidates.md).
- Code: only a stub. `sumo up` prints that it is not implemented. Nothing deploys yet.
- Not affiliated with or endorsed by Sumopod. Everything here comes from Sumopod's public documentation, read on 30 Nov 2026.

```
go run ./cmd/sumo version
go run ./cmd/sumo up      # not implemented yet
```

## License

AGPL-3.0, following Irvan's stated preference for strong copyleft on new work. Easy to change while the repo is small.

---

Built with AI assistance (Instinct and others). Not everything has been reviewed by Irvan.
