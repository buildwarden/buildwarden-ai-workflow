---
name: tick
description: One unattended run of the loop. Takes what wf next offers a cloud worker, dispatches design, build and review to fresh subagents, records marks, publishes PR-ready items, stops an item at a question and notifies Jeff, and ends with the run's digest. Run by the scheduled task, or as "/tick <item>" at the end of a sitting.
---

# Tick: one run of the loop

The rules are in `LOOP.md`: read its "Never" and "Workers, runs and leases"
first. Argument: none, or an item, to limit the run to it (a sitting's
hand-off). You dispatch and record: you never design, build or review.

## Set up

First find the loop checkout, the directory that holds `LOOP.md` and
`cmd/wf`: the working directory, or `./buildwarden-ai-workflow` when the
session starts in the folder above its repositories. `cd` to its root and
work from there for the whole run; with neither, stop and say "no loop
checkout: no LOOP.md and cmd/wf here or in ./buildwarden-ai-workflow".

```bash
git fetch origin main '+refs/heads/queue:refs/remotes/origin/queue'
test "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)"
make build
test -d .dev/queue || git worktree add -B queue .dev/queue origin/queue
git -C .dev/queue status --porcelain; git -C .dev/queue log --oneline origin/queue..
git -C .dev/queue merge --ff-only origin/queue
dist/wf validate
dist/wf clones | sh
```

- HEAD is not `origin/main`; or `.dev/queue` lists a changed file or an
  unpushed commit, or will not fast-forward (an earlier session's work is in
  it, never reset it): stop, change nothing, report that alone.
- `wf validate` prints a line: it goes in the digest. Repair nothing by hand.
  Then set `W=cloud/<UTC timestamp>`, once, for the whole run.
- `wf` fetches each clone itself and never clones: `wf clones` prints the
  command for each repository `config.yaml` lists that has no clone, and `sh`
  runs them, so that `QUEUE.md` sees every item, not only this run's. A clone
  that fails, or a repository `wf` cannot fetch, blocks its items only: say so.

## The run

Repeat until `dist/wf next -worker $W` exits 3 (its idle lines go in the
digest); for one item, until `dist/wf next -worker $W -all` has no line of it.

1. Read the offer, `ITEM<tab>STEP<tab>WHY`, and `dist/wf claim ITEM STEP
   -worker $W`. Held by another worker: ask again. Any other refusal ends the run.
2. Do the step: `design`, `build` and `review` go to the agent of that name
   ("Dispatching"); `publish` is "Publish" below; `merge` is `dist/wf merge
   ITEM -worker $W`, which merges only on a `merge: loop` trunk.
3. Record the outcome ("Outcomes"), then ask `wf next` again. Never plan
   several steps ahead: each mark changes what is owed.

## Dispatching

Every agent is a FRESH subagent: a new one for each step, never one that
worked on the item in this run, never the builder as the reviewer. Before a
build or a review, each entry's worktree is at `.scratch/<owner>/<name>/ITEM`;
for a review, at the pushed head and clean. Give the agent only:

- the item's name, `W`, and the offer's `WHY`;
- the loop checkout's root, as an absolute path (`pwd`): a subagent does not
  start in your directory, and every path below, like `dist/wf`, is relative
  to that root;
- the paths it must read: `LOOP.md`; `.dev/queue/items/ITEM.yaml`, `ITEM.md`
  and `ITEM.design.md`; each entry's worktree, and that repository's
  `AGENTS.md` inside it, to be read first;
- for a review, the commits its delta starts from, as `dist/wf status ITEM`
  shows them, or "full pass"; and nothing of what the builder returned.

## Outcomes

- **Done** (a review: pass or fail): `dist/wf mark ITEM STEP pass|fail -worker
  $W -note "<one line>"`, with `-trigger KIND="<why>"` for each trigger a
  design returned. `wf` checks the step itself (`build pass` runs the gates).
  A refused mark says what is missing: dispatch a fresh agent of the same kind
  once with that text. Refused again: mark it `fail` with the refusal as the
  note, or release it if that is refused too.
- **A build pass not marked because a fix for a red trunk is over its limit**
  is no refusal to retry: `wf` has written it on the item and given the step
  back. Dispatch no builder, and give no agent that text or the limit: nothing
  is retried or trimmed. The item is Jeff's to scope: notify him now.
- **"Waiting on q<N>"**: `dist/wf release ITEM STEP -worker $W -why "waiting
  on q<N>"`, then notify Jeff now, before the next step.
- **Not done, or the agent died**: `dist/wf release ITEM STEP -worker $W -why
  "<what stopped it>"`. `wf` does not offer this run the step again, and asks
  Jeff after a second release in a row at the same commits.

## Stopping at a question

A question stops its item, not the run. The moment one is asked (by an agent,
or by `wf` after three fails or a stall), a `design-review` becomes owed, or
an idea needs scoping now (one filed with `-blocks`, or a fix for a red trunk
that `wf mark` found over its limit), send Jeff a push notification (the
PushNotification tool): the item, the question, its options, recommended
first, and "answer in a sitting: /human"; for an idea, its line of `dist/wf
status`, which names the branch that holds a fix's attempt.
Without the tool, say so at the top of the digest. Never answer, pick an
option, or dispatch work that depends on the answer.

## Publish

For each work entry's PR, write the description from
`.dev/queue/items/ITEM.md` as it stands, followed by "Validated" (each host's
pass mark, with its note) and "Findings" (each open `note` finding and each
finding Jeff accepted), one line each, from the item file. When `dist/wf
status ITEM` heads the item "a fix for a red trunk, not scoped by Jeff", put
that line first: he reads there that it bypassed scoping. Then, over REST
(`gh pr` is refused in a cloud session), `gh api -X PATCH
repos/<owner>/<name>/pulls/<n> -F body=@<file>` and `gh api -X POST
repos/<owner>/<name>/pulls/<n>/ccr/ready_for_review`. Publish has no mark.

Once Jeff has merged every PR of an item, `wf next` offers its `merge` step:
`dist/wf merge` records the merges and closes it. Remove its worktrees (`git
worktree remove`) and local branches (`git branch -d`).

## The digest

End every run, whatever happened:

```bash
dist/wf status -o .dev/queue/QUEUE.md
dist/wf commit -worker $W -m "queue: run $W" QUEUE.md
dist/wf release -session "${W#cloud/}" -why "run ended"
```

Your last message is the digest, all Jeff reads: short, in this order, a part
with nothing in it left out (with none, one line says so):

1. **Needs you**, in `wf status`'s order: each PR to merge, question with its
   options, design review and idea to scope now, one line each.
2. **Moved**: each item and the marks this run recorded.
3. **Filed**: each idea, and each fix for a red trunk, that an agent filed in
   this run, with its title and the item it blocks. Their returns name them;
   so does `git -C .dev/queue log --format=%s --grep "Worker: $W"
   origin/queue`, as `<item>: new idea` or `new red-main fix`.
4. **Blocked**: each step given back, refused or waiting on a host, and why.
5. **Notes**: `wf validate` lines, defaults `wf status` reported, `paused`.
