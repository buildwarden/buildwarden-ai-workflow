# loop-native-builder: design

A native session, attended or unattended, may build the item it just validated:
after its own `validate/<host>` fail, the build is offered to that host first; the
session edits, tests on the host, pushes the feature branch, marks build (the gates
run on the machine) and validates again at the new head, re-running only the
affected cases when it changed only the host's checks. Every builder, cloud or
native, explains non-obvious edits in comments and doc strings, and every delta
review judges that no check's intent is violated and none is removed, escalating a
removed check to Jeff. Read at `origin/main` 9410104.

## Decisions

1. **The host that failed builds first** (pending Jeff's yes, design part 1). A
   `validate/<host>` fail at the heads makes the next build owed to `host:<host>`;
   the native session that recorded the fail may claim it at once. When a host
   worker gives that build back (`wf release ... -why`), it is owed to the cloud as
   today. Any other build (no mark, an open `fix` finding, a stale pass, a trunk
   merge) stays the cloud's. No new step: the build step's `Who` is derived from
   the last host fail at the heads.
2. **What a native builder does** (pending Jeff's yes, design part 2): the native
   skill gains a "Build" section, procedure only: work on the item's branch in
   its worktree, edit, test on the host, commit, push the feature branch, `wf mark
   build pass|fail` (wf runs the profile's gates on the machine, as for a cloud
   builder), then validate again (decision 3). LOOP.md's "Native validation" line
   "the session fixes no product code" becomes: a native session may take a build
   the host is offered, by "Build".
3. **What it re-runs** (Jeff, part 3): when the branch changed since the failed
   round only under the profile's new `native.checks.<host>` paths (the host's
   validation program and its tests), the session re-runs only the cases those
   changes reach, and the evidence names which cases ran at the new head and which
   it carries from its own round at the previous head, in the same session; any
   other change (application code) re-runs the whole suite. `wf mark
   validate/<host>` refuses a carried case unless the session is the one that ran
   it and the changed paths are all under `native.checks.<host>`.
4. **Intent is written in the code, by every builder** (Jeff, 4 and 5 for all
   builders). LOOP.md "Build" gains: a non-obvious edit carries a comment or doc
   string saying why; a new test carries a comment when its function and variable
   names do not say its intent. This also records the cloud builder's first intent.
5. **Every delta review guards the checks** (Jeff). LOOP.md "Review" gains: a pass
   judges that the diff violates no check's intent (what a test, a case or a line
   protects, as relay-or-fail) and removes none. A check removed, or an assertion
   loosened without a comment saying why its intent holds, is a `fix` finding
   whose fix is a question to Jeff.
6. **"What goes to Jeff" rule 6 changes** (departure from today's text, Jeff's
   word): changing what an existing test or native case expects is the builder's
   when the change keeps the check's intent and says why in a comment; removing a
   check, or weakening its intent, stays Jeff's, reached through the review
   (decision 5).
7. **Native permissions**: `native/settings.native.json` allows `git push` of a
   `feat/*` branch from the session's worktrees only; pushing `main`, a program
   trunk or `queue` by git, a force push and deleting a remote branch stay denied.
8. **Budgets**: LOOP.md is at its 480-line budget; the change raises it by what
   these rules take, and says so (AGENTS.md "Working here").

## How it works

```
native session, host H, item I:
  validate/H fail at heads  ->  wf next offers I build to host:H
  claim build; edit; test on host; commit; push feat/I
  wf mark I build pass        (gates on the machine)
  changed only under native.checks.H?  re-run affected cases : whole suite
  wf mark I validate/H pass|fail -note "...; ran <cases>, carried <cases>; evidence/..."
cloud tick:
  review owes a delta pass (as today), now judging check intent and removals
```

## What a user sees

- `wf next` for a host worker can offer `I<TAB>build<TAB>validate/H failed at the
  head: the host that failed builds first`.
- `wf status I` names who the build is owed to: `build (host:H, ...)`.
- A profile may list `native.checks: {<host>: [paths]}`; unknown keys are refused
  as today.
- A refused carried case: `wf: validate/H carries <case>, but the branch changed
  <path>, outside native.checks.H: run the whole suite`.

## Defaults and fallbacks

- No `native.checks.<host>` listed: every change re-runs the whole suite, and
  `wf status` says so (as for `native.unaffected`).
- A host build given back goes to the cloud; nothing waits for the host.

## Security

The loop's authority paths change (LOOP.md, wf, native settings): a native machine
gains push of feature branches and the build step. Trunks, `main` and `queue` stay
unpushable by git from a native machine; `main` and the program trunk still move
only by merged PRs; every native edit is still reviewed by an independent cloud
reviewer before it can be PR ready.

## Tests

- wf: a host fail at the heads offers build to that host and not the cloud; a
  release by the host offers it to the cloud; other builds stay the cloud's.
- wf: `validate` with carried cases passes only with every changed path under
  `native.checks.<host>` and the same session; refused otherwise.
- profile: `native.checks` parses; unknown keys are still refused.
- native settings test: `git push origin feat/x` allowed, `git push origin main`,
  `--force` and `:branch` denied.
- budget test raised with the LOOP.md change.
