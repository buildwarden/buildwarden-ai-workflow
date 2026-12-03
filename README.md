# buildwarden-ai-workflow

The BuildWarden loop: how BuildWarden's repositories are developed with AI
agents, and the one human, Jeff, who owns its gates. It holds the loop's
rules, its tool `wf`, its agents and skills, and, on the branch `queue`, its
state. (The repository's name is provisional.)

The loop was rebuilt here, simplified, from the one that lived in
[`buildwarden/buildwarden`](https://github.com/buildwarden/buildwarden) under
`tools/workflow`. This is the part of the componentization program's phase P1
that moves the loop out of the product repository. The old loop left the
product on 2026-12-02 in
[`buildwarden/buildwarden#174`](https://github.com/buildwarden/buildwarden/pull/174);
going back to it means reverting that pull request.

## The loop in one paragraph

An **item** is one YAML file: a brief, one work entry per repository, the
hosts it needs, questions, findings, and append-only marks, "step S passed (or
failed) at commit H". It has no phase and no stored list of steps: what is
owed next is computed from the file, the branch heads and GitHub. It starts
as an **idea**, a title that anyone may file, and nothing is built on it until
Jeff has scoped it. The steps are `design` (for a scoped item), `build`,
`validate/<host>` for the hosts the item names, `review` by a fresh agent on
the final diff, and `merge`, which is Jeff's. A mark stands until the branch
itself changes a path its step covers.

## What is here

| Path | Holds |
|---|---|
| [`LOOP.md`](LOOP.md) | every rule of the loop, each in one place |
| [`DESIGN.md`](DESIGN.md) | the design: the item file, the derivation, the configuration, what is provisional |
| [`API.md`](API.md) | `wf`'s packages and commands |
| `cmd/wf` and its packages | `wf`, the tool that derives what is owed and records marks |
| [`.claude/agents/`](.claude/agents/) | `design`, `build`, `review`: one step each |
| [`.claude/skills/`](.claude/skills/) | `scope`, `human`, `tick`, `native`: one kind of session each |
| `native/` | the scripts a native machine's schedule runs |
| [`docs/schedules.md`](docs/schedules.md) | the prompts of the cloud scheduled tasks |
| [`docs/history/`](docs/history/) | records, not guidance: `loop-overhaul.md`, the overhaul of the old loop that preceded this one, and `designs/`, the designs `buildwarden/buildwarden` archived: the record of the work the old loop designed, moved here on 2026-12-02 |
| [`docs/program/`](docs/program/) | the componentization program's design, `componentization.md`: where the program ends, its seams, its phases and their order. A product document, kept here while the program runs; it moves to `docs/history/designs/` when the program ends |
| [`loop-profile.yaml`](loop-profile.yaml) | this repository's own profile: its gates and the loop's authority paths |
| `budget/` | the size budgets, as a test that `make test` runs and that logs the counts (`go test -v ./budget`) |
| branch `queue` | `config.yaml`, `items/`, `evidence/`, `QUEUE.md` |

## Using it

Every session starts in a checkout of this repository at `origin/main`:

```bash
make build                                  # dist/wf, from this checkout
git worktree add -B queue .dev/queue origin/queue   # once
dist/wf validate
dist/wf status                              # every item's state, and what is Jeff's, in his agenda's order
```

Product repositories are clones under `.dev/checkouts/<owner>/<name>`; work
happens in worktrees under `.scratch/`.

| To | Run |
|---|---|
| bring Jeff's idea or bug in: save it for later, or scope it and design it with him | the `scope` skill |
| go through what waits on Jeff, in his agenda's order: merges, questions and design reviews, ideas to scope now | the `human` skill |
| run the loop once, unattended | the `tick` skill |
| validate on a native machine | the `native` skill, as `/native attended <machine>`; the machine's schedule runs it `unattended` |

## Developing it

```bash
make test     # includes the budgets
make lint     # go vet and golangci-lint
```

Changes land on `main` by pull requests Jeff merges. See
[`AGENTS.md`](AGENTS.md).

## License

Apache License 2.0; see [LICENSE](LICENSE).
