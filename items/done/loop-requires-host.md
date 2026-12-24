# loop-requires-host

## What and why

A host's run was owed only when an item named the host, so with the macOS jobs
out of CI an item that forgot `macos-any` would merge untested on a Mac, and
nothing would say so. A profile now lists the hosts it requires
(`native.required`), and `wf mark ITEM build pass` adds each one that a changed
path can reach to the item. The three repositories' profiles require
`macos-any`, and buildwarden-ai-workflow's own macOS job leaves CI.

What it saves: nobody has to remember the Mac on each item, and GitHub's
cancelled Mac jobs (42 of 126 since 2026-12-17) no longer stop work.

## Decided by Jeff

- The brief, on a card, 2026-12-24: https://claude.ai/artifact/VEUxhv5E8R4MfH8zLxjgvi.
  It includes the Mac's clone of buildwarden-ai-workflow and its line in
  `config.yaml`.

## Decided without Jeff

- The build mark writes the required host on the item, as it raises a trigger
  from the changed paths, instead of deriving it each time: every later step
  reads one list, the item's `hosts`.
- A host once added stays, though a later change no longer reaches it.
- A fix for a red trunk owes the run too: it is an ordinary item from its build
  mark on.
- The build mark is refused when no machine can take the required host for the
  item's repositories, and names what `config.yaml` lacks.
- `LOOP.md`'s budget goes from 510 to 513 lines for the new rule.
- buildwarden-ai-workflow's text files and workflows do not owe the run: what
  a test reads of them it reads the same on Linux.
- The first Mac run failed in `TestTick`, on `main` too: the tick script found
  Homebrew's `claude` before the test's fake. The test changed, not the script,
  so the real scheduled ticks look for `claude` as before.

## Merge order

buildwarden-ai-workflow first: a `wf` without this change refuses the new
profile key, so a session started before that merge stops reading the other two
profiles once they merge, until it starts again at `origin/main`.
