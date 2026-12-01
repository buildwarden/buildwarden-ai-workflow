# CUTOVER.md

From today (the old loop paused in `buildwarden/buildwarden`, stage 3 on a branch here) to the
rebuilt loop running. Each step is **done**, **Jeff's**, or a **product PR** to that repository.

## Steps

1. **Done.** The stage 3 branch, with the converter's output in `tools/convert/testdata/new`.
2. **Done, 2026-12-01.** The old loop's schedules are off (the table below): `priority_confirmed:
   false` alone only pauses them. Nothing is in flight: every open item is held.
3. **Jeff.** Review and merge the stage 3 pull request into `main`, with "Jeff's to decide" below.
4. **Jeff, dry run** in a cloud session started in this repository at `main`: clone
   `buildwarden/buildwarden` and `buildwarden/buildwarden-relay` under `.dev/checkouts/`, push a
   throwaway branch to each, open and close a draft PR with `gh api`. Then check that the session,
   and a commit it made inside a clone, are in `buildwarden/buildwarden-sessions` and nowhere
   public. A push or a recording that fails stops the cut-over: where sessions start is re-decided.
5. **Product PR 1: tier 1 stands alone.** The product's fast gate is `make lint`, which runs
   `tools/tier1`, and `wf mark build` runs that gate. The old loop still builds after it.
   - `tools/tier1/go.mod`: drop the `replace` and the `require` of `tools/workflow`; move into
     `tools/tier1` what `rules/rules.go`, `coupling/coupling.go`, `coupling/frontmatter.go` and
     `diff/diff.go` import from `tools/workflow/check` (the profile parser, the trailers).
   - Remove each check that needs a design in the product's diff, with its `rules.yaml` entry: the
     second finding of `BootstrapSurface` (BOOT-07, `coupling/checks.go:155-159`), `DriversClaim`
     (ORCH-01, `coupling/checks.go:107`), `FrontMatter` (FLOW-02, `coupling/frontmatter.go`). The
     new loop adds no design to a product tree, so an item that changes
     `docs/development/bootstrap.md`, as PR #115 did, could otherwise never pass build.
6. **Product PR 2: the profile and the pointer.**
   - `docs/development/loop-profile.yaml` gains two keys (the lists are proposals to settle there):

     ```yaml
     native:
       unaffected:            # per host, the paths that cannot reach it
         windows-hyperv: [driver/qemu/, driver/vz/, driver/firecracker/, driver/container/, docs/]
     triggers:                # the paths whose change requires Jeff's final design review
       seam: [specs/, conformance/, tools/conformance/, docs/book/src/concepts/seams.md]
       security: [relay/, collector/, ledger/, .github/workflows/, SECURITY.md]
       surface: [cmd/warden/, docs/book/src/guide/]
     ```

   - `tools/workflow/check/profile.go`, in the same PR: `Unaffected map[string][]string` tagged
     `yaml:"unaffected"` in the `Native` struct, and `Triggers map[string][]string` tagged
     `yaml:"triggers"` after it; the same in tier 1's copy from PR 1. Both parsers are strict:
     without this the old loop cannot be rolled back to, and tier 1 fails on every pull request.
   - `AGENTS.md`, "Where things are": one new row, "How work is designed, queued, reviewed and
     merged: `LOOP.md` in `buildwarden/buildwarden-ai-workflow`". The old rows stay until PR 3.
   Without the two keys nothing is refused: every host re-runs on every change and only an agent's
   word raises a design review, which `wf status` reports.
7. **Jeff, in a sitting**, from a checkout of this repository at `main`, creates the `queue` branch
   (rehearsed on a scratch remote on 2026-12-01; `-in` and `-out` are absolute paths):

   ```bash
   make build
   git worktree add --orphan -b queue .dev/queue
   cp tools/convert/testdata/config.yaml .dev/queue/config.yaml   # edit with him; keep paused: true
   go test ./tools/convert -run TestCutover -in <old workflow checkout>/queue -out "$PWD/.dev/queue"
   git -C .dev/queue add -A
   git -C .dev/queue commit -m "Start the queue from the old loop's open items"
   git -C .dev/queue push origin queue            # the one push of queue that is not wf's
   dist/wf validate && dist/wf status
   ```

   Eight items arrive, each held by its old hold, with no mark and a brief that has only its
   problem. `wf-state-migration-step` is left out: the rebuilt `wf` has no migrate step.
8. **Jeff.** Reinstate what the table below lists: on each native machine a dedicated clone of this
   repository, the product clones `wf native -machine M -clones` lists under `.dev/checkouts/`, then
   its installer; then the two cloud scheduled tasks, from `docs/schedules.md`.
9. **Jeff.** Unpause, after steps 5 to 8: `paused: false` in `.dev/queue/config.yaml`, then
   `dist/wf commit -worker jeff -m "unpause" config.yaml`. `wf` takes that change from him alone.
10. **Acceptance** (below).
11. **Jeff.** File what the conversion does not carry, each as an idea or not at all: the 9 open and
    11 deferred entries of the old `backlog/native-gaps.yaml`, and the 20 observations in the five
    groups of `backlog/observations.yaml` that are not queued. The old branch keeps both files.
12. **Product PR 3**, after acceptance: delete `tools/workflow`, `.claude/agents` and the
    `workflow-*` skills, `docs/development/process.md`, `loop-contract.md`, `loop-profile.md`,
    `program.md` and `loop-overhaul.md` (which moves here), the FLOW and LINT entries of
    `tools/tier1/rules.yaml` and the `tools/workflow` lines of `Makefile` and
    `.github/workflows/main.yml`; drop the seven old keys from the profile; make `AGENTS.md` name
    this repository only. Here: delete this file and `tools/convert`, and the old keys from
    `internal/profile`. Archived designs (`docs/design/`) move to this repository in their own PR.

## Disabled on 2026-12-01, and what replaces it

| Disabled | By | It was | Replaced by |
|---|---|---|---|
| the old loop: `priority_confirmed: false` on the `workflow` branch of `buildwarden/buildwarden` | not recorded | running | nothing: that branch stays frozen |
| cloud task "BuildWarden daily loop tick", `trig_01VwugphZAqMEy7SSH79SPEr` | Claude, in Jeff's session | 2:55am America/Los_Angeles, a persistent session | a new task based in this repository, with the tick prompt of `docs/schedules.md`; the old one is re-enabled only to roll back |
| cloud task "BuildWarden morning summary", `trig_019JtGP4CX7YN4GqvLJQMaSt` | Jeff | 7:40am America/Los_Angeles, a fresh session, `claude-sonnet-5-5`, read-only, at most 6 lines or "Quiet night." | the same task with the summary prompt of `docs/schedules.md` (a draft): its own clones `buildwarden/buildwarden` and builds `wf` from `tools/workflow`. Jeff edits and enables it: it was made over the API, and no agent can update it |
| macOS `macbook`: the launch agent `com.buildwarden.native-tick` | Jeff, who uninstalled it | 04:40 | `native/install-macos.sh install`, from this repository's clone there |
| Windows desktop: the scheduled task "BuildWarden native tick" | Jeff | 04:10, then every 6 hours | `native\install-windows.ps1 install`, from this repository's clone there, the old task removed |

## Acceptance

P1's done-when: one item in `buildwarden/buildwarden` and one in `buildwarden/buildwarden-relay`
complete from the new queue: fixes scoped with the `scope` skill, built, reviewed and published by
scheduled ticks, merged by Jeff, closed by `wf merge`. Seen once on the way:

- a session started here is recorded in `buildwarden/buildwarden-sessions`;
- the product item names a native host: its machine's scheduled run validates it and commits
  evidence, and a fix under one driver's directory re-owes only the hosts it can reach;
- the relay has no profile: the build mark and `wf status` say that no gate ran;
- an agent's question notifies Jeff, his answer in the `human` skill resumes the item in that
  sitting, and no step repeats because of it;
- one of the eight converted items is resumed: its design is offered to Jeff, not to a tick.

## Rollback

- Before step 9 nothing runs and there is nothing to undo. From then until product PR 3: set
  `paused: true` (`wf commit -worker jeff`), disable the new schedules, re-enable the old ones and
  set `priority_confirmed: true` on the `workflow` branch, which the converter only read: its
  state is that of 2026-12-01, and what the new loop did since is on `feat/<item>` branches and in
  `queue` here. Product PRs 1 and 2 stay: the old loop builds and reads the profile with them.
- After product PR 3: revert it, then as above.

## Jeff's to decide

Before step 3, what `DESIGN.md` lists under "Provisional": among them the finding classes, the
in-progress cap in place of the collision machinery, program items as ordinary items (`merge: loop`
on each product repository's `program/componentization`, `merge: jeff` on this repository's, the
ten-point merge gate as one bullet of `LOOP.md`), the review triggers, and the choices of the
2026-12-01 amendments. At their steps: step 6's two lists, and who merges on each trunk in step 7.
