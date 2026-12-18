# extract-vz: the vz driver moves to `buildwarden/buildwarden-driver-vz`, design

The vz driver is already the binary `warden-driver-vz` (k2-vz-binary): `cmd/warden-driver-vz`
over `driver/vz`, built with cgo on darwin/arm64 and signed with `entitlements.plist` by
buildwarden's `make build`. This item copies it, its image tooling, its signing, its tests and
its user docs into `buildwarden/buildwarden-driver-vz`, built against the kit at a commit,
with no change of behaviour, and marks the copy left in buildwarden frozen. What was read:
buildwarden at `origin/program/componentization` (d0285551), the driver repository at its own
(32fba1e, the scaffold with its loop profile), `specs/driver-contract/v1.md`, k2-vz-binary's
design and note, and the extract-container and extract-firecracker designs.

## Decisions

1. **The brief's approach, unchanged.** "Convert and move in one step, onto the driver
   repository's program/componentization. It is a binary already (cmd/warden-driver-vz, cgo,
   signed with the virtualization entitlement): driver/vz, its command, tools/vz-image-prep and
   the signing in make build move; CI builds and tests what a Linux runner can, and native
   validation on macos-vz is the proof (the macOS-runner idea stands). The driver's tests, its
   image tooling and its user docs move with it; the book keeps a pointer. go.mod requires
   github.com/buildwarden/buildwarden at a kit commit (a pseudo-version, moved by an ordinary
   item). Adoption: CI (test, lint, and the driver conformance suite at the kit pin), the real
   make targets behind the profile driver-loop-profiles added, and AGENTS.md's "how each host
   validates". In buildwarden a second work entry marks the copy left there frozen (changes go
   to the driver's repository)."
2. **"Moves" is a copy.** Nothing is removed from buildwarden: `driver/vz`,
   `cmd/warden-driver-vz`, `tools/vz-image-prep`, `entitlements.plist`, and the build and
   signing of `dist/warden-driver-vz` in its `make build`, stay there, frozen. Why: removing
   the copy is out of scope (K3b), and a copy that `make build` no longer signs is a copy
   removed.
3. **The kit pin is one commit, and the moved code is that commit's.** `go.mod` declares
   `module github.com/buildwarden/buildwarden-driver-vz`, `go 1.26.3`, and requires
   `github.com/buildwarden/buildwarden` at the head of its `program/componentization` when the
   build starts, as `go get github.com/buildwarden/buildwarden@<commit>` records it. Every
   moved file is copied from that commit. `go.mod` names `cmd/warden`, `cmd/relay`,
   `cmd/warden-io` and `conformance/driver/cmd/driver-conformance` of that module as tools,
   so every program a validation needs is built from the pin, never from a checkout. Why:
   Jeff's decision that warden, the suite and the Go relay are built at the kit pin.
4. **Where each file goes.**

   | From buildwarden | To the driver repository |
   |---|---|
   | `driver/vz/` (code, cgo bindings, tests) | `internal/vz/` |
   | `cmd/warden-driver-vz/` | `cmd/warden-driver-vz/` |
   | `tools/vz-image-prep/` | `tools/vz-image-prep/` |
   | `entitlements.plist` | `entitlements.plist` |
   | `.golangci.yml` | `.golangci.yml` |
   | `conformance/driver/static_test.go`, `TestStaticVZ` and what it needs | a test under `cmd/warden-driver-vz/` |
   | drivers.md, "VZ Driver" (all its subsections); installation.md, "VZ driver" and "First-time VZ Setup" | `docs/guide.md` |
   | overview.md, the `vz run` and `vz reap` pseudocode and the paragraph above it | `docs/how-it-works.md` |

   Why: `cmd/`, `internal/`, `tools/` and `entitlements.plist` are the paths the
   repository's profile already gates; FLOW-15 binds a change to the driver's flow to its
   pseudocode, which must then be in the repository the change is made in.
