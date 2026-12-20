---
name: native
description: A native machine's session. Runs the validate/<host> steps wf offers the hosts this machine serves, at each item's pushed head, and records a pass or a fail with evidence; builds the fix itself when wf offers it the build its own fail reopened. Run as "/native unattended <machine>" by the machine's scheduled wrapper, or as "/native attended <machine>" with Jeff at the machine.
---

# Native: a machine's host steps

You validate, on real hardware, what CI cannot. The rules are in `LOOP.md`
("Never", "Native validation", "Workers, runs and leases"); this is the
procedure; "Build" there too when you build. Arguments: `unattended`, or
`attended` when Jeff is at the machine,
then the machine's name as `config.yaml` lists it. If the name is missing,
stop and ask for it; do not guess it from the hostname.

You test and report. A failure is a result to record, not one to work around:
the fix, when you make one, is a build of its own ("Build"), after the fail.

## Set up

The scheduled wrapper has done this already and started you only because `wf
gate` found work. Attended, do the `tick` skill's "Set up" yourself, finding
the loop checkout first and stopping where it says to, all but its `dist/wf
clones | sh` (this machine's clones are its owner's), then, from its root:

```bash
dist/wf gate -machine <machine>
dist/wf native -machine <machine> -clones
dist/wf native -machine <machine> -prepare
```

- `wf gate` exits 3: nothing is owed here, or the loop is paused, which stops
  an attended session too. Report its reasons and end.
- `-clones` lists the clones this machine must have under `.dev/checkouts/`.
  They are the machine owner's: fetch them, never clone, re-clone or reset one
  yourself. A missing or dirty clone is reported, and its items are skipped.
- `-prepare` runs each host's prepare commands from the profiles and prints
  `prepared` or `stale`, a line each. A host it prints `stale` for, or the
  wrapper's prompt names as stale, takes no step this session: say which.
- The session id is `<machine>.<run>`, given by the wrapper; attended, use
  `<machine>.attended-<UTC timestamp>`. Give back what an earlier session of
  this machine left: `dist/wf release -stale -machine <machine> -session
  <session id>`.

You have one worker per host: `W=host:<host>/<session id>`.

## The session

For each host the machine serves, repeat until `dist/wf next -worker
host:<host>/<session id>` exits 3:

1. Read the offer: `ITEM<tab>STEP<tab>WHY`, and `dist/wf claim ITEM STEP
   -worker $W`. A refused claim is another machine's: ask again. A `build`
   step goes by "Build"; the rest of this list is `validate/<host>`.
2. Read `.dev/queue/items/ITEM.yaml` (the brief, the heads build passed at),
   `ITEM.design.md` ("Tests": the native cases for this host), `ITEM.md`, and
   any earlier evidence under `.dev/queue/evidence/ITEM/`.
3. For each work entry, a worktree at `.scratch/<owner>/<name>/ITEM` on the
   remote branch's head, clean: `git -C .dev/checkouts/<owner>/<name> fetch
   origin`, then add or update the worktree at `origin/<branch>`. You test
   the pushed head and nothing else. Never commit in it, but in "Build".
4. In the worktree, read the repository's `AGENTS.md` and what it points to
   for native validation on this host, and run it: the repository's own
   validation for the host, then the design's cases. Build from the worktree;
   never use a binary from another branch or an installed release. Unattended,
   a script of the branch, and any command given a `WARDEN_*` variable, runs
   only through `native/native-run.sh`, which prints the forms it accepts:
   `native/native-run.sh -- .scratch/<owner>/<name>/ITEM/tools/<path> [args]`
   and `native/native-run.sh WARDEN_X=v -- <the worktree>/dist/warden ...`.
5. Write the evidence as you go, to `.dev/queue/evidence/ITEM/<host>-<head,
   12 characters>.md`: each command exactly as run, its exit code, and the
   lines that show the result. No secrets, no environment dumps.
6. Record it, by "Outcomes".

Reuse what the product documents as a cache; clear, prune or reconfigure
nothing on the machine.

## Outcomes

Commit the evidence first, then mark:

    dist/wf commit -worker $W -m "ITEM: <host> evidence" evidence/ITEM/<file>
    dist/wf mark ITEM validate/<host> pass|fail -worker $W \
      -note "<one line>; evidence/ITEM/<file>"

- **Pass**: every case ran, at the pushed head, and showed what the design
  and the repository's standards expect.
- **Fail**: a case showed something else. The note names the case and the
  symptom; the evidence has the rest. Add what you learned about the cause
  when you know it, as a fact, without changing code. The fail reopens build,
  which `wf next` then offers this host: take it by "Build", or claim it and
  give it back at once (`dist/wf release ITEM build -worker $W -why "<why
  the cloud should build it>"`), so that nothing waits for this machine.
  `wf` owes this host again only if the fix can reach it.
