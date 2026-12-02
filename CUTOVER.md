# CUTOVER.md

From today (the old loop paused in `buildwarden/buildwarden`, the rebuilt loop merged here) to the
rebuilt loop running. Each step is **done**, **Jeff's**, or a **product PR** to that repository.

## Steps

1. **Done.** Stage 3 is merged into `main`, with the converter's output in
   `tools/convert/testdata/new`.
2. **Done, 2026-12-01.** The old loop's schedules are off (the table below): `priority_confirmed:
   false` alone only pauses them. Nothing is in flight: every open item is held.
3. **Done, 2026-12-02: the dry run.** A cloud session started in this repository clones
   `buildwarden/buildwarden` and `buildwarden/buildwarden-relay`, pushes a branch to each, and
   opens and closes a draft PR. Session recording with the Entire CLI was dropped the same day,
   on Jeff's word: a cloud session recorded only when it held this repository alone, never
   linked a commit made in a product clone, and its push to `buildwarden/buildwarden-sessions`
   was refused (HTTP 403). Nothing was ever recorded publicly.
4. **Merged: product PR 1, tier 1 stands alone** (`buildwarden/buildwarden#170`). The product's
   fast gate is `make lint`, which runs `tools/tier1`, and `wf mark build` runs that gate. Tier 1
   no longer imports `tools/workflow` or reads the profile, and has no check that needs a design
   in the product's diff. The old loop still builds after it.
5. **Merged: product PR 2, the profile and the pointer** (`buildwarden/buildwarden#172`).
   `docs/development/loop-profile.yaml` has `triggers` and `native.unaffected`, the old loop's
   strict parser in `tools/workflow/check/profile.go` accepts both, so it can be rolled back to,
   and `AGENTS.md` points to `LOOP.md` here. The old rows stay until the final product PR.
6. **Jeff, in a sitting**, from a checkout of this repository at `main`, creates the `queue` branch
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
7. **Jeff.** Reinstall the two native machines (the table below): on each a dedicated clone of
   this repository, the product clones `wf native -machine M -clones` lists under
   `.dev/checkouts/`, then its installer. Build a product clone before the installer's check
   (`make build` in it): a host's check may read what the build makes, as `macos-vz` reads the
   signature of `dist/warden`, and a fresh clone has none. Done on both machines, 2026-12-02.
8. **Done, 2026-12-02.** The two cloud scheduled tasks, from `docs/schedules.md`: the daily
   tick's task, on the model the old loop's tick used, `claude-opus-5-5`, so that rounds stay
   comparable, with the organization's repositories as its sources; and the morning summary,
   re-pointed by replacing its prompt, and re-enabled.
9. **Jeff.** Unpause, after steps 6 to 8: `paused: false` in `.dev/queue/config.yaml`, then
   `dist/wf commit -worker jeff -m "unpause" config.yaml`. `wf` takes that change from him alone.
   Done, 2026-12-02.
10. **Done, 2026-12-02: acceptance** (below). Two items, both merged that day, each in one build
    and one review with no return: `tier1-rules-home` (`buildwarden/buildwarden#173`) and
    `relay-cargo-package` (`buildwarden/buildwarden-relay#6`).
11. **Jeff.** File what the conversion does not carry, each as an idea or not at all: the 9 open and
    11 deferred entries of the old `backlog/native-gaps.yaml`, and the 20 observations in the five
    groups of `backlog/observations.yaml` that are not queued. The old branch keeps both files.
12. **The final product PR**, after acceptance, deletes the old loop from `buildwarden/buildwarden`.
    It is open and waits for Jeff's merge; what is listed under "Here" waits for that merge.
    - `tools/workflow`, `.claude/agents` and the `workflow-*` skills,
      `docs/development/process.md`, `loop-contract.md`, `loop-profile.md`, `program.md` and
      `loop-overhaul.md` (moved here, to `docs/history/`), the FLOW and LINT entries of `tools/tier1/rules.yaml`
      and the `tools/workflow` lines of `Makefile` and `.github/workflows/main.yml`; the seven old
      keys of the profile; `AGENTS.md` names this repository only.
    - Its Entire set-up: `.entire/`, the Entire hooks in `.claude/settings.json`,
      `.github/workflows/flow18.yml` and `tools/workflow/flow18-check.sh`. The other product
      repositories lose the same files as each is next touched.
    - LINT-01, LINT-02 and LINT-05, which tier 1's own findings cite, get a home in the product
      when the loop rules of `behavioral-linter.md` leave.

    Here, once it is merged: delete this file and `tools/convert`, and the old keys from
    `internal/profile`.
    Archived designs (`docs/design/`) move to this repository in their own PR.

