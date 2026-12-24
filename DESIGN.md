# The loop

How BuildWarden's AI development loop works after its stage 3 rebuild, the part of program
phase P1 that moves the loop out of the product repository. [`LOOP.md`](LOOP.md) holds the rules
agents follow; this is the design they come from, and [`API.md`](API.md) is the code's shape.

An **item** is one YAML file. It holds a brief, one work entry per repository, the hosts it
needs, questions, findings, and append-only **marks**: "step S passed (or failed) at commit H".
It has no phase, no round and no stored list of steps. What is owed next, and the item's state,
are computed from the file, the branch heads and GitHub each time `wf` looks.

## The item file

```yaml
# items/relay-exit-code.yaml. Beside it: its note (.md) and, scoped, its design (.design.md).
# An idea is item, title and priority, with blocks when it blocks an item: it awaits scoping.
item: relay-exit-code                 # the file's name
title: The relay's exit code is unreadable after a failed build
kind: scoped                          # fix | scoped: Jeff's word when he scopes; only he changes it
priority: 12                          # lower is first; ties go by name
after: [build-link-subnet]            # optional: items that merge first
blocks: collector-record-v2           # optional: that item waits as if it were after this one
brief:                                # Jeff's scoping writes it; an item with none is an idea
  problem: ...                        # a fix item needs this line only
  use_cases: [...]
  out_of_scope: [...]
  approach: ...                       # the approach chosen
  alternatives: [...]                 # each one turned down, with why
# red_main: {code: 8, tests: 30}      # a fix for a red trunk: its estimate, and no kind or brief
#   over: <what wf mark counted>      # set once, when the fix as built is over its limit
work:                                 # one entry per repository
  - repository: buildwarden/buildwarden-specs
    trunk: main                       # a trunk config.yaml lists for the repository
    branch: feat/relay-exit-code
    pr: 12                            # recorded by wf mark build
  - repository: buildwarden/buildwarden
    trunk: main
    branch: feat/relay-exit-code
    pr: 171
    after: [buildwarden/buildwarden-specs]   # that entry's PR merges first
hosts: [windows-hyperv, qemu-any]     # validate/<host> is owed for exactly these; build's mark adds
                                      # those a profile requires
triggers:                             # each requires Jeff's final design review; none: skipped
  - kind: seam                        # seam | security | surface | departure
    why: adds exit_code to the collector record
    by: cloud/s1                      # who raised it; wf when the changed paths did
    raised_at: 2026-12-02T10:40:00Z
    reviewed_at: 2026-12-02T18:05:00Z # set by Jeff's design-review mark
questions:
  - id: q1
    text: Should a missing exit code fail the build or be recorded as unknown?
    options: [fail the build, record unknown]   # optional
    blocks: design                    # a step, or all; all with resumes: is a hold
    by: cloud/s1
    asked_at: 2026-12-02T10:12:00Z
    answer: fail the build
    answered_at: 2026-12-02T10:30:00Z
    applied: design                   # or the branch commit that carries the answer
findings:
  - id: f1
    class: fix                        # fix blocks; note is listed in the PR description
    rule: GLOBAL-03                   # the rule or check it rests on
    where: buildwarden/buildwarden:relay/exit.go:41
    text: ...
    by: cloud/s3
    found_at: {buildwarden/buildwarden: 4be1c0d}
    closed: fixed                     # fixed | accepted (accepted is Jeff's alone)
    closed_at: {buildwarden/buildwarden: 9a0e1f2}
marks:                                # append-only
  - {step: design, result: pass, by: cloud/s1, when: 2026-12-02T10:41:00Z}
  - step: build
    result: pass                      # pass | fail
    at: {buildwarden/buildwarden-specs: 77a01c2, buildwarden/buildwarden: 4be1c0d}
    by: cloud/s2                      # jeff | cloud/<session> | host:<host>/<machine>.<run> | machine:<machine>/<machine>.<run>
    when: 2026-12-03T02:10:00Z
    note: gates green                 # a host names its evidence here
leases:                               # a live claim; a release stays until the step's next mark
  - {step: review, by: cloud/s3, until: 2026-12-03T05:00:00Z}
```