5. **Only the moved code changes, and only for the move.** Against its source at the pin, a
   moved file differs in its import paths, the bug address (decision 6), and comments that
   name a new path. Every message, fix text included, is unchanged: none names buildwarden's
   tree (`make build` and `entitlements.plist` are this repository's too). The history keeps
   the move apart: the first commit is the files as they are at the pin with only import paths
   changed, so the review diffs the later commits.
6. **The bug address is the driver repository's.** `describe`'s `bug_url` becomes
   `https://github.com/buildwarden/buildwarden-driver-vz/issues/new`. Why: Jeff's answer for
   extract-container (q1, 2026-12-16), that reports land where fixes are made; the copy in
   buildwarden keeps its own.
7. **The make targets** (the profile's `lint` and `test` become the real ones; the no-`go.mod`
   branch goes):
   - `build`, on an Apple Silicon Mac: into `dist/`, `warden-driver-vz` with cgo, then `sign`;
     and from the pin, without cgo, `warden` for the host, `warden-relay-darwin-arm64` and
     `warden-io-darwin-arm64`. `dist/warden` finds the driver beside itself, and the driver
     its relay and `warden-io` beside itself (the kit's lookups). On any other host `build`
     builds nothing and exits 2 with the line of "What a user sees".
   - `sign`: buildwarden's target as it is, `CODESIGN_IDENTITY` (default `-`) and its two lines.
   - `test`: `go test ./...`. `lint`: `gofmt -l` (fails on any file listed), `go vet ./...` and
     `golangci-lint run`, honouring `GOOS`.
   - `driver-conformance`: the pinned suite (`go tool driver-conformance`) against `DRIVER`
     (default `dist/warden-driver-vz`) with `DRIVER_CONFORMANCE_FLAGS`, as buildwarden's.
   - `tidy`: `go mod tidy`. `clean`: removes `dist/`.
8. **The static tier runs in `make test`.** The moved `TestStaticVZ` builds the driver for the
   host and runs the pinned suite's static tier against it, as it does in buildwarden: off an
   Apple Silicon Mac that is the build with the stub bindings. Why: the fast gate and CI then
   check the contract on Linux, where no vz build runs.
9. **CI** (`.github/workflows/ci.yml`; `ci-ok` stays the one required check and needs every
   job; `flow18.yml` unchanged), on `ubuntu-latest` only, hardened as hyperv's (read-only
   token, no secret, checkouts without persisted credentials, actions pinned by commit, a
   timeout per job, one run per pull request):
   - `lint`: `make lint`, and with `GOOS=darwin` and `GOOS=windows`; golangci-lint v2.15.0;
   - `test`: `make test`, the static tier included (decision 8);
   - `tidy`: `go mod tidy` leaves `go.mod` and `go.sum` unchanged.

   The cgo build, the signature and the darwin-only tests run in native validation on
   macos-vz (Tests). Why: the brief; a macOS runner is its own idea.
10. **The driver repository's documents.** `docs/guide.md` and `docs/how-it-works.md` hold the
    moved text (decision 4), edited for where things now are: `make build` in this
    repository, which builds `warden` at the pin beside the driver. `README.md` says what the
    repository holds and how to build it, with CONTRIBUTING.md's "VZ driver" prerequisites.
    `AGENTS.md` keeps the pointers it has and gains how the kit pin moves (an ordinary item:
    `go get github.com/buildwarden/buildwarden@<commit>`, `make tidy`), that the flow's
    pseudocode is `docs/how-it-works.md`, that moved comments naming buildwarden's paths
    (`specs/driver-contract/v1.md`) mean buildwarden's, and how `macos-vz` validates (Tests).
    `loop-profile.yaml` is unchanged: its check, paths and triggers already fit.
11. **The copy in buildwarden is marked frozen**, in `AGENTS.md` ("Working here", one line)
    and `docs/book/src/contributing/structure.md` (the entries for `cmd/warden-driver-vz/`,
    `driver/vz/` and `tools/vz-image-prep/`): frozen, no change, fixes and security fixes
    included, until a later step removes it; the driver is developed in
    `buildwarden/buildwarden-driver-vz`. `CONTRIBUTING.md`'s "VZ driver" says the same in one
    line. No code file, test, golden, workflow, Makefile line or the loop profile changes.
    Why: `driver/vz/image.go` is tier 1's bootstrap surface, and a comment there would call
    for a bootstrap review of a comment.
12. **The book keeps a pointer.** The moved sections keep their headings, so links into them
    still resolve, and each body becomes one paragraph linking to the moved text in the driver
    repository's `docs/` on `main`. Every link in the book to a subsection that moved (such as
    `drivers.md#first-time-setup`) is retargeted to the same heading in `docs/guide.md`. In
    drivers.md, "Where a driver comes from" says that `warden-driver-vz` is built in
    `buildwarden/buildwarden-driver-vz`, and that buildwarden's `make build` still builds the
    frozen copy, which a driver from the driver repository, beside `warden` or earlier on
    `PATH`, replaces. installation.md's "From Source" table row for `dist/warden-driver-vz`
    says it is the frozen copy. Every other mention of vz in the book (CLI, configuration,
    the general VM pseudocode) stays: it describes warden's commands or the frozen copy,
    which behaves the same.

