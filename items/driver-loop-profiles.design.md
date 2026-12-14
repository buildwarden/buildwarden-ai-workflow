# driver-loop-profiles: a loop profile for each driver repository, design

Each of the five driver repositories gets, on `program/componentization`, the loop profile
`wf` reads at the trunk, so the extractions are gated from their first build. Four are
scaffolds (container, vz, qemu, firecracker) and get a profile, a minimal Makefile and a
pointer in `AGENTS.md`; hyperv has a profile already, which is checked. What the
repositories hold was read at `origin/program/componentization` of each; the drivers' build
tags, hosts and native checks at buildwarden/buildwarden's `origin/program/componentization`
(`driver/`, `docs/development/loop-profile.yaml`); the profile format in `DESIGN.md`,
"Configuration", and `internal/profile`.

## Decisions

1. The brief's approach, unchanged: "One loop-profile.yaml per driver repository at the root
   of program/componentization, modelled on hyperv's and the relay's: version 1, trunk
   program/componentization, fast_gate [make, lint] and [make, test], platform_gate for the
   systems the driver builds for, toolchain_check, native.check for the driver's existing
   hosts (macos-finch and container-any; macos-vz; macos-qemu and qemu-any; linux-kvm;
   windows-hyperv), native.unaffected (docs and repository housekeeping), and triggers
   (security: .github/, Makefile, go.mod, go.sum, loop-profile.yaml and the driver's code
   paths; surface: cmd/ and docs/). A minimal Makefile whose lint and test do nothing until a
   go.mod exists, as the scaffolds' CI already does, so the gate names commands the trunk can
   run. hyperv's existing profile is checked and kept."
2. The four new profiles are the same file but for the hosts and one path (below). Why: one
   shape for the drivers, and the differences are exactly the hosts.
3. `platform_gate` is `goos: [linux, darwin, windows]`, `command: [make, lint]`, in all
   four. Why: each driver's code compiles for all three today (vz and qemu have `unix` and
   `windows` files, firecracker `linux` and `!linux`, container no tags), and the gate runs a
   system only when a changed file is tagged for it.
4. `native.check` is the check buildwarden's profile has for the same host, verbatim; a host
   it gives none (container-any, linux-kvm) gets none. Why: these are the drivers' existing
   checks; a new one is the extraction's, with its "how each host validates".
5. `native.unaffected.<host>`, for each of the driver's hosts: `docs/`, `.github/`,
   `.entire/`, `README.md`, `AGENTS.md`, `CLAUDE.md`, `LICENSE`, `.gitignore`,
   `loop-profile.yaml`. Why: none of them is built or run on a host; hyperv's list plus the
   scaffolds' `.entire/` and `.gitignore`.
6. "The driver's code paths" are `cmd/`, `internal/` and `tools/` (the image tooling moves
   with each driver). Why: the code is not there yet, these are the layout hyperv has and
   the extractions' briefs describe; an extraction that puts code elsewhere adds the path
   to `triggers.security` in the same change, which that change's own edit of
   `loop-profile.yaml` already sends to Jeff.