`at`, `found_at` and `closed_at` are commits, one per repository (full ids in a real file);
every other time field is a UTC time. Unknown keys are refused.

## Steps

| Step | Run by | `wf` records it when |
|---|---|---|
| `design` (scoped items only) | the sitting with Jeff; the `design` agent once he leaves | the brief has all five parts, the design text exists, no question blocking it is open or unapplied |
| `design-review` (only on a trigger) | Jeff | he passes it: every trigger gets `reviewed_at`. A fail reopens the work: the design of a scoped item, then build |
| `build` | the `build` agent: branch, code, tests, docs, trunk merged in, a draft PR; first, after a host's fail, that host's native session | every entry has a PR, the profile's gates pass at the head (`wf` runs them), answers are applied; `wf` adds a trigger for each kind whose paths the branch changes and that has none yet, and to `hosts` each host a profile requires that they reach |
| `validate/<host>` | a native session on a machine serving the host | build passes at the heads; pass or fail with evidence. A case carried (`-carries`) from an earlier round: that round is the step's latest mark, by the same worker, and the branch's own delta since it is all under `native.checks.<host>`; the note then names the cases and the round |
| `review` | a fresh `review` agent the tick dispatches, never the builder | pass: no `fix` finding is open. fail: it filed one |
| `publish` | the tick | no mark: the PR description is set from the note and the draft made ready |
| `merge` | Jeff; a cloud worker on a trunk configured `merge: loop`; a machine's wrapper on one configured `merge: <machine>` | `wf merge` sees every PR merged; it records the merge commits and closes the item |

The smallest item is build, review, merge. There is no plan, guide, consolidation or close step:
build covers the first two, and the review carries consolidation's checks. A build, validate or
review mark is of the worktree: each entry's must be clean at its branch's head on the remote.

## Derivation

*Head* is the head of an entry's branch on the remote. The *own delta* from a commit to the head
is the paths the branch itself changed since; trunk's changes arriving by a merge are not in it.

1. **A mark stands or is stale.** A pass stands while, in every entry, the own delta from its
   commit to the head touches no path its step covers. `build` and `review` cover every path.
   `validate/<host>` covers every path not under that repository's `native.unaffected.<host>`;
   with no entry for the host every change re-runs it, and `wf status` says so. A fail stands
   until the branch itself changes anything. `design` and `design-review` marks never go stale.
   Build follows the design: a `build` mark older than the latest `design` mark, or than a
   `design-review` fail, does not stand. A step *passes* when its latest mark is a standing pass.
2. **What is owed**, taking the first that applies:
   1. a pass `merge` mark: nothing, it is merged; every PR merged and no such mark: `merge`;
   2. nothing, for an idea and under an open question that blocks `all`. An item with no brief is an
      idea, unless it is a fix for a red trunk (`red_main`) with no `red_main.over`. That is read
      from the file alone: no branch is measured here ("Human gates", "A fix for a red trunk");
   3. a scoped item whose latest `design` or `design-review` mark is missing or a fail: `design`,
      which is Jeff's until the brief has its five parts;
   4. `build`, when it does not pass, a `fix` finding is open, a `validate` fail stands with no
      build pass after it, CI is red, an answer is unapplied (one that blocked `all` needs none),
      or GitHub reports a PR at the branch head behind or conflicting with its trunk
      (`mergeable_state` `behind` or `dirty`), whoever merges it: the build merges the trunk in.
      It is owed to `host:<host>` when a `validate/<host>` fail at the heads is its only reason
      (the host that failed last, when two did), until a worker of that host gives the build
      back after the fail; otherwise, and then, to the cloud;
   5. each on its own: `validate/<host>` for every host that does not pass, and `review` when it
      does not pass: a full pass when the item has no review mark, afterwards the delta from
      the last review's commits, with full judgment;
   6. when the item is PR ready (rule 3): `publish` while a PR is a draft, then `merge`, which
      waits for GitHub to report the PR mergeable when its merger is not Jeff.

   A trigger with no `reviewed_at` owes `design-review` to Jeff beside these, and build and
   publish wait for it; after a fail of his it is owed again once a `design` or `build` pass
   follows. A step is not offered while an open question blocks it.
