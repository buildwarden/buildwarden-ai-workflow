# Land the componentization program: one squash merge per repository from program/componentization to its trunk, the final tags, and FLOW-20 retired (program-north-star Decision 12)

Converted from the old loop's queue file `queue/program-land.yaml` by `tools/convert`. The brief holds the old source text as its problem; its other parts are not written yet, so the item's next step is a scope sitting with Jeff.

## Design

The old loop's design is `docs/design/program-land.md` on `feat/program-land` of buildwarden/buildwarden: not written. No mark carries it over: on resume the design is owed again, as `items/program-land.design.md`, starting from that text.

## Not carried over

- status queued, round process, phase 1, kind "process"
- areas [], seams [], declared at ""
- alters_relationships unset, design_review ""
- steps: x1-answer-q1 pending, x1-design pending

## History in the old loop

- 2026-11-22T23:39:47Z human/jeff: queued at position 5 (asked 99)
- 2026-11-22T23:39:47Z human/jeff: on hold (q1, resumes: every program trunk has the program's last phase merged): Held until the program's end (program-north-star Decision 12): program-land lands the componentization program, so it starts only once every program trunk has the program's last phase merged. Resume then, or earlier on Jeff's word for an early landing.

The old loop's problem text, replaced by the brief on 2026-12-30: Filed by program-north-star's state step (x4-state, item 5) on Jeff's word, 2026-11-22: docs/design/program-north-star.md, Decision 12. The program ends with one human squash merge per repository; this process item closes it. Done-when: the loop's evidence in each landing PR (every component, built from its repository at its program trunk, passes its CI and conformance suites at the other components' -rc tags, and TEST-08 and the blocking native validations pass at those heads; no ledger working draft still marked unreleased; every program-sync item merged). Before the landing PRs open the loop tags each program trunk's head program/componentization-final, recorded. Its design names one PR per repository from program/componentization to its trunk, body from wf program-body; Jeff squash-merges each, specifications first, then this repository, the relay and the drivers. Its own PR retires FLOW-20 and every program-trunk clause (its design review is Jeff's, a5 (b)); its state step drops program_trunk from config.yaml; its Close resumes every item held until the program's end, each returning to Design, recorded. Estimate: the process size row, 4 steps + 1 state step.

## Decided by Jeff

- 2026-12-30 10:13 PT (card, "Take the program's landing on main off hold and plan it now?"): "Yes, bring me a landing plan".
- 2026-12-30 10:14 PT: "What I think I want to do is not just do the merge with domain as a part of it, but then also cut one
  final round of tags and linkages underneath the idea that it's a release candidate for the 1.0 release." (domain: main)
- 2026-12-30 11:28 PT (card, "Approve the landing plan, with its three recommendations?"): "Save the rc name for later": "The
  landing uses one more -dev round. rc.1 is cut once post-quantum certificates and the security items are in."
- 2026-12-30 15:38 PT (q2, card, "Release the Hyper-V network service for the first time in this round?"): "Yes, release service
  v0.1.0".

- 2026-12-30 16:02 PT (card, "Approve the detailed landing design, and file its twelve queue items?"): "Approve and file
  them". Filed the same day, with this item's nine entries.
- 2027-01-02 04:53 PT (q3, card, "Approve two loop settings for the landing: profiles off, Mac takes all nine
  repositories?"): "Approve both". The six `profile:` lines are out of `config.yaml` and go back after the nine
  merges; the Mac serves driver-hyperv, driver-firecracker and registry too.
- 2027-01-02 08:28 PT (card, "Let me remove C/C++ from code scanning on buildwarden/buildwarden?"): "Yes, change it for
  me". It was already out when the session looked: the setting was changed at 04:54 PT to Actions and Go.

## Decided without Jeff

In the design (`program-land.design.md`), 2026-12-30:

- `driver-release` accepts a pre-release on the program branch or `main` from the round's warden on: the drivers run
  it from their kit pin, and could not release from `main` otherwise.
- warden's release gains a Windows x86-64 file: use case 1 names Windows, and there is none today.
- Every specification is tagged again, and the ledger's ten documents for the first time: all changed, or have no tag.
- The chain is twelve items, proposed in the design and not filed; this one keeps the nine merges into `main`. The
  loop's own change is its own item, `program-end`, because no machine has the clones both would need.
- The title's "squash merge" is the old plan: the brief says a merge commit.
- The service is tagged on the program branch, before the driver and at its commit: its workflow checks no branch,
  and the driver's texts send the reader to its release.
- Its page has the reader compare the installed file's digest with the archive's, which never matches: `round-hyperv`
  corrects it.
- `round-hyperv` leaves out the build link's cases, which need Jeff there: the change does not touch the link.
- The registry's five entries are one pull request, not five, and Jeff's merge as before.
- `round-proof`'s cases are a script on its branch, and firecracker's `setup` gets the driver by its path: the native
  rules refuse the commands as they were written.
- The tags stay for Jeff to push: `LOOP.md` lets no agent make one, though past rounds were pushed by a session on his card.

## The landing branches (2027-01-02)

Each is the program branch's head plus one commit that names `main`; buildwarden's also merges `main`'s two
commits in (the README's Sponsors section).

### buildwarden-specs and buildwarden

- Specs: the `release` workflow takes a pre-release tag that is on `main`. The Makefile sets the pre-release
  rules (`PROGRAM`) by default, in place of `ci.yml`. No tagged directory changed.
- buildwarden: `driver-release` takes a tag on `main` alone. `check-pins.sh` takes a pin at a tag only, whatever
  the pull request's base. UX-03 and ORCH-03 lose the program's leave to break a surface, and the design template
  its "Breaks" section. `released-files.sh` takes `install.sh` from `main`. Links to the other repositories go to `main`.

### Relay and registry

- Relay: a release tag of any kind must be on `main`. Guides, links and the loop's profile name `main`. The relay
  and its images do not change.
- Registry: `main` is the one branch that publishes, and the one `registry add` adds to by default.

### The five drivers

- The same five files in each, worded alike: the profile's trunk, `docs/releasing.md`, `release.yml`'s comment, the
  README and `AGENTS.md`. No code, test or workflow step changes.

### What still says "program", and why

- The changelogs, as history; two test comments that say what a test once allowed; "a program's branch" in general, in
  the specs' tagged texts.
- The workflows' filter `program/**`: it names no one branch, and the program branches are kept until `rc.1`.
- `docs/program/componentization.md` of the loop's repository, named in the relay's `AGENTS.md` and `README.md` and in
  container's and hyperv's `AGENTS.md`. `program-end` moves that file: the idea `texts-name-the-program-document`.

### Decided without Jeff, in the build

- `check-pins.sh` loses its exception for a commit pin on a program branch. The design does not list the script here;
  it only makes the check stricter. The tests that accepted such a pin now expect a refusal.
- The relay's constant `PROGRAM` is removed, not set to `main`: one constant, `MAIN`, holds both kinds of tag.
- The drivers' tag command makes an annotated tag and says `<tag>`, since `v1.0.0-dev.2` is used.
- No driver pull request has the label `release`: only a comment of that workflow changes.

### Seen here

- In throwaway clones with local tags: a pre-release on `main` passes the specs', relay's and drivers' tag checks after a
  merge commit, with the program branch gone too, and one on neither branch is refused. All 22 specification tags pass.
- Until a driver's kit pin moves past v0.7.0-dev.11, its `driver-release` also takes a pre-release on the program
  branch (decision 4).

### Merge order

One merge commit each, in this order, every one after `main`'s run of the one before is green:
buildwarden-specs #39, buildwarden #232, buildwarden-relay #38, buildwarden-driver-container #18,
buildwarden-driver-qemu #13, buildwarden-driver-vz #13, buildwarden-driver-hyperv #14,
buildwarden-driver-firecracker #14, buildwarden-registry #12.

### Not proved before the merges

- A real release from `main` in any repository, and the registry's first publishing from `main`.
- Links between repositories on `main` are dead until the linked one has landed.
- Until the program branch leaves the registry's `github-pages` environment, an old run there could serve the registry as it was.
- buildwarden #232: GitHub's CodeQL default setup fails `Analyze (c-cpp)`, "No source files found": the program
  left no C in the repository. It is not a required check. Settings, Code security, CodeQL: take C/C++ out of
  the default setup's languages, at the merge.