## How it works

**buildwarden/buildwarden-driver-vz**, `feat/extract-vz`: the files of decision 4, the module
of decision 3, the Makefile, CI, `README.md`, `AGENTS.md` and `docs/`.

```
make build, on darwin/arm64:
    CGO_ENABLED=1 go build -o dist/warden-driver-vz ./cmd/warden-driver-vz
    sign: codesign --force --sign $(CODESIGN_IDENTITY) --entitlements entitlements.plist
    from the pin, CGO_ENABLED=0:
        dist/warden                    <- github.com/buildwarden/buildwarden/cmd/warden
        dist/warden-relay-darwin-arm64 <- .../cmd/relay      (GOOS=darwin GOARCH=arm64)
        dist/warden-io-darwin-arm64    <- .../cmd/warden-io  (GOOS=darwin GOARCH=arm64)
make build, elsewhere: the refusal line, exit 2, nothing built

dist/warden build --driver vz:
    the lookup finds dist/warden-driver-vz beside warden (DRV-6)
    describe, probe, run as today; the driver's relay and, at image prepare,
    warden-io are the files beside it (relaysource.Bundled, driver.GuestBinary)
```

The driver itself runs as it does in buildwarden: `run`, `reap`, `doctor`, `image-prepare`,
`image-list` and `image-verify` behind `drivercmd.Main`, the main thread locked on
darwin/arm64.

**buildwarden/buildwarden**, `feat/extract-vz`: decisions 11 and 12, documents only.

