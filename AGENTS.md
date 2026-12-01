# AGENTS.md

Context for AI agents working in this repository.

This is the BuildWarden loop (`buildwarden/buildwarden-ai-workflow`), a component of the
componentization program. Its design, and the standards it follows until it
has its own, live in
[`buildwarden/buildwarden`](https://github.com/buildwarden/buildwarden):

- the program: `docs/design/componentization.md` and
  `docs/design/program-north-star.md`;
- the standards: `docs/development/README.md`;
- the Loop Contract (LOOP-01 to LOOP-09), the rules the development loop runs
  under in every repository it works in: `docs/development/loop-contract.md`,
  until it moves to
  [`buildwarden/buildwarden-ai-workflow`](https://github.com/buildwarden/buildwarden-ai-workflow), the
  loop's repository.

This repository is not adopted yet: it has no loop profile (PROFILE-01) until
its phase starts.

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

- `program/componentization` is the program trunk. It is not a trunk: it moves only by
  merged pull requests, and no agent pushes to it directly, force-pushes it or
  deletes it.
- Never push `main`, force-push, or delete a remote branch (FLOW-16, FLOW-17).
- Agent sessions are recorded only to `buildwarden/buildwarden-sessions` (FLOW-18):
  `.entire/settings.json` names it, and the `sessions-private` check enforces
  it.
