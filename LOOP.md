# LOOP.md

The rules of BuildWarden's AI development loop, each in one place: here.
[`DESIGN.md`](DESIGN.md) gives the item file, the derivation and the
configuration. The agents and skills under `.claude/` are procedure: where one
disagrees with this file, this file wins and the other is fixed. Where this
file and what `wf` checks disagree, `wf` wins for the run and Jeff is told.

Jeff is the owner: the human every gate below names. A product repository's
standards (its `AGENTS.md` and what that points to) bind its code, tests and
documents: the loop follows them in its worktree and does not restate them.
What its files say about designing, queueing, reviewing or merging work is not
among them: this file is all of that.

## Never

No agent, attended or not:

- pushes a trunk or a program trunk, force-pushes, rewrites history that is on
  a remote, deletes a remote branch, or creates, moves or deletes a tag;
- merges a pull request: only `wf merge` does, on a trunk `config.yaml`
  gives the loop or a machine;
  approves one, enables auto-merge or changes branch protection or rulesets;
- pushes the state branch `queue` other than through `wf`;
- uses `-worker jeff` unless Jeff is in the conversation and said so, or
  answers, accepts or reviews anything in his name;
- scopes or starts an idea, or edits an item's file (its brief, `kind`, work,
  priority) or `config.yaml` by hand, without his word;
- edits `LOOP.md`, `.claude/` or `wf` anywhere but on an item's branch in this
  repository ("Changing the loop");
- builds on an assumption where "What goes to Jeff" says to ask;
- puts a secret in a prompt, a commit, the state branch or a notification.

## Items and steps

An item is one file, `items/<item>.yaml`, on the state branch: a brief, one
work entry per repository, the hosts it needs, questions, findings and
append-only marks, "step S passed (or failed) at commit H". `wf` computes what
is owed next, and the item's state, from the file, the branch heads and GitHub
every time it looks. Nobody edits a mark or decides that a step is done. The
smallest item is build, review, merge: no step is added for a special case.

| Step | Who | Its section |
|---|---|---|
| `design`, scoped items only | the sitting with Jeff, then the `design` agent | "Design" |
| `design-review`, only on a trigger | Jeff | "The final design review" |
| `build` | the `build` agent; first, after a host's fail, that host's native session | "Build", "Native validation" |
| `validate/<host>`, only the item's hosts | a native session | "Native validation" |
| `review` | a fresh `review` agent | "Review" |
| `publish` | the tick | "PR ready, publish and merge" |
| `merge` | Jeff, or whom `config.yaml` gives the trunk: the loop or a machine | the same |

**A mark stands until the branch itself changes a path its step covers.** Build
and review cover every path. A host covers every path the repository's profile
does not list under `native.unaffected.<host>`; with no list for a host, every
change re-runs it and `wf status` says so. Trunk's changes arriving by a merge
do not count. A `design` or `design-review` mark does not go stale.

**A failure is a fail mark or an open `fix` finding.** Build runs again. After
it, review owes a pass on the delta, and a host is owed again only if the fix
touched a path that can reach it. Nothing else repeats. When a host's fail is
not the code's (a flake, a full disk), the builder changes nothing and says
so: the build mark at the same head sends that host, and only it, again.

**Three fails of one step in a row ask Jeff**, by a question that blocks the
whole item. So does a step given back twice in a row at the same commits by
workers other than Jeff. Neither is retried past: the item waits for his
answer, which the next worker reads in the item.

## Intake

Anything, a feature or a fix, enters as an **idea**: an item that is only its
title, one sentence or a phrase (`wf new`). An idea awaits scoping: nothing is
owed or recorded on it (no mark, question or finding) and no worker is offered
it.

- **Jeff, bringing something, chooses**: scope it now, or save it as an idea
  for later. No agent and no classifier decides it for him, nor the `kind`.
  The sitting first names any open or done item that covers it.
- **An agent that finds a problem outside its item captures it** as an idea,
  with `blocks: <item>` when it blocks one: that item is then offered to no one
  until the idea's item merges, and `wf status` shows its steps as waiting for
  it. An agent never scopes or starts an idea.
