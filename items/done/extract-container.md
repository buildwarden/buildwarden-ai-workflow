# The container driver moves to buildwarden-driver-container, its own repository

## What and why

The container driver is a standalone binary by design (Decision 4; a binary since K1), but its code, CI and native validation live in buildwarden/buildwarden and buildwarden-driver-container is an empty scaffold. Until it moves, its build-link item and its M6 adoption cannot run in its own repository.

Convert and move in one step, onto the driver repository's program/componentization. It is a binary already (cmd/warden-driver-container): driver/container, its command and its image files (holder, netns, relay) move; container stays the default driver name. The driver's tests, its image tooling and its user docs move with it; the book keeps a pointer. go.mod requires github.com/buildwarden/buildwarden at a kit commit (a pseudo-version, moved by an ordinary item). Adoption: CI (test, lint, and the driver conformance suite at the kit pin), the real make targets behind the profile driver-loop-profiles added, and AGENTS.md's "how each host validates". In buildwarden a second work entry marks the copy left there frozen (changes go to the driver's repository).

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).
- The moved driver's `bug_url` is the driver repository's own issues, https://github.com/buildwarden/buildwarden-driver-container/issues/new: reports land where fixes are made (q1, 2026-12-16).
- buildwarden's work entry is after buildwarden/buildwarden-driver-container, so the driver's PR merges first; added to all five extract items (q1, 2026-12-16).

## Decided without Jeff

- The kit pin is the head of buildwarden's program/componentization when the build starts, as `go get <module>@<commit>` records it, and every moved file is copied from that commit: the copy and the moved driver start identical.
- Layout: driver/container to internal/container, cmd/warden-driver-container and cmd/warden-pause (the holder's program) to cmd/: the code paths the repository's profile already gates.
- A dev driver builds its relay, executor and holder from its own source tree, found above its executable as the kit's ModuleRoot finds buildwarden's (never the working directory): the pin's cmd/relay and cmd/warden-io, its own cmd/warden-pause. Today's behaviour carried to the tree the binary is built from, and the Go relay built at the kit pin as Jeff decided; the error outside a tree names the driver's repository.
- go.mod names the relay, the executor, warden and driver-conformance as tools: one pin builds every core program the repository uses.
- make build builds the driver only; make warden builds warden at the pin; make driver-conformance builds the suite at the pin and runs it, as buildwarden's target does.
- CI: test on Linux, macOS and Windows, lint, tidy, and the suite with Docker as buildwarden's integration.yml runs it (shell and exited skipped, both native cases); the static tier also runs in make test, with a runtime and without, as TestStaticContainer does.
- The overview's container and holder pseudocode moves with the user docs: FLOW-15 binds a flow change to its pseudocode, which must be in the repository the change is made in.
- The book's moved sections keep their headings with a pointer, so links still resolve; links to moved subsections are retargeted; book links name main, where the program lands and the book is published from.
- warden's tests that run the container driver, the suite's TestStaticContainer, integration.yml, the release files and the rest of the book's container mentions stay in buildwarden: they exercise or describe the frozen copy, which behaves the same.
- The frozen mark is in buildwarden's AGENTS.md and structure.md, not in the copy's code: a comment in container.go or cmd/warden-pause is under tier 1's bootstrap surface.
- Native cases are K1's container cases (2026-11-22), with buildwarden's copy at the pin run beside the moved driver for the cases that show behaviour is unchanged.
- Filed the idea driver-repos-bootstrap-check: BOOT-07's tier-1 check does not follow a driver to its own repository.
- go.mod's pin reads v0.7.0-dev.6, not a pseudo-version: that development tag points at the pinned commit (848a2027), and go get records the tag. It is the same commit.
- A dev build sets GOOS=linux and CGO_ENABLED=0 and leaves GOARCH to the environment, as today's code does (the host's by default), where the design's pseudocode writes GOARCH=<host>: no behaviour changes in the move.
- The moved code's comments that name buildwarden's paths (specs/driver-contract/v1.md, docs/development/bootstrap.md) are unchanged; the driver repository's AGENTS.md says they are buildwarden's, so the moved files differ from the pin only as decision 4 says.
- The driver's guide adds "Building from source" (the make targets, the dev build's source tree and its error) and "Reporting a defect" (bug_url), and its pseudocode the dev build's source tree: the user-visible and flow changes of decisions 5 and 6 need their reference text (UX-01, FLOW-15).
- The driver repository's history keeps the move apart: the first commit is the files as they are at the pin, with only the command's import changed, so the review's diff against the pin is the later commits.
- After the driver's PR merged, buildwarden's program/componentization (extract-firecracker, #189) was merged into feat/extract-container, on Jeff's word (2026-12-18) and without a claim, since wf owes no build for a PR behind its trunk (the idea loop-pr-ready-behind-trunk): the conflict in AGENTS.md keeps both frozen-copy lines, the trunk's firecracker line first and the container line after it, and the book's pointers merged without conflict.

## Merge order

The driver repository's PR first, then buildwarden's (its work entry is `after` the driver's): its pointers and frozen mark name what the first adds.
