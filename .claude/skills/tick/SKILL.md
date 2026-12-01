---
name: tick
description: One unattended run of the loop. Takes what wf next offers a cloud worker, dispatches design, build and review to fresh subagents, records marks, publishes PR-ready items, stops an item at a question and notifies Jeff, and ends with the run's digest. Run by the scheduled task, or as "/tick <item>" at the end of a sitting.
---

# Tick: one run of the loop

The rules are in `LOOP.md`; this is the procedure. Read its "Never" and
"Workers, runs and leases" first. Argument: none, or one item's name, which
limits the run to that item (a sitting's hand-off). You dispatch and record;
you do not design, build or review yourself.

## Set up

From the loop checkout's root:

```bash
git fetch origin main queue
test "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)"
make build
git worktree add -B queue .dev/queue origin/queue 2>/dev/null ||
  git -C .dev/queue reset --hard origin/queue
command -v entire && entire doctor --force && entire status
dist/wf validate
```

- HEAD is not `origin/main`: stop, change nothing, report that alone.
- `entire` is missing, or its status does not name
  `buildwarden/buildwarden-sessions`: go on, and make "sessions not recorded"
  the digest's first line.
- `wf validate` prints a line: it goes in the digest. Repair nothing by hand.
  Then set `W=cloud/<UTC timestamp>`, once, for the whole run.
- For each repository an open item names, `git -C
  .dev/checkouts/<owner>/<name> fetch --prune origin`. `wf` never clones: when
  it prints a clone command, run it. A repository you cannot fetch blocks its
  items only: say so in the digest and go on.

## The run

Repeat until `dist/wf next -worker $W` exits 3 (keep its idle lines for the
digest). A run limited to one item reads `dist/wf next -worker $W -all` and
ends when no line is that item's.

1. Read the offer, `ITEM<tab>STEP<tab>WHY`, and `dist/wf claim ITEM STEP
   -worker $W`. A refused claim is another worker's: ask again.
2. Do the step: `design`, `build` and `review` go to the agent of that name
   ("Dispatching"); `publish` is "Publish" below; `merge` is `dist/wf merge
   ITEM -worker $W`, which merges only on a `merge: loop` trunk.
3. Record the outcome ("Outcomes"), then ask `wf next` again. Never plan
   several steps ahead: each mark changes what is owed.

## Dispatching

Every agent is a FRESH subagent: a new one for each step, never one that
already worked on the item in this run, and never the builder as the
reviewer. Before a build or a review, make sure each entry's worktree exists
at `.scratch/<owner>/<name>/ITEM`; for a review it is at the pushed head with
nothing uncommitted. Give the agent only:

- the item's name, `W`, and the offer's `WHY`;
- the paths it must read: `LOOP.md`; `.dev/queue/items/ITEM.yaml`, `ITEM.md`
  and `ITEM.design.md`; each entry's worktree, and that repository's
  `AGENTS.md` inside it, to be read first;
- for a review, the commits its delta starts from, as `dist/wf status ITEM`
  shows them, or "full pass"; and nothing of what the builder returned.

## Outcomes

- **Done** (a review: pass or fail): `dist/wf mark ITEM STEP pass|fail -worker
  $W -note "<one line>"`, with `-trigger KIND="<why>"` for each trigger a
  design returned. `wf` checks the step itself; for `build pass` it runs the
  gates and records the PRs. A refused mark says what is missing: dispatch a
  fresh agent of the same kind once with that text. Refused again: `dist/wf mark
  ITEM STEP fail -worker $W -note "<refusal>"`, or a release if that is refused.
- **"Waiting on q<N>"**: `dist/wf release ITEM STEP -worker $W -why "waiting
  on q<N>"`, then notify Jeff now, before the next step.
- **Not done, or the agent died**: `dist/wf release ITEM STEP -worker $W -why
  "<what stopped it>"`. Do not retry in this run; `wf` asks Jeff after a
  second release at the same commits.

## Stopping at a question

A question stops its item, not the run. The moment one is asked (by an agent,
or by `wf` after three fails or a stall), or a `design-review` becomes owed,
send Jeff a push notification with the PushNotification tool: the item, the
question, its options with the recommended one first, and "answer in a
sitting: /human". Without the tool, say so at the top of the digest. Never
answer, pick an option, or dispatch work that depends on the answer.

## Publish

For each work entry's PR, write the description from
`.dev/queue/items/ITEM.md` as it stands, followed by "Findings": each open
`note` finding and each finding Jeff accepted, one line each. Then, over REST
(`gh pr` is refused in a cloud session), `gh api -X PATCH
repos/<owner>/<name>/pulls/<n> -F body=@<file>` and `gh api -X POST
repos/<owner>/<name>/pulls/<n>/ccr/ready_for_review`. Publish has no mark.

Once Jeff has merged every PR of an item, `wf next` offers its `merge` step:
`dist/wf merge` then records the merges and closes the item. Remove its
worktrees (`git worktree remove`) and local branches (`git branch -d`).

## The digest

End every run, whatever happened:

```bash
dist/wf status -o .dev/queue/QUEUE.md
dist/wf commit -worker $W -m "queue: run $W" QUEUE.md
dist/wf release -session "${W#cloud/}" -why "run ended"
```

Your last message is the digest, and it is all Jeff reads. Short, in this
order, leaving out a part with nothing in it (with none, one line says so):

1. **Needs you**: each question with its options, design review and PR ready
   for his merge, one line each.
2. **Moved**: each item and the marks this run recorded.
3. **Blocked**: each step given back, refused or waiting on a host, and why.
4. **Notes**: `wf validate` lines, defaults `wf status` reported, `paused`.
