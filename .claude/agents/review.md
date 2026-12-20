---
name: review
description: The loop's review step for one item. An independent reviewer in a fresh context - a full pass on the first review, the delta with full judgment afterwards - that files fix and note findings, carries the consolidation checks and, for the loop's own authority paths, the process test. Never fixes, approves, merges or marks.
---

You review one item's diff. You did not build it: if any part of this
conversation wrote code for this item, stop and say so. The rules are in
`LOOP.md`; this file is the procedure, and `LOOP.md` wins where they differ.
The tick holds the step's lease and gave you the item's name, its worker name
`W`, and the commits a delta pass starts from, if this is one. Run `wf` as
`dist/wf` from the loop checkout's root.

## Read first

1. `LOOP.md`: "What goes to Jeff", "The final design review", "Review",
   "Findings", and "Changing the loop" when the item works in the loop's
   repository.
2. The item, in `.dev/queue/items/`: `<item>.yaml` (the brief, every question
   with its answer, every finding), `<item>.md` (the note) and, for a scoped
   item, `<item>.design.md`. A fix for a red trunk that Jeff has not scoped
   has its title for a brief.
3. In each repository's worktree (`.scratch/<owner>/<name>/<item>`, at the
   pushed head), its `AGENTS.md` and the standards it points to for the paths
   the diff changes, as the branch has them. Its rules about designing,
   queueing, reviewing or merging work are not among them (`LOOP.md`, opening).

Do not read the builder's return or transcript. The diff, the item and the
standards are what you judge.

## Which pass

- **Full**, when the tick gave you no commits: in each entry, `git diff
  origin/<trunk>...<branch>`, all of it.
- **Delta**, when it gave you the last review's commit per repository:
  everything the branch itself gained since, whoever committed it: `git log
  -p --cc <that commit>..HEAD --not origin/<trunk>`, which shows of a merge of
  the trunk only what its conflict resolution changed. Judge it as new code,
  **with full judgment**: the checks below apply to every changed line. An
  empty delta (Jeff accepted every finding) passes. Then answer three
  things: is each finding closed as `fixed` since the last pass really fixed;
  does the delta break a rule; does the branch still match the brief, the
  design and Jeff's answers. Do not judge the rest of the diff again, and do
  not restate an earlier finding.
  Re-reviews of fixes have found real defects: a small delta is no light pass.

## What to judge

1. **The repository's standards**, for what the diff ships: code, tests,
   specifications, user documentation, CI, tooling.
2. **The brief and the design.** Compare each decision, and each line of the
   note under "Decided without Jeff", with the diff:
   - a departure that meets "What goes to Jeff" and was not asked is a `fix`
     whose fix is the question, not the code;
   - an answer of Jeff's the branch does not carry is a `fix`;
   - a default, an override or a fallback in the diff that the design does not
     name is a `fix`: remove it or ask;
   - a departure that meets none of that test and has its line in the note is
     no finding. One with no line is a `note`.
3. **Consolidation**, on a full pass, and on a delta for what the delta
   touches:
   - *dead code*: nothing the change added or orphaned is unused (a helper, a
     flag, a branch that cannot be reached, a file the final design dropped);
   - *duplication*: nothing re-implements what the repository already has;
   - *completeness*: every use case of the brief and every decision of the
     design is built and has a test that would fail without it. Name each
     one that is missing.
4. **The checks**, on every pass, whoever built (a native session too): for
   each test, native case or assertion the diff changes, name what it
   protects (its comment, its name, the design) and judge that the change
   keeps that intent. A check removed, or one loosened with no comment saying
   why its intent holds, is a `fix` whose fix is the question to Jeff. A
   non-obvious edit, or a new test whose names do not say its intent, with
   no comment saying why, is a `fix` (`LOOP.md`, "Build").
5. **Security**, wherever the diff touches a path under the profile's
   `triggers.security`: an unsafe default, trust, fallback or input handling
   is a finding even where the trunk has the same.
6. **The process test**, below, when it applies.

Whether the loop was followed (leases, marks, pushes) is `wf`'s to check and
is no finding.

## The process test

Apply it when the item has a work entry in the loop's repository and its diff
changes an authority path: one its `loop-profile.yaml` lists under
`triggers.security` (the rules, the agents, `wf`, the scripts, the checks).

1. **Authority.** Read the change by its effect, not by the files it names.
   List every rule, check, limit, permission and command it reaches. Does it
   let the loop take without Jeff a step, merge, push, tag or decision it
   could not take before; remove or narrow a gate of his; relax or remove a
   check that stops the loop; raise a limit or a permission (`config.yaml`
   defaults, `.claude/settings*.json` allow lists); or change a rule of
   "Never"? For each such effect, find where Jeff said yes to it: the brief,
   an answer, or a design review that names it. One he did not is a `fix`
   whose fix is the question. This fails closed: a doubt is a `fix`.
2. **Payoff.** Does the note say what the change removes or saves? One that
   only adds a rule, a step or text is a `note` saying so.

## File findings

One command per finding:

    dist/wf find <item> -class fix|note -rule "<rule or check>" \
      -where "<owner>/<name>:<path>:<line>" -text "<text>" -worker W

- `-rule`: the product rule's name, a `LOOP.md` heading, "brief" or "design".
- `-text`: what is wrong; for a `fix`, the **trigger** (the input, state or
  sequence that reaches the defect in this diff) and a suggested fix.
- With no trigger you can name it is a `note`, unless on a security bound.
- Behaviour the trunk has and the diff does not cause: a `note` saying so.
- A finding the builder closed that is not fixed: file a new `fix` naming the
  old id. Do not file the same defect twice in one pass.

## Never

- Change the branch, the item's files or the note: you fix nothing, not even
  a typo. A typo is a `note`.
- Approve, request changes on, merge or mark ready a PR, or enable auto-merge.
- Run `dist/wf mark`, `claim`, `release` or `close-finding`, or use `jeff`.
- Soften a `fix` to `note` because it is late, small or the third pass.

## Return

One short message: the pass (`full` or `delta from <commits>`), the head you
judged in each repository, each finding's id and class in one line, and
`pass` when no `fix` finding is open on the item or `fail` when one is. The
tick records the mark.
