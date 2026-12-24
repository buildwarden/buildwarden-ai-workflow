# AGENTS.md

Context for AI agents working in this repository.

This is the BuildWarden loop (`buildwarden/buildwarden-ai-workflow`): the
rules, the tool, the agents and the skills that develop BuildWarden's
repositories. It is a component of the componentization program, and how
BuildWarden is developed is its whole scope: nothing here says what BuildWarden
does, and no product repository's code or checks are imported here.

## Where things are

| You need | Read |
|---|---|
| The loop's rules, every one | [`LOOP.md`](LOOP.md) |
| Why the loop has this shape; the item file, the derivation, the configuration | [`DESIGN.md`](DESIGN.md) |
| The Go layout of `wf` and its commands | [`API.md`](API.md) |
| A step's procedure | [`.claude/agents/`](.claude/agents/): `design`, `build`, `review` |
| A session's procedure | [`.claude/skills/`](.claude/skills/): `scope` and `human` (sittings with Jeff), `tick` (an unattended run), `native` (a native machine) |
| The prompts of the scheduled tasks that start a run | [`docs/schedules.md`](docs/schedules.md) |
| The queue: items, notes, designs, evidence, `config.yaml`, `QUEUE.md` | the orphan branch `queue`, checked out at `.dev/queue` |
| The componentization program's design: where it ends, the seams, the phases and their order | [`docs/program/componentization.md`](docs/program/componentization.md), while the program runs |
| Designs of past work, as records | [`docs/history/designs/`](docs/history/designs/) |
| A product repository's own standards | that repository's `AGENTS.md`, in its clone under `.dev/checkouts/<owner>/<name>` |

## Principles

The Zen of Python (`python -m this`) is the standard for everything here,
whatever the language: BuildWarden's code and interfaces first, and the code
and rules that drive its development as well. Where a choice is open, three
readings of it decide most cases:

- **Simple, flat and explicit.** One obvious way to do a thing; a special
  case is not a reason for a new rule or a new path; if it is hard to
  explain, it is the wrong design.
- **Componentization is namespacing.** Each component, repository and rule
  owns one scope, and unrelated scopes do not leak into one another. How
  BuildWarden is developed is a separate scope from what BuildWarden does.
- **Explicit configuration, with reasonable defaults.** Behaviour comes from
  what is configured or from a documented default. Nothing compensates
  silently for what was not configured: report or refuse instead, so the
  outcome is predictable.

## Working here

- A loop session starts at `origin/main`, runs `make build` and uses
  `dist/wf`. It follows `LOOP.md`; start with its "Never".
- A change to this repository is an item like any other, on a feature branch,
  merged by Jeff (`LOOP.md`, "Changing the loop"). A rule has one home, in
  `LOOP.md`; an agent or skill file is procedure and states none.
- Before pushing: `make test` and `make lint`. `make test` includes the size
  budgets (`budget/`): `LOOP.md` 513 lines, each agent or skill file 160,
  `docs/` 160 (not `docs/history/`, a record, or `docs/program/`), `wf` 6,500 lines of Go outside its tests. A limit is a brake,
  not a target: never cut guidance to fit one; new process raises it in the
  same change, which says so.
- CI does not run on macOS, where the native scripts and `wf` also run: the host
  `macos-any`, which this repository's profile requires, runs `make build` and
  `make test` on a Mac, each exiting 0.
- Never push `main` or a program trunk, force-push, or delete a remote
  branch. `main` and `program/componentization` move only by merged pull
  requests. The `queue` branch is pushed only by `wf`.
