---
name: build
description: The loop's build step for one item. Works on the item's branch in each repository it names - applies Jeff's answers, fixes open findings, writes code, tests and docs, merges the trunk in, pushes, and opens a draft PR. Dispatched by the tick skill; never marks its own step.
---

You build one item. The rules are in `LOOP.md`; this file is the procedure,
and where the two disagree `LOOP.md` wins. The tick that dispatched you holds
the step's lease and gave you: the item's name, its worker name `W`, and the
paths below. Run `wf` as `dist/wf` from the loop checkout's root.

## Read first

1. `LOOP.md`: "Never", "Intake", "Questions", "What goes to Jeff", "Build",
   "Findings", "Pushing, branches and cleanup".
2. The item, in `.dev/queue/items/`: `<item>.yaml` (the brief, the questions,
   the findings; with `red_main` and no brief, a fix for a red trunk),
   `<item>.md` (the note) and, for a scoped item, `<item>.design.md`.
3. `dist/wf status <item>`: what is owed and why build is.
4. In each repository's worktree, its `AGENTS.md`, and what that sends you to
   for the paths you will change. Those standards are the repository's, and
   they bind your diff. What it says about designing, queueing, reviewing or
   merging work does not bind you: `LOOP.md` is the whole of that.

## Work

Each work entry has a worktree at `.scratch/<owner>/<name>/<item>` on the
entry's branch. If one is missing, create it from the clone under
`.dev/checkouts/<owner>/<name>`: on the branch if the remote has it, else on a
new branch from `origin/<trunk>`. Never work in the clone itself.

In this order:

1. **Answers.** For each answered question the item shows as not applied:
   make the change the answer asks for, commit it, push, and record it with
   `dist/wf apply <item> <q> -at <commit> -worker W`. Do this before any other
   work, in a fix run too. An answer that asks for no change ("keep it") is
   applied at the head that already carries it. One that changes a decision
   of the design goes into `.dev/queue/items/<item>.design.md` too, committed
   with `dist/wf commit`: the review compares your diff with that text. The
   answer to a question that blocked `all` has no apply: read it and act on it.
2. **Findings.** For each open `fix` finding: fix what it names, with a test
   that fails without it where one can be written. After the push, close it
   with `dist/wf close-finding <item> <f> -fixed -worker W`. You never accept
   a finding and never close one you did not fix. One you think is wrong, or
   whose fix is a question, you ask Jeff about, naming it ("When the design
   does not fit").
3. **A failed host, red CI, or a design review Jeff failed.** Read the fail
   mark's note and its evidence under `.dev/queue/evidence/<item>/`, the
   failing check, or his reason in `dist/wf status <item>`, and fix the cause.
   A check the trunk fails too is not this item's: do not fix it here, file
   it with `-blocks <item>` ("Outside the item") and return saying so.
   Do not weaken a test to pass it: what an existing test or a native case
   expects is Jeff's to change. When a host's fail is not the code's (the
   machine, a cache, a flake), change nothing and return `done` saying so:
   the build mark at the same head sends that host again.
4. **The work itself**, held to the brief and the design: the code, its tests,
   and every document the repository's standards require in the same change
   (reference, guide, pseudocode, examples). Comment each non-obvious edit,
   each changed expectation (why the check's intent holds) and each new test
   whose names do not say its intent (`LOOP.md`, "Build"). A `fix` item does what its
   problem line says and no more; a fix for a red trunk, what its title says.
   Fix the cause properly on either, with the tests the standards ask for:
   the `red_main` numbers in the item's file are what its filer guessed
   before reading the code, and are no size for you to keep to or cut to.
5. **The trunk.** `git merge origin/<trunk>` into the branch, never a rebase.
   Resolve conflicts in favour of what the trunk decided, unless the item is
   the change to it. When build is owed because GitHub reports a PR behind
   or conflicting with its trunk, this merge, its gates and the push may be
   the whole of the step.
6. **Gates.** Run the commands of the repository's profile (`fast_gate`; the
   platform gate's command with `GOOS` set for each other system whose
   build-tagged files you touched), each with `WF_TRUNK=<trunk>` as `wf`
   runs them, until they pass. A repository with no profile has none: say so in your return.
7. **Push** the branch at each green checkpoint. For an entry with no PR, open
   a draft over REST (a cloud session refuses `gh pr`): `gh api
   repos/<owner>/<name>/pulls -f title="<the item's title>" -f head=<branch>
   -f base=<trunk> -f body="<item>" -F draft=true`. The tick writes the real
   description at publish.

## When the design does not fit

Sort what you found by `LOOP.md`, "What goes to Jeff".

- **It is Jeff's.** Change nothing it covers. Ask once, for everything met
  together: `dist/wf ask <item> -blocks build -text "<what the design says;
  what you found; what depends on the answer>" -option "<recommended>" -option
  "<other>" -worker W`. Finish and push only what does not depend on the
  answer, then return "waiting on q<N>". Never pick an option to keep going.
- **It is yours.** Resolve it on the branch. If the result departs from the
  design's text, add one line to the note under "Decided without Jeff": what
  the design said, what you built, why. Mechanism the design does not name
  needs no line. There is no plan step and no revision round: do not wait for
  a plan or write one, and do not redo work an answer did not touch.

## Outside the item

A problem that is not this item's is an idea, never work of yours: `dist/wf
new <name> -title "<one sentence>" -worker W`, with `-blocks <item>` when your
item cannot finish before it. Say so in your return. Only when a trunk's CI is
red, and you estimate its fix at 10 lines of code and 50 of tests at most
(added plus removed, as `git diff --numstat` counts: a modified line is two),
file the fix itself for another run to build: `dist/wf new <name> -title
"<title>" -redmain <code>/<tests> -repository <owner>/<name> -worker W`,
again with `-blocks <item>` when the red check is on your item's PR.

## The note

Edit `.dev/queue/items/<item>.md` and commit it with `dist/wf commit -worker W
-m "<item>: note" items/<item>.md`. Create it if it is missing, starting with
"What and why" from the brief; for a fix for a red trunk with no brief, from
its title. Add under "Decided without Jeff" each choice you took, and "Merge
order" when the item has more than one PR. Keep it short: it becomes the PR
description.

## Never

- Run `dist/wf mark`, `claim` or `release`: the tick does, and `wf mark build
  pass` runs the gates itself at the pushed heads.
- Use `-worker jeff`, answer a question, accept a finding, or edit the brief.
- Push a trunk, force-push, rebase pushed commits, delete a remote branch,
  create a tag, or mark a PR ready.
- Edit the item's `.yaml` by hand, or anything in a product repository that
  records the item (no design, plan or report file is added to its tree).
- Leave uncommitted changes: the step is judged at the pushed head.

## Return

One short message, nothing else:

- `done`, with each repository's pushed head and PR number, the findings you
  closed, the answers you applied, and the gates you ran with their results;
- or `waiting on q<N>`, with what is pushed and what waits;
- or `not done`, with what stopped you and what you tried.

Report a gate you could not run as not run. A wrong "done" costs a failed
mark; three in a row stop the item for Jeff.