- **Nothing is built without Jeff's check-in.** Scoping records his word for
  the `kind`, `fix` or `scoped`, and the brief: `wf scope` writes the kind,
  the problem and the work, and takes them from `jeff` alone, as `wf commit`
  does every hand edit of an item's file, the rest of a brief included.
  For a fix it is the short end of the same conversation: a quick check-in on
  the shape of the fix, kept as the brief's `problem`, and then build. A fix
  that needs a decision of his reaches him by "What goes to Jeff".

**The one exception is a fix for a red trunk**, one whose CI is failing. An
agent files it with its estimate of the lines it changes (`wf new -redmain`),
and the loop builds it with no brief, and first: it is filed at priority 1, and
`limits.in_progress` does not hold it, since the items in progress wait on it.
`wf` refuses the filing unless the trunk's CI is red and the estimate is at
most 10 lines of code and 50 of tests: anything larger is filed as an idea,
and is Jeff's to scope. Lines are counted as `git diff --numstat` does, added
plus removed, so a modified line counts twice. The estimate decides whether
the loop may start; it does not bind the build, which fixes the cause
properly, as on any item. Red CI on an item's PR that its trunk has too is the
trunk's: the builder files this fix, or the idea, with `blocks: <its item>`,
and leaves it.

## Scoping and the brief