**Merge order:** the driver repository's pull request first, then buildwarden's (its work
entry is `after` the driver repository's): its pointers and frozen mark name what the first
adds.

## What a user sees

- The driver's commands, flags, keys, exit codes, `describe`, messages and output: unchanged,
  but for `bug_url`, `https://github.com/buildwarden/buildwarden-driver-vz/issues/new`
  (decision 6), which `warden` prints with a driver defect and the build's `driver.json`
  keeps.
- With the driver repository's `dist/`: `warden driver list` shows `vz` at
  `<dir>/warden-driver-vz`, found beside warden; `driver.json` names that file, its digest
  and `found: beside-warden`.
- In the driver repository:
  - `make build`: on an Apple Silicon Mac, `dist/warden-driver-vz` (version `dev`, signed),
    `dist/warden`, `dist/warden-relay-darwin-arm64` and `dist/warden-io-darwin-arm64`, and
    sign's line, `Signed warden-driver-vz with virtualization entitlement (identity:
    <identity>)` or `WARNING: codesign failed; VZ driver will not work without entitlement`.
    Elsewhere, on standard error, exit 2:

    ```
    warden-driver-vz builds only on an Apple Silicon Mac (cgo, Virtualization.framework); make test and make lint run on any host
    ```
  - `make sign [CODESIGN_IDENTITY=...]`, `make test`, `make lint`, `make tidy`,
    `make clean`, and `make driver-conformance [DRIVER=...] [DRIVER_CONFORMANCE_FLAGS=...]`,
    whose exit code is the suite's.
- Docs: `docs/guide.md` and `docs/how-it-works.md` in the driver repository; in the book the
  moved sections are pointers (decision 12).

## Defaults and fallbacks

Added:

- `CODESIGN_IDENTITY` defaults to `-` (ad hoc), and a `codesign` that fails is a warning, not
  a failure of `make build`: buildwarden's `sign` as it is.
- `DRIVER` defaults to `dist/warden-driver-vz`; no `DRIVER_CONFORMANCE_FLAGS` is the suite's
  own default.
- No target sets a version: the driver says `dev`, and a prepared image's layer says
  `prepared by warden dev`, as a source build does today.
- The kit pin is the version `go.mod` requires; every program `make build` and
  `make driver-conformance` build, but the driver, comes from it.

Kept, and relied on:

- The relay (`warden-relay-darwin-arm64`) and `warden-io-darwin-arm64`: beside the driver's
  executable, else built from a buildwarden source tree above it (the kit's lookups). The
  driver repository's tree is not one, so outside `dist/` the driver finds neither and says
  so with the kit's error; changing that is the idea `kit-lookups-outside-warden-tree`.
- Every other default and fallback of the driver (the image cache `~/.cache/warden/images`,
  the invoking user's under sudo; the active image; `[vm]` settings; `reap`'s 10-second wait)
  moves unchanged with its code and its guide text.
- A `warden` that finds no `warden-driver-vz` on `PATH` or beside itself finds none: vz is not
  linked.

## Security

- **The entitled process.** The binary that holds `com.apple.security.virtualization` is now
  built and signed in the driver repository, from its own `entitlements.plist` and the same
  `sign` target; `warden` stays unentitled and without cgo. The driver's ad hoc re-signing of
  its relay copy and its entitlement check move unchanged.
- **What the driver runs.** The host relay, the build's trust boundary, and the `warden-io`
  baked into a prepared image are the files beside the driver, built from the pinned
  buildwarden module, which `go.sum` fixes. Who places them is trusted as who places the
  driver is, as today.
- **The lookup.** The driver is found by K1's lookup (DRV-6), `PATH` first, then beside
  `warden`, the same under sudo, where `warden image prepare` runs it as root. A file earlier
  on `PATH` runs in its place: K1's posture, neither narrowed nor widened.
- **reap** kills a process only on the three-way match of ID, start time and executable, and
  relays by the build's own executable path, as today.
- **Gating.** In the driver repository every change under `cmd/`, `internal/`, `tools/`, CI,
  the Makefile, `go.mod`, `.golangci.yml` and `entitlements.plist` raises `security` by its
  profile. The new CI is hardened as hyperv's (decision 9). Tier 1's bootstrap-surface rule
  (BOOT-07) on `driver/vz/image.go` stays with the frozen copy (the idea
  `driver-repos-bootstrap-check`).
- **The frozen copy** gets no fixes, security fixes included, until K3b removes it: Jeff's
  decision.

## Tests

In the driver repository's `make test`, `make lint` and CI:

- Use case 1: on a clean clone on Linux, `make test` and `make lint` (and with `GOOS=darwin`
  and `GOOS=windows`) pass; `go list -m github.com/buildwarden/buildwarden` is the pin;
  `make tidy` changes nothing; `make build` refuses with the line above and exit 2.
- The moved tests pass, changed only in their import paths, and `describe` reports the
  `bug_url` of decision 6.
- Outside tests, `main`'s package and `internal/vz` import, of buildwarden, only the kit
  boundary's packages (`contributing/structure.md`).
- Decision 8's static tier.
- Review checks decision 5 with a diff of each moved file against its source at the pin.

In buildwarden: `make test` and `make lint` pass; each pointer links to a file and heading
that exist on the driver repository's branch; no link in the book targets a heading that left
it.

On host `macos-vz`, in the item's worktrees at the pushed heads, with no other
`warden-driver-vz` on `PATH` and an image prepared in `~/.cache/warden/images`. These are what
the driver repository's `AGENTS.md` states as how `macos-vz` validates:

1. Build: `make build`, `make test` (the darwin-only tests: live `reap`, the main goroutine)
   and `make lint`. `dist/warden-driver-vz` carries the entitlement (the profile's check);
   `dist/warden` carries none and was built without cgo (`go version -m`). `dist/warden driver
   list` shows `vz` at `dist/warden-driver-vz`, beside warden.
2. A build: `dist/warden build --driver vz` of a script that fetches over HTTPS runs to its
   end, `warden inspect` verifies its ledger, and `driver.json` names the moved driver, its
   digest and `found: beside-warden` (use case 2).
3. Image prepare: `sudo dist/warden image prepare --driver vz` refreshes the active image in
   place, installing `warden-io` from beside the driver, and a build from it passes with
   `prepared by warden dev`. A session that cannot run `sudo` gives the step back with the
   reason.
4. Ends: `kill -9` of `warden` mid-build, after which the driver tears down by itself; `kill
   -9` of the driver alone, after which `warden` reaps; the driver stopped with `kill -STOP`
   and `warden` killed, after which `warden clean --driver vz` kills the `run` process, the
   relay and removes the work directory, and a second clean removes 0. After each, no
   `warden-driver-vz run`, VM process, `warden-relay-<id>` or `warden-vz-<id>-*` is left
   (`ps -A -ww -o pid,ppid,lstart,args`).
5. The suite: `make driver-conformance`, both tiers, the flags used recorded.
6. Comparison: `doctor`, `image list`, `image verify` and case 2's output against buildwarden's
   `make build` at the pin on the same Mac (its warden and its copy of the driver): they
   differ only in paths, build IDs, digests and the bug address.