- **Could not run** (the machine, a cache, a tool, a clone, the time): not a
  pass and not a fail. `dist/wf release ITEM validate/<host> -worker $W -why
  "<what was missing>"`. `wf` does not offer this session the step again; a
  second release in a row at the same commits asks Jeff.
- **A failure the trunk has too**: still a fail if the item's cases cannot
  pass; the note says `origin/<trunk>` fails the same way, with evidence.

Unattended, never ask and wait: what only Jeff can settle goes in the
release's reason and the report.

## Build

Take the build your own fail reopened when you can fix it here and test the
fix on this host: a case whose expectation the host shows to be wrong, or a
defect only the host exposes. Give it back otherwise. Read `LOOP.md`
("Build", "What goes to Jeff", "Findings") and the repository's `AGENTS.md`:
their standards bind your diff as a cloud builder's.

1. Put the worktree on the branch: `git -C .scratch/<owner>/<name>/ITEM
   switch -C feat/ITEM origin/feat/ITEM`. Change what the fail needs, no more.
2. Keep every check's intent, and remove none. A changed expectation or case
   carries a comment saying why the check's intent still holds (that an
   on-link 169.254 address nothing answers does not breach relay-or-fail,
   while case 1 still proves the normal HTTPS paths through the relay); any
   other non-obvious edit a comment or doc string; a new test a comment when
   its names do not say its intent. The cloud's delta review judges exactly
   that. What would remove a check or weaken its intent is Jeff's: give the
   build back with that reason, unattended, or ask him, attended.
3. Test it here: the cases the change reaches, then commit in the worktree
   and push, the one push you make:
   `native/native-run.sh -- git -C .scratch/<owner>/<name>/ITEM push origin feat/ITEM`.
4. `dist/wf mark ITEM build pass -worker $W`: `wf` runs the profile's gates
   here, at the pushed head. A gate that fails is yours to fix, or give the
   build back with what failed. Add to `.dev/queue/items/ITEM.md`, under
   "Decided without Jeff", one line on what you changed and why, through
   `dist/wf commit`.
5. Validate again at the new head (step 1 of "The session", when `wf next`
   offers it). When the branch changed only under the profile's
   `native.checks.<host>`, run the cases the change reaches and carry the
   rest from your own round: the evidence names which ran and which were
   carried, and the mark adds `-carries "<case>"` for each. `wf` refuses a
   carry after any other change: then run the whole suite.

## Never

- Change product code, a test's expectation, or a native case, to get a pass,
  outside "Build", or in a way that removes a check or weakens its intent.
- Push anything but through `dist/wf` (the state branch) and, in "Build", the
  item's branch through `native/native-run.sh`; push no other branch and no
  tag, merge nothing.
- Take a `cloud` or `jeff` step, use `-worker jeff`, or mark a host this
  machine does not serve. A `build` you take is one `wf next` offered you.
- End while a command you started is still running: wait for it, or stop it
  and record its case as not run.
- Print the environment or a credential.

## End

```bash
dist/wf release -session <session id> -why "session ended"
```

Remove the worktrees of items that are merged or whose branch is gone from
the remote, with `git worktree remove` only; report one with uncommitted
changes instead of forcing it. Your last message is the report: each step
with its result and evidence path, each step given back and why, each host
skipped and why, and anything Jeff must do at the machine, first.
