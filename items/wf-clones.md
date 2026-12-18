# wf-clones

## What and why

`QUEUE.md` showed items as "unknown | see Notes" whenever the session that
last wrote it had no clone of a repository `config.yaml` lists: only the
scheduled tick's prompt told a run to clone what `wf` names as missing.
`wf clones` now prints the clone command for each such repository, the tick
skill's Set up (which the sittings follow) runs it with `dist/wf clones | sh`,
and `LOOP.md` states the rule in one place.

## Decided by Jeff

- The shape (2026-12-18): every session's Set up clones every repository
  `config.yaml` lists that has none, plus one `LOOP.md` line, and `wf` gets a
  command that prints the missing clone commands, with its tests.

## Decided without Jeff

- `wf clones` prints nothing and exits 0 when every clone is there, not exit
  3 with a reason line: its output is run as a shell script, so it holds
  commands alone. Repository names are safe to run: `config.yaml` validation
  allows only `<owner>/<name>` of letters, digits, `_`, `.` and `-`.
- The command text has one home, `repo.CloneCommand`, which `repo.At`'s
  "no clone of ..." error now uses too.
- A native machine is left out of the rule: its clones are its owner's
  (the native skill). Its wrapper does not run `wf clones`, and an attended
  native session does the tick's Set up all but `dist/wf clones | sh`.
- `docs/schedules.md` is unchanged: the scheduled tick's prompt still says to
  clone what `wf` names as missing, now redundant but harmless, and the
  morning summary still parses `wf status`; both prompts are pasted in by
  Jeff, so changing them would cost him a paste for no change in behaviour.