3. **PR ready.** At one head per entry: build, every `validate/<host>` and review pass; no `fix`
   finding is open; no question is open, or answered and unapplied; no trigger is unreviewed; every
   entry has a PR whose head is the branch head, whose CI is green and which GitHub does not report
   behind or conflicting with its trunk.
4. **State**, the first that applies: `merged`; `idea`; `held` (an open hold); `queued` (no mark and
   no lease yet); `pr-ready`; `working` (a cloud step is owed and unblocked, or CI is pending);
   `needs-host` (only host steps are); `needs-jeff` (no step is, and something is Jeff's). `wf
   status` lists what is Jeff's, whatever the state, by the groups of a sitting's agenda
   (`LOOP.md`): PRs awaiting his merge; open questions, unreviewed triggers and designs that are
   his; ideas that block an item in flight (open and scoped) or are a fix over `red_main`'s limit;
   then the other ideas, one that blocks another idea among them, and the holds.
5. **Three fails.** When the last `limits.failed_in_a_row` marks of one step are fails, `wf mark`
   asks Jeff a question that blocks `all`.
6. **Stall.** A release without a mark records the heads. A second in a row of the same step at the
   same heads, neither by `jeff`, asks Jeff a question that blocks `all`; the count then restarts.
7. **Offering** (`wf next`). Items go by priority. A worker is offered an owed step of its kind that
   no other worker leases; Jeff also `design`, which a sitting with him does. Not offered: anything
   to a worker other than `jeff` while `paused`; an item while one it is `after`, or an open one
   whose `blocks` names it, has not merged (`wf status` shows its steps as `waits for <item>`); to
   anyone but `jeff`, a queued item that is no fix for a red trunk while `limits.in_progress` items
   are started and neither merged nor held; a host step to a machine that
   does not list every repository of the item; a step to the session that gave it back; anything
   once the session has taken `limits.run_steps` (`native_steps` in a native session). The worker
   that will merge an item which lacks only pending CI is told so in an idle line,
   `<item> merge: it waits for CI on <PRs>`, as it is of a merge that waits for GitHub: a merge
   poller looks again at the next poll.

## Human gates

**Intake.** Anything enters as an idea: a title, which any worker may file (`wf new`), owed nothing;
`wf` records no mark, question or finding on one. Jeff scopes it now or saves it for later. Scoping
records his word for `kind` and writes the brief: `wf scope` (`wf new`, when he scopes at filing)
writes the kind, the problem and the work, and the rest of a brief is a hand edit of the item's
file; `wf` takes both from `jeff` alone. For a fix it is a quick check-in on its shape, then build.
Nothing is built without it, with one exception.

**A fix for a red trunk** is that exception. An agent files it with an
estimate within `red_main`'s; `wf` checks through `gh` that the trunk's CI is red, files it at
priority 1 and does not hold it to `limits.in_progress`. The estimate gates the start only. The size
is checked once, by `wf mark ITEM build pass`, before the gates, while the item has neither a brief
nor a build pass: its branches' lines against the merge base with their trunks, added plus removed
as `git diff --numstat` counts them, summed outside tests and in them (a test's path has `_test.`
in its file name, or a directory `test`, `tests` or `testdata`). Within `diff_code` and `diff_tests`
the mark goes on, and nothing measures the fix again. Over either, or with a binary file, `wf`
records no mark: in a commit of its own it writes what it counted to `red_main.over`, drops the
build's leases and exits 1. The item is then an idea, in the agenda's third group with its branch
named, until `wf scope` clears the field: the limit is a guideline, so nothing re-derives it,
retries the build or tells a builder to trim, and no limit binds a fix Jeff has scoped. That such a
fix was built without his scoping is not kept in the note: `wf status ITEM` heads the item with it
while it has no kind, and publish copies that line.

**Scoping** is a live back-and-forth, not pick-an-answer: "is this what you're envisioning? here are
pros and cons versus a few other ideas". Its one durable output is the **brief**: problem, use
cases, out of scope, approach chosen, alternatives turned down. The design is held to it.

**Pair design.** Scoping and design are one attended sitting by default, like working with a junior
colleague: while Jeff is present a question is asked at once, in the conversation. Handing off to
the loop is Jeff leaving: the unmarked design is then owed to the `design` agent. Unattended, a
question whose answer changes what follows **stops** the design at that point: it is asked early and
nothing is built on an assumption. Questions that do not affect later sections are collected and
asked once at the end. A stopped item notifies Jeff, and resumes on his answer in the sitting that
takes it, not at the next daily run.

**Answers** are folded in where the work stands; the question records where (`applied`: `design`, or
the commit that carries it). They are not revisions: no step repeats, and nothing is re-reviewed
because of one. There is no plan step and no revision round.

**The final design review** is Jeff's, and required only on a fixed trigger: a change to a seam or
common specification (`seam`), to a security boundary (`security`), to a user-facing surface
(`surface`), or a departure from the brief or from an answer he gave (`departure`). Whoever marks
the design raises one; `wf mark build` raises one when the branch changes a path the profile lists
for a kind, which also catches a `fix` item (a kind with no paths listed is reported by `wf status`
and in the build mark: only an agent's word raises it); after that a departure reaches Jeff as a
question or a `fix` finding. A reviewed kind stays reviewed. With no trigger the review is skipped,
and every decision taken without him is in the note, so in the PR description: the merge is his
backstop.

## Configuration

`config.yaml`, at the root of the state branch:

```yaml
paused: false                 # true: no worker but jeff is offered anything
repositories:                 # every repository an item may name
  - name: buildwarden/buildwarden
    profile: docs/development/loop-profile.yaml   # absent: no gates run, and build's mark says so
    trunks:                   # the first is the default
      - {name: main, merge: jeff}                      # merge: jeff (default) | loop | <machine>
      - {name: program/componentization, merge: loop}
machines:                     # native machines: the hosts each serves, the repositories cloned
  - {name: macbook, hosts: [macos-vz, qemu-any], repositories: [buildwarden/buildwarden]}
limits: {in_progress: 5, failed_in_a_row: 3, run_steps: 24, native_steps: 8}   # the defaults
red_main: {estimate_code: 10, estimate_tests: 50, diff_code: 20, diff_tests: 100}   # the defaults
lease_minutes: 120            # any claim but a native session's; the default
host_lease_minutes: 1200      # a native session's claim (a host: worker); the default
```

The profile, a file in each product repository, read at the entry's trunk:

```yaml
version: 1
trunk: main                   # must equal the repository's first trunk in config.yaml
fast_gate: [[make, lint], [make, test]]   # each run at the head and must exit 0
platform_gate:                # run with GOOS=<os> for each other os whose tagged files changed
  goos: [linux, windows, darwin]
  command: [make, lint]
toolchain_check: [go, version]            # native install check
native:
  prepare: {windows-hyperv: [[tools/relay-vm/hyperv/refresh-cache.sh]]}   # before a session
  check: {qemu-any: [[qemu-system-aarch64, --version]]}                   # at install
  required: [qemu-any]        # hosts the build mark adds to an item whose changes reach them
  unaffected:                 # per host, the paths that cannot reach it
    qemu-any: [driver/hyperv/, docs/]
  checks:                     # per host, its validation program and that program's tests
    windows-hyperv: [tools/native/hyperv/]
triggers:                     # the paths whose change requires Jeff's final design review
  seam: [specs/, docs/book/src/concepts/seams.md]
  security: [relay/, .github/workflows/]
  surface: [cmd/warden/, docs/book/src/guide/]
```

A path entry ending in `/` matches everything under it; any other matches that file. An unknown
key is refused. With no `native.checks` entry for a host, every change re-runs its whole suite, and
`wf status` says so. Every gate command, fast or platform, runs with `WF_TRUNK` set to the name of the
trunk its item's work entry targets (`program/componentization`, say), so a gate that measures a
diff can measure it from the base the pull request has. `wf` says which trunk and nothing more.

## Where things live, and how a session starts

- **This repository, `main`:** `wf` (`cmd/wf` and its packages), `LOOP.md` (every loop rule), the
  agents `design`, `build` and `review`, the skills `scope` (intake, scoping and pair design),
  `tick`, `human` and `native`, the
  native scripts, the scheduled tasks' prompts (`docs/schedules.md`), and this repository's own
  `loop-profile.yaml`. `wf` imports nothing from a product repository and nothing of `tools/tier1`;
  the product keeps its product-code checks.
- **Branch `queue`** (an orphan branch here, a worktree at `.dev/queue`): `config.yaml`;
  `items/<item>.yaml`, `.md` and `.design.md`, all moved to `items/done/` at the merge;
  `evidence/<item>/` for what a host saw; `machines/<machine>.yaml`, a native wrapper's last run,
  and `machines/<machine>.merge.yaml`, its merge poller's; `QUEUE.md`, written by `wf status -o`.
  Every `wf` command that changes an item makes one commit and pushes it; on a rejected push it
  reapplies the change to the state that won; other files go by `wf commit`. `git push` is the one
  compare-and-swap all worker kinds share; `wf` never force-pushes.
- **Each product repository:** its profile file and one pointer in `AGENTS.md`. Nothing is added
  to its tree per item: the design and the note stay with the item. Archived designs move here.

Every loop session starts in a checkout of this repository at `origin/main`, runs `make build` and
uses `dist/wf`: the tool is always its own HEAD. `wf` fetches and reads the product clones and never
clones: it prints the command, and `wf clones` prints it for every repository `config.yaml` lists
that has no clone, which a cloud session or a sitting runs at set up, so that the `QUEUE.md` it writes
sees every item. The tick passes each agent the product's `AGENTS.md` path to read
first. `config.yaml` is read as pushed: `wf` offers and changes nothing while the checkout's copy
differs, and takes its change, like a hand edit of an item's file, from `jeff` alone.

## Program items

A program item is an ordinary item whose work entries name a program trunk; `config.yaml` says per
trunk who merges, and `wf merge` holds the loop's merge to the conditions of `LOOP.md`, "Program
items", where the sync and the tag rules are too.

## Provisional

Jeff settled on 2026-12-01 the smallest rewrite, the state on a fresh `queue` branch here, and the
program cuts (`LOOP.md`, "Program items"). He has not confirmed these, each one setting or one rule.

- Concurrency is `limits.in_progress` plus `after:`. A program item is an ordinary item; `merge:
  jeff | loop | <machine>` per trunk. An open `fix` finding blocks until fixed or accepted by Jeff; `fix` or
  `note` on every pass. The review fixes nothing, not even text. The note's parts.
- The process test is a section of the `review` agent, applied when a diff touches the paths
  this repository's profile lists under `triggers.security` (its authority paths).
- One `LOOP.md`. Budgets, held by `budget/`'s test, which logs the counts: `LOOP.md` 513 lines (480 until a
  native session could build, 510 until a profile could require a host), this
  file 360, `API.md` 240, each agent or skill file 160, `docs/` 160 in all (`docs/history/`, a record, and `docs/program/` are not counted), non-test Go 6,500
  (about 6,265; raised from 6,000 for a machine's merge, then from 6,250 by Jeff, as tools cost the development setup and not the application). A limit is a brake, not a target: guidance is not cut to fit one.
- Chosen in the design where it was silent: the three item files side by side in `items/`;
  review and hosts both owed as soon as build passes; a fail mark going stale on any change;
  `publish` as a step with no mark; red CI reopening build; `paused` in place of
  `priority_confirmed`; the profile read at the trunk, not the branch; a repository with no
  profile building with no gates, reported; the per-session step caps; re-claiming a held step
  as its renewal; a stopped item notifying Jeff by push notification and `QUEUE.md`.
- Chosen in the build: the worktree check of a mark; a fail and a host's mark need a note;
  `build pass` is refused while a `fix` finding is open, and `close-finding -fixed` until
  something is pushed; a trigger kind is raised once, so a second departure does not ask
  again; each fail past the third in a row asks again; `design-review` needs no claim; `wf
  new` puts an item last unless told; agents open, describe and ready pull requests over REST,
  not `wf`; `QUEUE.md` carries no time; `wf merge` does not wait for GitHub's mergeability.
- Chosen after review: a failed design review reopening build; a host run again after a build
  pass at the same head; the brief rule of 2.3; one empty delta review after Jeff accepts all.
- Chosen with the amendments of 2026-12-01: an item with no brief is an idea, scoped by `wf scope`,
  which leaves an item that is scoped to Jeff's edit of its file; `blocks` holds the item it names
  as `after` would, and an idea that blocks no item in flight is saved, not urgent; the red check is
  the trunk head's CI at filing; the fix is filed at priority 1, ties by name, and
  `limits.in_progress` never holds it, scoped or not; `wf commit` takes no item file from a worker
  other than `jeff`, whatever the edit; a hold is listed with the saved ideas.
- Chosen with the red-trunk fix's one check: it is made before the gates of the build mark, so a
  pass the gates refuse is measured again when it is marked again, and an over result is final; a
  fix that passed once is never measured again, whatever it gains; a binary file is over; `wf scope`
  keeps `red_main` and clears `over`; that a fix bypassed scoping is `wf status`'s line, which
  publish copies, and not the note's.
- `-worker jeff` is taken on trust, as `human` was: unattended agents are told never to use it.

## Not carried over

- Phases, rounds, step templates, `Back()`, `-r<N>` suffixes, refresh steps, the `process` and
  `tracked` kinds, `migrate`, `statestep`, `lead`, and state read from history strings.
- The steps branch-setup, plan, guide, merge-main, consolidate, open-pr, close and
  `answer-q<N>`; the agents `wf-plan`, `wf-guide` and `wf-publish`.
- `areas.yaml`, the relation table, `wf declare`, the collision limits, `waiting_on_human`;
  design front-matter, amendment bullets, `approved at <sha>` lines, the `assumed` question
  kind, the MUST and SHOULD classes, report files, the digest file (a run's digest is its last
  message and `QUEUE.md`), and the reviewer fixing text itself.
- The umbrella test, the ten-point merge gate as a list, the allowance that lets a finding not
  block on a loop-merged trunk, per-merge sync PRs, automated dev tags, program records,
  `wf trunk`, `wf rules`, and the `check` package `tools/tier1` imports.
- The native-gap backlog and the gate's fingerprint and stamp: a gap is an ordinary held item,
  and a machine runs when a step is owed to it. The old backlog's 20 gaps not done and its 20
  observations not queued are Jeff's to file; the old `workflow` branch keeps both files.
- A host's `attended` flag; a native session's led steps; legacy commit statuses in CI; the
  installers' per-host checks (`wf native -check` runs the profile's).
- A reader for the old `workflow` branch, which stays frozen with its 73 done items. Its open
  items were converted once, on 2026-12-02, into held items with no mark, by test code since
  deleted; `wf-state-migration-step` was left out. `native-push.sh` and `native-tag.sh`.
