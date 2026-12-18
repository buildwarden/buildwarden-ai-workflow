# extract-container: design

The container driver's code, its holder program, its image files, its tests and its user
docs move from buildwarden/buildwarden to buildwarden/buildwarden-driver-container, on each
repository's `program/componentization`, with no change of behaviour. The driver repository
gets its module, its make targets, its CI and its "how each host validates". The copy left
in buildwarden is marked frozen and the book points to the moved docs. What moves was read
at buildwarden's `origin/program/componentization` (848a2027); the driver repository at its
own (4606beb, the scaffold with its loop profile).

## Decisions

1. **The brief's approach, unchanged.** "Convert and move in one step, onto the driver
   repository's program/componentization. It is a binary already
   (cmd/warden-driver-container): driver/container, its command and its image files
   (holder, netns, relay) move; container stays the default driver name. The driver's
   tests, its image tooling and its user docs move with it; the book keeps a pointer.
   go.mod requires github.com/buildwarden/buildwarden at a kit commit (a pseudo-version,
   moved by an ordinary item). Adoption: CI (test, lint, and the driver conformance suite
   at the kit pin), the real make targets behind the profile driver-loop-profiles added,
   and AGENTS.md's "how each host validates". In buildwarden a second work entry marks
   the copy left there frozen (changes go to the driver's repository)."
2. **The kit pin is one commit, and the moved code is that commit's.** `go.mod` declares
   `module github.com/buildwarden/buildwarden-driver-container`, `go 1.26.3`, and
   requires `github.com/buildwarden/buildwarden` at the head of its
   `program/componentization` when the build starts, as `go get
   github.com/buildwarden/buildwarden@<commit>` records it. Every moved file is copied
   from that same commit. Why: the copy and the moved driver then start identical, and
   the pin and the code cannot disagree.
3. **Where each file goes.**

   | From buildwarden | To the driver repository |
   |---|---|
   | `driver/container/` (code, tests, `images/`, `testdata/`) | `internal/container/` |
   | `cmd/warden-driver-container/` | `cmd/warden-driver-container/` |
   | `cmd/warden-pause/` (the holder's program) | `cmd/warden-pause/` |
   | `.golangci.yml` | `.golangci.yml` |
   | drivers.md, "Container Driver"; configuration.md, "The container runtime" (all its subsections) | `docs/guide.md` |
   | overview.md, "Container driver" and "Namespace holder" | `docs/how-it-works.md` |

   Why: `cmd/` and `internal/` are the code paths the repository's profile already gates
   (`triggers.security`, `surface`); the relay image's Containerfile is inline in the
   driver's code and moves with it. The overview's pseudocode moves too because FLOW-15
   binds a change to the driver's flow to its pseudocode, which must then be in the
   repository the change is made in.
4. **Only the moved code changes, and only for the move.** Against its source at the pin,
   a moved file differs in: import paths; the source tree of a development build
   (decision 5); the bug address (decision 6); and comments that name the new
   paths. The stamp variables (`Version`, `holderImageRef`, `netnsImageRef`) keep their
   names in the new package. Why: the brief's out of scope, "Any change of behaviour".
5. **A development build builds from the driver's own source tree, at the kit pin.**
   Today a `dev` driver cross-compiles `./cmd/relay`, `./cmd/warden-io` and
   `./cmd/warden-pause` in the buildwarden tree it finds above its executable
   (`driver.ModuleRoot`). The moved driver finds, the same way, the first directory above
   its own executable whose `go.mod` holds the line
   `module github.com/buildwarden/buildwarden-driver-container` whole, and never looks at
   the working directory. In that directory it builds, for linux and the host's
   architecture, without cgo: `github.com/buildwarden/buildwarden/cmd/relay` and
   `github.com/buildwarden/buildwarden/cmd/warden-io` (the pin's), and `./cmd/warden-pause`
   (its own). The lookup is the driver's own code: the kit's `ModuleRoot` names
   buildwarden's module, and kit changes are out of scope. Why: it is today's behaviour
   carried to the tree the binary is built from, and it builds the Go relay "from
   buildwarden at the driver repository's kit pin", as Jeff decided.
6. **The bug address is the driver repository's.** `describe`'s `bug_url`, which warden
   prints with a driver defect and the build's record keeps, becomes
   `https://github.com/buildwarden/buildwarden-driver-container/issues/new`. Why: reports
   land where fixes are made, the copy in buildwarden being frozen (Jeff's answer to q1).
7. **Every core program the repository builds is built at the pin, from this module.**
   `go.mod` names the relay, the executor, `warden` and `driver-conformance` (each its
   package path in buildwarden) as tools, so `go mod tidy` keeps what they need and no
   second checkout or version is involved. Why: one pin, moved by one ordinary item.
8. **The make targets.** `build`, `warden`, `driver-conformance`, `test`, `lint`, `tidy`,
   `clean`, as "What a user sees" gives them. `make build` builds the driver only;
   `warden` is a target of its own because warden is not this repository's product.
   `make lint` is `gofmt -l` (fails on any file listed), `go vet ./...` and
   `golangci-lint run`, as hyperv's. The Makefile's no-`go.mod` branch goes.
9. **CI** (`.github/workflows/ci.yml`; `ci-ok` stays the one required check and needs
   every job; `flow18.yml` unchanged):
   - `test`: `make build` and `make test` on `ubuntu-latest`, `macos-latest` and
     `windows-latest`, as buildwarden's `main.yml` runs the driver today;
   - `lint`: `make lint` on `ubuntu-latest`, golangci-lint v2.15.0 as buildwarden's CI;
   - `tidy`: `go mod tidy` leaves `go.mod` and `go.sum` unchanged;
   - `conformance`, on `ubuntu-latest` with Docker: `make build`, then `make
     driver-conformance` with `--driver-arg=--runtime=docker --base-image alpine:3.20
     --skip shell --skip exited`, first with `--smoke`, then in full, as buildwarden's
     `integration.yml` runs it today (`shell` needs a terminal, `exited` a kill from
     inside: both are native cases).
10. **The static tier runs in `make test`.** A test of the driver repository builds the
    driver and runs the suite's static tier against it, with a fake runtime that answers
    and with none, as buildwarden's `TestStaticContainer` does. Why: the fast gate then
    checks the contract without a container runtime.
11. **What stays in buildwarden, unchanged.** warden's own tests that run the container
    driver (`cmd/warden`'s, `test-integration.sh`), the suite and its
    `TestStaticContainer`, `integration.yml`, `make build`'s copy of the driver,
    `.goreleaser.yaml`, `release.yml` (the support images), `install.sh`, the tier-1
    rules, `specs/metadata-environment-container/`, and every other mention of the
    container driver in the book (installation, first build, the CLI, the configuration
    reference tables and environment variables). They describe or exercise the frozen
    copy, which behaves the same. Why: removing the copy and releasing are out of scope.
12. **The copy in buildwarden is marked frozen** in the two maps a developer reads:
    `AGENTS.md` ("Working here") and `docs/book/src/contributing/structure.md` (the
    entries for `driver/container/`, `cmd/warden-driver-container/` and
    `cmd/warden-pause/`). Each says: frozen, no change, fixes and security fixes included,
    until a later step removes it; the driver is developed in
    buildwarden/buildwarden-driver-container. No code file of the copy changes. Why: a
    comment in `driver/container/container.go` or `cmd/warden-pause/` is under tier 1's
    bootstrap surface and would call for a bootstrap review of a comment.
13. **The book keeps a pointer.** Each moved section keeps its heading, so links into it
    still resolve, and its body becomes one paragraph that links to the moved text in the
    driver repository's `docs/` on `main` (where the program lands; the book is published
    from `main`). Every link in the book to a subsection that moved (`#finchs-vm`,
    `#a-path-or-another-runtime`) is retargeted to the same heading in `docs/guide.md`.
14. **The driver repository's `AGENTS.md` and README** say what the repository holds, how
    it is built, tested and run beside warden, how the kit pin moves (one ordinary item:
    `go get github.com/buildwarden/buildwarden@<commit>`, `make tidy`), that the flow's
    pseudocode is `docs/how-it-works.md` (FLOW-15 here), and how each host validates
    (macos-finch, container-any: the cases in "Tests"). `loop-profile.yaml` is unchanged:
    its paths and hosts already fit.

## How it works

**buildwarden/buildwarden-driver-container**, `feat/extract-container`: the files of
decision 3, the module of decisions 2 and 7, the Makefile, CI, AGENTS.md and README.

```
run of a dev driver (Version "dev": every build this repository makes),
relay_image unset or "dev":
    root := first directory above the driver's executable whose go.mod
            declares github.com/buildwarden/buildwarden-driver-container
    none -> fixable error ("What a user sees"); nothing is created
    in root, GOOS=linux GOARCH=<host> CGO_ENABLED=0:
        go build github.com/buildwarden/buildwarden/cmd/relay      -> image warden-relay:<build id>
        go build github.com/buildwarden/buildwarden/cmd/warden-io  -> the staged executor
        go build ./cmd/warden-pause                                -> image warden-holder:<content hash>
    everything else as today
```

A stamped driver, which this item never builds, behaves as today: the release's relay
image, the support images by digest, `warden-io` beside its own executable.

Using it: `make build` and `make warden` put `dist/warden-driver-container` and a
`dist/warden` built at the pin side by side; warden finds the driver beside itself
(driver lookup: `PATH` first, then warden's directory), so it takes over from any copy
buildwarden's `make build` made, unless another is on `PATH`.

**buildwarden/buildwarden**, `feat/extract-container`: `AGENTS.md`, `structure.md`
(decision 12) and the pointers of decision 13 in `guide/drivers.md`,
`guide/configuration.md`, `concepts/overview.md`, `getting-started/installation.md`,
`getting-started/first-build.md` and `guide/cli.md`. No code.

**Merge order:** the driver repository's PR first, then buildwarden's, whose pointers and
frozen mark name what the first adds; buildwarden's work entry is `after` the driver
repository's, so `wf merge` keeps that order.

## What a user sees

- The driver's commands, flags, keys, environment variables, exit codes, `describe`,
  messages and output: unchanged, but for the two below.
- A dev driver outside its source tree, where today's says "not inside a buildwarden
  source tree", fails with:

  ```
  building github.com/buildwarden/buildwarden/cmd/relay from source: <executable> (version dev) is not inside a buildwarden-driver-container source tree
    To fix: run 'make build' in the container driver's source tree (buildwarden/buildwarden-driver-container) and use its dist/warden-driver-container
  ```

  (with the package it was building: the relay, the executor or `./cmd/warden-pause`).
- `describe`'s `bug_url`, and with it the bug text of a driver defect and the build's
  record of the driver: `https://github.com/buildwarden/buildwarden-driver-container/issues/new`
  (decision 6).
- In the driver repository (`EXE` is `.exe` on Windows):
  - `make build`: `dist/warden-driver-container$(EXE)`, version `dev`;
  - `make warden`: `dist/warden$(EXE)` from the pin's `cmd/warden`, without cgo;
  - `make driver-conformance [DRIVER=...] [DRIVER_CONFORMANCE_FLAGS=...]`: builds
    `dist/driver-conformance$(EXE)` at the pin and runs it against `DRIVER`, its exit
    code passed on;
  - `make test`, `make lint`, `make tidy` (`go mod tidy`), `make clean` (removes `dist/`).
- Docs: `docs/guide.md` and `docs/how-it-works.md` hold the moved text; in the book the
  moved sections are pointers (decision 13).

## Defaults and fallbacks

- A dev build's relay (relay_image unset, or `"dev"` in any build), executor and holder:
  built from the driver's source tree as decision 5 gives; no tree is the error above.
- No target sets a version: every build is `dev`.
- Holder and sidecar image references unset (no release here): built from the embedded
  Containerfiles, tagged by content hash, as today.
- `make driver-conformance`: `DRIVER` defaults to `dist/warden-driver-container$(EXE)`;
  no `DRIVER_CONFORMANCE_FLAGS` is the qualification tier, as buildwarden's target.
- Every other default, override and fallback of the driver (runtime detection and its
  waits, `start_finch_vm`, the subnet blocks and their retries, the release relay image,
  `warden-io` beside a stamped driver) moves unchanged with its code and its guide text.

## Security

- **What a dev driver compiles and runs on the host.** The source moves from the
  buildwarden tree above the binary to the driver repository's tree above the binary and
  the pinned buildwarden module, which go.sum fixes. The rule that protects it holds:
  the tree is found from the executable only, never from the working directory, so a
  repository being built is never compiled.
- **The trusted support images.** The holder (run before isolation) and the
  `--privileged` sidecar move with their Containerfiles unchanged, the sidecar's base
  still pinned by digest.
- **Gating.** Tier 1's bootstrap-surface rule (BOOT-07) stays with the frozen copy; in
  the driver repository every change under `cmd/` and `internal/`, and to CI, the
  Makefile and `go.mod`, raises `security` by its profile, so reaches Jeff's review.
- **The frozen copy** gets no fixes, security fixes included, until K3b removes it:
  Jeff's decision, recorded as a risk in the program doc.

## Tests

In the driver repository's `make test` and CI:

- Use case 1: on a clean clone, `make test` and `make build` pass on Linux, macOS and
  Windows; `go list -m github.com/buildwarden/buildwarden` is the pin; `make tidy`
  changes nothing.
- The moved tests pass, changed only in their import paths (decision 4).
- `describe` reports the `bug_url` of decision 6.
- The source tree: walking up from a test executable in a temporary tree, the lookup finds
  a `go.mod` declaring the module whole, refuses one declaring buildwarden's module or a
  longer path that starts the same, ignores a tree in the working directory, and outside
  any tree gives the error above, exactly; with a fake `go` first on `PATH` that records
  its calls, a dev build's relay, executor and holder are built with the three package
  paths of decision 5, in the found root, with `GOOS=linux CGO_ENABLED=0`.
- Decision 10's static tier, with and without a runtime.
- CI's `conformance` job, smoke then full (decision 9).
- Review checks decision 4 with a diff of each moved file against its source at the pin.

In buildwarden: `make test` and `make lint` pass; each pointer links to a file and heading
that exist on the driver repository's branch; no link in the book targets a heading that
left it.

Native, in the item's worktrees, with no other `warden-driver-container` on `PATH`; first
`make build`, `make warden`, and `make build` in a buildwarden worktree at the pin:

- **macos-finch** (finch, its VM running), K1's cases against the moved driver:
  1. `dist/warden driver list` names container at the worktree's
     `dist/warden-driver-container`, found beside warden; `doctor` reports
     `container runtime: finch` and `ok`;
  2. a default build of a Containerfile that fetches over HTTPS succeeds, its ledger
     verifies, `inputs/` holds the Containerfile and `build.sh`, and `driver.json` names
     the moved driver, its digest and `found: beside-warden` (use case 2);
  3. `warden shell` under `script(1)`: `exit 7` gives 7 and `exit 0` gives 0;
  4. `relay_image = "dev"` builds the relay from source (decision 5); a relay image that
     cannot be pulled fails with no fallback;
  5. mid-build, SIGINT (130), SIGTERM (1), the driver killed, and warden killed: none
     leaves a container, network or waiter, and a later `warden clean` removes what the
     last left;
  6. runtime selection: `--runtime`, `WARDEN_CTR_CLI` and `[driver.container] cli`
     naming finch build, and naming a runtime that is not installed is refused before
     any output directory exists; with `finch vm stop`, a build starts the VM and says so, and with
     `start_finch_vm = false` is refused with the fix;
  7. `make driver-conformance DRIVER_CONFORMANCE_FLAGS="--driver-arg=--runtime=finch
     --base-image alpine:3.20 --skip shell"`: every verdict `ok` (shell is case 3);
  8. cases 1, 2, 4 and 6 again with buildwarden's warden and driver at the pin: the same
     outcomes and messages, apart from paths, build IDs, digests and the bug address.
- **container-any** (the machine's own runtime, docker or podman; on Windows the `.exe`
  names): cases 1, 2, 5 (on Windows, Ctrl-C and the driver and warden killed), and 7 with
  that runtime and `--skip shell`, `orphaned` and `exited` among the verdicts; then case 8
  for cases 1 and 2.

The Linux-native runtime cases wait for Jeff's cloud Linux machine, which this item does
not name; CI's Docker job is the Linux run meanwhile.