## Disabled on 2026-12-01, and what replaces it

| Disabled | By | It was | Replaced by |
|---|---|---|---|
| the old loop: `priority_confirmed: false` on the `workflow` branch of `buildwarden/buildwarden` | not recorded | running | nothing: that branch stays frozen |
| cloud task "BuildWarden daily loop tick", `trig_01VwugphZAqMEy7SSH79SPEr` | Claude, in Jeff's session | 2:55am America/Los_Angeles, a persistent session | the task "BuildWarden loop tick", with the tick prompt of `docs/schedules.md` and the organization's repositories as its sources; the old one is re-enabled only to roll back |
| cloud task "BuildWarden morning summary", `trig_019JtGP4CX7YN4GqvLJQMaSt` | Jeff | 7:40am America/Los_Angeles, a fresh session, `claude-sonnet-5-5`, read-only, at most 6 lines or "Quiet night." | the same task, its prompt replaced by the summary prompt of `docs/schedules.md` and re-enabled by Jeff, 2026-12-02: it was made over the API, and no agent can update it |
| macOS `macbook`: the launch agent `com.buildwarden.native-tick` | Jeff, who uninstalled it | 04:40 | `native/install-macos.sh install`, from this repository's clone there |
| Windows desktop: the scheduled task "BuildWarden native tick" | Jeff | 04:10, then every 6 hours | `native\install-windows.ps1 install`, from this repository's clone there, the old task removed |

## Acceptance

P1's done-when: one item in `buildwarden/buildwarden` and one in `buildwarden/buildwarden-relay`
complete from the new queue: fixes scoped with the `scope` skill, built, reviewed and published by
scheduled ticks, merged by Jeff, closed by `wf merge`. Seen once on the way:

- the product item names a native host: its machine's scheduled run validates it and commits
  evidence, and a fix under one driver's directory re-owes only the hosts it can reach;
- the relay has no profile: the build mark and `wf status` say that no gate ran;
- an agent's question notifies Jeff, his answer in the `human` skill resumes the item in that
  sitting, and no step repeats because of it;
- one of the eight converted items is resumed: its design is offered to Jeff, not to a tick.

## Rollback

- Before step 9 nothing runs and there is nothing to undo. From then until the final product PR:
  set `paused: true` (`wf commit -worker jeff`), disable the new schedules, re-enable the old ones
  and set `priority_confirmed: true` on the `workflow` branch, which the converter only read: its
  state is that of 2026-12-01, and what the new loop did since is on `feat/<item>` branches and in
  `queue` here. Product PRs 1 and 2 stay: the old loop builds and reads the profile with them.
- After the final product PR: revert it, then as above.

## Jeff's

- To decide, in step 6's sitting: who merges on each trunk, and the machines, in `config.yaml`.
  Since 2026-12-02 a trunk's `merge` may name a machine
  (`buildwarden/buildwarden-ai-workflow#8`), and `config.yaml` gives the program trunks to
  `windows-desktop`. What `DESIGN.md` lists under "Provisional" stays his to revisit.
- When convenient, in the `bw-loop` cloud environment: remove `curl -fsSL
  https://entire.com/install.sh | bash` from its setup script and the entire.com hosts from its
  network list.
- Delete the leftover throwaway branch `claude/quirky-ride-6lcaz9` in `buildwarden/buildwarden`.
  Those in `buildwarden/buildwarden-ai-workflow` and `buildwarden/buildwarden-relay`
  (`diag/recording-2026-12-02`, and the relay's `claude/quirky-ride-6lcaz9`) are already gone.