7. `triggers.security` also lists `.golangci.yml` (it decides what `make lint` checks, as in
   hyperv's), `.entire/` (it names where sessions are recorded, FLOW-18) and, in vz's only,
   `entitlements.plist` (the virtualization entitlement the vz binary is signed with). No
   profile lists `triggers.seam`, as the brief gives none.
8. The minimal Makefile has `lint` and `test` only. Without `go.mod` each prints one line
   saying there is no `go.mod` yet and exits 0; with one, `lint` runs `go vet ./...` and
   `test` runs `go test ./...`, exactly what CI's `go` job runs. Why: the gate names
   commands the trunk can run, and a `go.mod` arriving without the extraction's real targets
   is still vetted and tested, never silently passed.
9. Each scaffold's `AGENTS.md` loses "This repository is not adopted yet: it has no loop
   profile (PROFILE-01) until its phase starts." and gains a pointer: how work is designed,
   queued, reviewed and merged is `LOOP.md` in buildwarden/buildwarden-ai-workflow, this
   repository's profile is `loop-profile.yaml`, and before pushing run `make lint` and
   `make test`. Nothing else in `AGENTS.md`, README or CI changes: the extraction rewrites
   them.
10. hyperv, as Jeff answered q1: its profile's triggers take decision 6's code paths,
    `security`'s `internal/service/` and `cmd/warden-hyperv-service/` becoming `cmd/`,
    `internal/` and `tools/` (`specs/` and the rest kept), and `surface`'s
    `cmd/warden-hyperv-service/` becoming `cmd/`; every other key is kept as it is.
    `AGENTS.md`'s parenthesis listing the security paths follows. Why: the driver
    extract-hyperv brings (`cmd/warden-driver-hyperv`, its code) would otherwise raise
    neither trigger, and the hyperv entry gets the change its pull request needs.

## How it works

Four scaffold repositories, each on `feat/driver-loop-profiles` from
`program/componentization`, in one commit:

- `loop-profile.yaml` at the root: `version: 1`, `trunk: program/componentization`,
  `fast_gate: [[make, lint], [make, test]]`, the platform gate of decision 3,
  `toolchain_check: [go, version]`, then per repository:

  | Repository | Hosts (`native.check`, `native.unaffected`) | Check |
  |---|---|---|
  | container | macos-finch, container-any | macos-finch: `[sh, -c, "finch vm status \| grep -qx Running"]` |
  | vz | macos-vz | `[sh, -c, "codesign -d --entitlements - dist/warden-driver-vz 2>&1 \| grep -q com.apple.security.virtualization"]` |
  | qemu | macos-qemu, qemu-any | each: `[qemu-system-aarch64, --version]` |
  | firecracker | linux-kvm | none |

  and `triggers`: `security: [cmd/, internal/, tools/, .github/, .entire/, Makefile,
  .golangci.yml, go.mod, go.sum, loop-profile.yaml]` (vz adds `entitlements.plist`),
  `surface: [cmd/, docs/]`. A short comment heads the file, as hyperv's does.
- `Makefile` at the root, decision 8.
- `AGENTS.md`, decision 9.

hyperv, on the same branch, one commit, decision 10:

- `loop-profile.yaml`: `triggers.security: [cmd/, internal/, tools/, specs/, .github/,
  Makefile, .golangci.yml, go.mod, go.sum, loop-profile.yaml]`, `triggers.surface: [cmd/,
  docs/]`; the comment above them still says why the list is wide, now of the driver's and
  the service's code. Nothing else in the file changes.
- `AGENTS.md`: the parenthesis in "Working here" names `cmd/`, `internal/` and `tools/` (the
  driver's and the service's code) where it named the service's code and its command; the
  rest of the line and of the file is kept.

The five pull requests are independent and merge in any order. The profiles are read only
once `config.yaml` names them with `program/componentization` as each repository's first
trunk (Jeff's, after the merge); until then `CheckTrunk` would refuse the profiles against
`main`, so this item's own build of the four scaffolds runs with no gate, as its build mark
will say. hyperv's entry is gated by its profile as it stands at the trunk, which
`config.yaml` already names: `make lint` and `make test` run, its change to
`loop-profile.yaml` raises `security` at the build mark, and every file it changes is in
`native.unaffected.windows-hyperv`, so no native step. The vz check warns at a machine's install until extract-vz's `make build` writes
`dist/warden-driver-vz`; a check only warns.

## What a user sees

None: no command, configuration, output or guide of BuildWarden changes.

## Defaults and fallbacks

- The Makefile's `lint` and `test` with no `go.mod`: one line saying so, exit 0
  (decision 8). With a `go.mod`: `go vet ./...` and `go test ./...`.
- A host with no `native.check` entry (container-any, linux-kvm) runs no check at install.

## Security

The profiles decide which changes reach Jeff's review (`triggers.security`) and which
re-run a native host (`native.unaffected`). The posture holds: every path that builds, signs,
lints or runs a driver, or records sessions, is under `security`; `unaffected` lists only
files that no host builds or runs; and a change to the profile itself is under `security`,
so narrowing a list later reaches Jeff. A path an extraction adds outside `cmd/`,
`internal/` and `tools/` is caught by that extraction's own change to `loop-profile.yaml`.

## Tests

- Each of the five profiles at the branch head is read by `wf`'s reader without error:
  `profile.Parse`, then `CheckTrunk` against `program/componentization` (a scratch check in
  the loop checkout, not committed).
- On each, `Triggered` gives `security` for `.github/workflows/ci.yml`, `Makefile`,
  `go.mod`, `go.sum`, `loop-profile.yaml`, `cmd/x/main.go`, `internal/x/x.go` and
  `tools/x/x.sh`, plus `.entire/settings.json` on the four scaffolds, `entitlements.plist`
  on vz and `specs/x.md` on hyperv; `surface` for `docs/x.md` and `cmd/x/main.go`; and
  nothing for `README.md`. On hyperv, `cmd/warden-driver-hyperv/main.go` and
  `internal/driver/x.go` give `security`, the first `surface` too, as
  `internal/service/x.go` and `cmd/warden-hyperv-service/main.go` still do.
- On each, for each of its hosts, `Reaches` with `[docs/x.md, README.md, .github/x.yml]`
  is empty and with `[Makefile]` or `[go.mod]` is not; `Native.Check` is the table's, and
  hyperv's is `[sc.exe, query, vmms]` as before.
- In each scaffold worktree, `make lint` and `make test` print the no-`go.mod` line and
  exit 0; with a scratch `go.mod` and a package with a `go vet` error, `make lint` fails,
  and with a failing test, `make test` fails. The scratch files are not committed.
- The item names no host: nothing it changes is built or run on one.