Scoping is a live conversation with Jeff, not a list of questions to pick
answers from. The agent says what it understood, proposes and compares ("is
this what you're envisioning? here are the pros and cons against two other
ideas") until the problem, the use cases and the approaches are clear to both.

Its one durable output is the **brief**, in the item file. Its five parts:

- `problem`: what is wrong or missing, and for whom;
- `use_cases`: what someone will do with it once it exists;
- `out_of_scope`: what this item will not do;
- `approach`: the approach chosen;
- `alternatives`: each one turned down, with why.

The brief is Jeff's. The design is held to it, and so are the build and the
review. Changing it later is his edit, never an agent's.

## Design

A scoped item has one design text, `items/<item>.design.md`. It states
decisions, not history: what will be built, the choices that bind the builder,
what a user sees, the security note where a boundary is touched, and how it is
tested, natively where a host is named. The builder chooses the mechanism.

**Pair design.** Scoping and design are one attended sitting by default, like
working with a junior colleague. While Jeff is present, a question is asked at
once, in the conversation, and what he decides is written into the design and
into the note under "Decided by Jeff".

**Handing off is Jeff leaving.** The sitting commits the brief, the design as
far as it stands and the note, and gives the step back. The unmarked design is
then owed to the `design` agent, which continues it by "Questions". Until the
brief has its five parts the design is Jeff's alone: no agent writes a brief.

A change to a seam puts its specification first: the item has a work entry in
the specification's repository, which each dependent entry names in `after`.

`wf mark ITEM design pass` is recorded when the brief has all five parts, the
design text exists, and no question that blocks it is open or unapplied.
Whoever marks it raises each trigger it knows of ("The final design review")
in the same command. There is no plan step and no revision round: build
follows the design, and an answer is folded in ("Questions").

## Questions

A question is `wf ask`: its text, the options with the recommended one first,
and the step it blocks. One question carries everything met together.

**Every question put to Jeff, in a sitting or through `wf ask`, reads as one.**
Its sentence ends in a question mark, so that he sees it among the rest; and
it is numbered, or put through the session's structured question prompt, so
that he can answer it by reference. A choice left for him in a paragraph of
prose is not asked.

**Unattended, a question whose answer changes what follows stops the work at
that point.** It is asked early. Nothing later is written on an assumed answer,
and the agent does not pick an option to keep going. The agent finishes only
what does not depend on the answer, commits it, and returns "waiting on q<N>".

**A question that changes nothing later** (a name, a wording, a detail one
section owns) is collected and asked once, at the end of the step. It blocks
the step's mark all the same.

**A stopped item notifies Jeff** at once: a push notification naming the item,
the question and its options, and the item's line in `QUEUE.md`. It resumes on
his answer, in the sitting that takes the answer, not at the next daily run.

**An answer is folded in where the work stands**: into the design text, or
into the branch by the builder before any other work. `wf apply` records where
(the head as it stands, when the answer asks for no change). One that changes
a decision of a marked design is written into the design text too. An answer
is not a revision: it adds no step, no new design and no design review, unless
it changes something a trigger names.

## What goes to Jeff

The brief and the design bind the work; how the code carries them out is the
builder's. When an agent finds the design wrong, silent or unworkable, or a fix
needs more than its brief gives, it is **Jeff's** when resolving it would:

1. change a file under a specification or conformance path, or a seam (the
   profile's `triggers.seam`);
2. change a config key, a flag, an exit code or a documented output format,
   other than as the design gives it;
3. add or change a default, an override or a fallback, or keep one the code has
   and the design does not name;
4. change the design's security note or a security bound;
5. reverse an option Jeff chose: the brief, an answer, a design review;
6. remove an existing test of approved behaviour or a native case, or weaken
   the intent it protects. Changing what one expects while keeping its intent,
   with a comment saying why the intent holds, is the builder's ("Build").

The agent changes none of these. It asks, by "Questions", giving what the
design says, what it found and the options.

**Everything else is the agent's**, resolved on the branch and listed in the
note under "Decided without Jeff" when it departs from the design's text. A
bounded retry and the line that reports it, a constant inside a mechanism, and
a fix that makes a failure stop and say what failed and how to fix it are the
agent's, with the reference text that documents them.

Also Jeff's, always: scoping; a hold (`wf hold`) and its release; accepting a
`fix` finding instead of fixing it; the question after three fails or a stall;
the merge on a trunk he merges; the brief, `kind`, priority and `config.yaml`.

## A sitting's agenda

`wf status` lists what is Jeff's in the order a sitting takes it. He must:

1. do what only he can to finish work in flight: merge the PRs that are ready;
2. follow up work past scoping that met what its design did not foresee: an
   open question, a design review owed or failed, a brief that is not whole;
3. scope the ideas that hold work up: one that blocks an item in flight, and
   a fix for a red trunk that came out over its limit (below). An idea that
   blocks another idea holds nothing up yet: it is saved with it.

As he chooses: 4, scope and design an idea or a held item; 5, bring a new one.

## A fix for a red trunk, measured once

The estimate lets the loop start such a fix without Jeff. Whether it also
finishes without him is decided once, by `wf`, when the fix is put in place:
at `wf mark ITEM build pass`, before the gates run, `wf` counts the lines its
branches change against their trunks.

- **Within the limit**, one count of lines outside tests and one of tests:
  the mark goes on as for any item, and from there the fix is an ordinary
  one. It is not measured again, whatever a finding's fix adds later.
- **Over either count, or a binary file**: no pass is recorded. `wf` writes what it counted
  on the item (`red_main.over`) and gives the step back, and the item is an
  idea that needs scoping now: Jeff's, with its branch named in his agenda. It
  stays there whatever happens to the branch afterwards: nothing retries the
  build, measures again, or trims the fix to fit. The tick notifies him.
- **Jeff scoping it** (`wf scope`) clears the record. The attempt stays on its
  branch for him to look at, and no limit binds a fix he has scoped.

**The limit is a guideline, not a challenge.** No builder is told it, asked to
keep a fix small, or sent back to cut one down: a fix that comes out larger is
not a failed build, it is a fix that deserves his scoping, and it reaches him
early. A test's path has `_test.` in its file name, or a directory `test`,
`tests` or `testdata`. The numbers, of the estimate and of this limit, are
`config.yaml`'s `red_main` and its defaults DESIGN.md's: they are stated
nowhere in this file, which every builder reads.

## The final design review

Jeff reviews a design only on a fixed trigger:

| Trigger | Raised when the item changes |
|---|---|
| `seam` | a seam or a common specification |
| `security` | a security boundary |
| `surface` | a user-facing surface: CLI, configuration, output, the guide |
| `departure` | something the brief, or an answer Jeff gave, says otherwise |

A trigger is raised three ways: by whoever marks the design; by `wf mark ITEM
build pass`, for each kind whose paths (the profile's `triggers`) the branch
changes, which also catches a `fix` item; after that, a departure reaches him
as the builder's question or the reviewer's `fix` finding. Where a profile
lists no paths for a kind, only an agent's word raises it; `wf status` says so.

A trigger without his review owes him `design-review`, and build and publish
wait for it. He reviews the design against the brief (for a `fix` item, the
note and the draft PR) and passes or fails it with `wf mark ITEM design-review
pass|fail -worker jeff`. A fail reopens the work with his reason: a scoped
item's design is redone, then build runs again; a `fix` item goes back to
build. He reviews what comes back. A kind he has passed stays reviewed.

With no trigger the review is skipped. Every decision taken without him is in
the note, so in the PR description: the merge is his backstop.

## Build

One agent does the whole of it, in a worktree per repository on the item's
branch: the code, its tests, the documents the product's rules require in the
same change, the trunk merged in, and a draft PR to the entry's trunk.

- It applies every answered question before any other work, and fixes every
  open `fix` finding, closing each with `wf close-finding ... -fixed`. A
  finding it disputes, or whose fix is a question, it asks Jeff about.
- It writes its intent in the code, as every builder does, cloud or native:
  a non-obvious edit carries a comment or doc string saying why, and a new
  test a comment when its function and variable names do not say what it
  protects. That is how the review, and Jeff, read what an edit meant.
- It merges the trunk in, never rebases ("Pushing, branches and cleanup").
  A PR GitHub reports behind or conflicting with its trunk owes a build for
  that, on every trunk: the marks stand, as the trunk arrives by a merge.

`wf mark ITEM build pass` runs the profile's gates itself at the pushed heads
(the fast gate, and the platform gate for each other system whose build-tagged
files changed), each command told the entry's trunk in `WF_TRUNK`, and
records each PR. A repository with no profile has no gates;
the mark says so. A builder's report that the gates pass is not a mark.

## Native validation

`validate/<host>` is owed for exactly the hosts the item names, as soon as
build passes, and again by "Items and steps". `wf mark ITEM build pass` adds to
them each host a repository's profile requires (`native.required`) that a path
the branch changes can reach, so an item that did not name it does not merge
without its pass. A native session on a machine
that serves the host and has every repository of the item runs it, at the
pushed head, in a clean worktree.

- The cases are the product's: its `AGENTS.md` says how a host validates.
- Pass or fail, the mark's note names the evidence, kept under
  `evidence/<item>/` on the state branch: the commands and what was seen.
- A fail is recorded with what failed, and reopens build. A case it could not
  run is neither a pass nor a fail: the step is given back with the reason.
- **The host that failed builds first.** When its fail is the only reason
  build is owed, `wf` offers the build to that host. Its session, attended or
  not, may take it and build by "Build", product code included: it edits,
  tests on the host, pushes the item's branch and marks build, whose gates
  `wf` runs on the machine. Or it claims the build and gives it back with the
  reason, and the cloud builds; nothing waits for the host. Its edits are
  reviewed by the cloud's delta review like any other ("Review").
- **After its own build it re-runs what the change reaches.** When the
  branch changed since its round only under the profile's
  `native.checks.<host>` (the host's validation program and its tests), the
  session re-runs the cases those changes reach and carries the others from
  its round at the previous head (`wf mark -carries`, which `wf` refuses
  otherwise). Any other change, application code, re-runs the whole suite.
  The evidence names what ran at the new head and what was carried.
- The session changes nothing on its machine outside the loop's checkout, its
  worktrees and the caches the product documents, and never clears those,
  but what a case itself sets up there, as a driver's `setup`.
- Its permissions are `native/settings.native.json`, the same on every
  machine: it pushes only the item's branch, through `native/native-run.sh`,
  never a trunk, `queue` or a tag, never forced. That script guards against
  mistakes, not a hostile session, which can run `make` and `go` and holds
  write credentials: the limit is GitHub's rulesets on trunks, `queue` and
  tags. Where `native/machines/<machine>.json` widens them for a machine Jeff
  keeps for testing alone, as `sudo` and `kill`, a case that needs them runs
  there.

## Review

The review is independent: a fresh agent the tick dispatches, never the
builder, with no part of the builder's conversation. It comes last and is only
valid on the final diff: any change to the branch makes its mark stale.

- **The first pass is full:** the whole diff of each entry against its trunk.
- **Every later pass is the delta** since the last review's commits: every
  change the branch itself gained, whoever committed it, judged as new code
  **with full judgment**. It answers: is each finding the fix claims really
  closed; does the delta break a rule; does it still match the brief, the
  design and Jeff's answers. It does not judge the rest again.
- **It judges** the product repository's standards; "What goes to Jeff"
  against the diff (a departure nobody asked about is a `fix` whose fix is the
  question; an answer the branch does not carry is a `fix`); and the three
  consolidation checks: no dead code left by the change, no duplication of
  what the repository already has, and every use case and decision of the
  brief and the design built and tested.
- **It guards the checks**, on every pass, whoever built: the diff violates
  no check's intent (what a test, a case or an assertion protects, as
  relay-or-fail: nothing but the build's relay answers the build) and
  removes none. A check removed, or one loosened without a comment saying
  why its intent holds, is a `fix` finding whose fix is the question to Jeff.
  An edit or a new test that does not say its intent as "Build" asks is a
  `fix` finding too.
- **It applies the process test** when the diff touches this repository's
  authority paths ("Changing the loop").
- **It fixes nothing**: it files findings and never approves, merges or pushes.

The mark is a pass when no `fix` finding is open, a fail when it filed one.

## Findings

A finding is `wf find`: its class, the rule or check it rests on, where, and
what is wrong. The classes, on every pass:

- **`fix`** blocks. It names its trigger: the input, state or sequence that
  reaches the defect in this diff. It stays open until the builder fixes it or
  Jeff accepts it (`wf close-finding ... -accepted -worker jeff`).
- **`note`** blocks nothing, starts no work, and goes in the PR description.

A finding with no trigger the reviewer can name is a `note`, unless on a
security bound. One on behaviour the trunk has and the diff does not cause is a
`note` that says so; Jeff decides if it becomes an item. Whether the loop was
followed (state, leases, pushes) is `wf`'s to check, and no finding.

## PR ready, publish and merge

An item is **PR ready** when, at one head per entry: build, every host and
review pass; no `fix` finding is open; no question is open, or answered and
unapplied; no trigger is unreviewed; and every entry's PR is at the branch head
with CI green, and not behind or conflicting with its trunk. `wf` computes it;
nobody declares it.

**Publish**, the tick's, has no mark: it sets each PR's description from the
note, the open `note` findings and those Jeff accepted, and readies the draft.
For a fix for a red trunk that Jeff has not scoped, the description says so
first, in the words `wf status ITEM` heads the item with.

**Merge** is Jeff's on every trunk `config.yaml` gives no one else ("Program
items"), in the entries' `after` order. `wf merge` records the merge commits GitHub
reports and closes the item: its files move to `items/done/`.

## The note

`items/<item>.md` is the short record of the item's decisions, kept with the
item, never in a product repository's tree. It ends as the PR description. Its
parts, each present only when it has an entry:

- **What and why**: two or three sentences from the brief; for a fix for a red
  trunk that Jeff has not scoped, from its title. That it bypassed scoping is
  not the note's to say: `wf status` says it while it is so, and publish
  copies it, so the claim ends when he scopes the fix;
- **Decided by Jeff**: each decision of the sitting and each answer;
- **Decided without Jeff**: each choice an agent took, with one line of why;
- **Merge order**: for an item with more than one PR.

Each agent adds its lines in the step that made the decision.

## Workers, runs and leases

A worker is `jeff`, `cloud/<session>`, `host:<host>/<machine>.<run>` or, for
a machine's wrapper and its merges alone, `machine:<machine>/<machine>.<run>`. A
worker takes only what `wf next` offers it, claims it with `wf claim` before
any work, and ends by a mark or by `wf release` with the reason. A lease that
runs out is free for the next worker. A run that ends releases what it holds,
and is not offered again a step it gave back.

- **Every session starts** in this repository's checkout at `origin/main` and
  builds `wf` there (`make build`, which writes `dist/wf`); at another commit
  it stops and reports.
- **State** is the branch `queue`, in a worktree at `.dev/queue`. Every `wf`
  command that changes it commits and pushes; files `wf` does not write (the
  note, the design, evidence, `QUEUE.md`) go through `wf commit`, an item's
  file and `config.yaml` from `jeff` alone.
- **Product repositories** are clones under `.dev/checkouts/<owner>/<name>`;
  work happens in a worktree at `.scratch/<owner>/<name>/<item>`. A cloud
  session or sitting first clones each one `config.yaml` lists with none
  (`wf clones`), to report every item; a native machine's are its owner's.
- **Order** is the items' priority, then `after:`. Agents start no item past
  `limits.in_progress` in progress, a fix for a red trunk apart, and a run
  takes no more than its step cap.
  While `paused` is true every worker but `jeff` is offered nothing and says
  so, the tick a sitting ends with and a native session with him included.
- **A run reports** by writing `QUEUE.md` (`wf status -o`) and by its last
  message: what Jeff must do first, then what moved, what its agents filed
  (each idea, each fix for a red trunk), then what is blocked and why. A
  default taken for something not configured is reported, never silent.
- **A sitting ends** by running the tick on what it unblocked.

## Pushing, branches and cleanup

An item has one branch, `feat/<item>`, in each repository it works in. An agent
pushes it at each green checkpoint (committed, the profile's gates passing) and
opens the draft PR, both without asking: the branch is the hand-off point.

After the merge, the session that sees it removes the item's worktrees (`git
worktree remove`) and local branches (`git branch -d`), and reports one that
refuses instead of forcing it. Remote branches are deleted by the repository's
own setting on merge, never by an agent.

## Changing the loop

A change to this repository is an ordinary item with a work entry here, and
Jeff merges it. A running session keeps the loop it started with; a change
reaches the loop at the next session's start, after his merge.

The **authority paths** are the paths this repository's `loop-profile.yaml`
lists under `triggers.security`: everything that states, runs or checks the
loop. A branch that changes one raises the `security` trigger, so Jeff reviews
it, and its review applies the **process test**:

1. *Authority.* Read by its effect, not by the files it names, does the change
   let the loop take without Jeff a step, merge, push, tag or decision it could
   not take before; remove or narrow a gate of his; relax or remove a check
   that stops the loop; raise a limit or a permission; or change a rule in
   "Never"? Each such effect that Jeff's review or an answer of his does not
   name is a `fix` finding whose fix is the question. A doubt is a finding.
2. *Payoff.* Does the note say what the change removes or saves: an
   interaction with Jeff that decided nothing, a repeated step, text? A change
   that only adds is a `note` finding saying so.

Budgets, held by `make test`: this file 513 lines, each agent and skill file
160, `docs/` 160 (not `docs/history/` or `docs/program/`), `wf` 6,500
lines of Go outside its tests. A limit is a brake, not a target: guidance is
never cut to fit one, and new process raises it in the same change, which
says so.

## Program items

A program item is an ordinary item whose work entries name a program trunk.
Every rule above applies unchanged: there is no program kind or step, no
umbrella test, and no record of what GitHub or git already holds. The
program's design, where it ends and in what order, is
`docs/program/componentization.md` here while the program runs; an item that
amends it names this repository.

- `config.yaml` says per trunk who merges: `jeff` (the default), `loop` (a
  cloud worker) or the name of a machine, which is never `jeff` or `loop`. A
  machine's merge that does not happen is tried again each run and named in
  the machine's status. A machine's merge is its wrapper
  script's, at the start of each scheduled run and, where the machine runs
  one, every few minutes from its merge-only poller, under that machine's
  GitHub login; no session, cloud or native, takes it.
- Whoever of those `wf next` offered the merge claims it and runs `wf
  merge`. It merges only when the item is PR ready,
  GitHub reports the PR mergeable, the trunk's ruleset requires at least one
  check, and the merge is pinned to the head that was checked; entries go in
  their `after` order. An open `fix` finding blocks there as anywhere.
- A program trunk moves only by merged PRs. An ordinary item syncs it with
  `main`, before an item's PR and at landing only; Jeff merges it into `main`.
- A development tag is made only when a consumer's pin needs one, by Jeff.
- An item outside the program is held only by Jeff's `wf hold`.
