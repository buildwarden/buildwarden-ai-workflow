# A tag releases the hyperv driver

## What and why

The Hyper-V driver has no release, so a registry has nothing to point to. A tag `v*` now publishes the
bare `warden-driver-hyperv-windows-amd64.exe`, a registry entry made from its own `describe`, and the
licence texts, by the pattern driver-release set in the qemu driver. A pull request labelled `release`
does a dry run. The network service's release, `service/v*`, does not change.
Brief: https://claude.ai/artifact/596G8AzWTJfKttwEDsS7SV.

## Decided without Jeff

- The kit pin stays at a tag. The builder was told to pin the trunk's commit, as qemu does, but Jeff
  kept this repository's rule twice (k3-hyperv-binary q2, driver-statement-hyperv q1), so it is q1.
- The driver embeds no program under the GPL (its Go modules are Apache, MIT and BSD, and the relay is
  downloaded), so qemu's source pins, offer and kept copy are left out: three files, not seven.
- The file is built, checked and described on GitHub's Windows machine, which can run it, so there is
  no `tools/statement`, and one job does what qemu's two do.
- A release's `describe` links docs/service.md at its own tag; any other build links `main`, as before.
  A default `make build` still takes its version from `git describe`.
- `driver-archive.sh` and its CI steps go: the bare file takes the archive's place, as the brief says.
- docs/service.md gets "Get it", and docs/driver.md "From a release" in place of a new installation
  page. Both say that the driver's file does not hold the service. "Built from one commit" is no
  longer said: what must match is protocol 3, which the driver checks.
- Here the rule that reserves `vX.Y.Z` lets by an admin of the organization alone; qemu's texts also
  name a GitHub app.

## When q1 is answered

With the tag: `make pin-core CORE_TAG=<tag>`; `go get -tool
github.com/buildwarden/buildwarden/cmd/driver-release` and `go mod tidy`; push; put the label `release`
(it exists) on the PR, whose dry run must pass before build does. Tried in a scratch copy at 63ff63c1:
it compiles for Linux and Windows, `make test`'s tests pass, and `entry`, `check` and `licenses` work
on the built file as far as Linux can (its `describe` runs on Windows alone).

## Native round

`windows-hyperv`, unattended, after AGENTS.md's checks "Before the round". No file of the service
changes, so it needs no reinstall, and no case needs elevation. With `make test`, `make build`, `make
warden` and `make conformance` at the head:

1. `dist\warden-driver-hyperv.exe describe`: `external.instructions` is docs/service.md on `main`.
2. `dist\warden.exe driver list` shows hyperv as the file in `dist`; `dist\warden.exe doctor --driver
   hyperv` ends ready.
3. `make conformance-static`, and `make conformance-smoke`, since the pin moves the kit and the guest
   executor.
4. AGENTS.md's "A release's file", with the dry run at the head. Its `describe` has the version
   `0.0.0-dryrun` and the page at `v0.0.0-dryrun`, which does not exist.
5. docs/driver.md's digest lines (`Get-FileHash`, `Select-String`) on that file and entry print the
   `location` line.
6. The host is as the round found it: no VM, switch or build directory of the round's stays.

## Needs Jeff

- q1: the tag v0.7.0-dev.10 on buildwarden.
- After the merge: push the tag `v1.0.0-dev.1` on `program/componentization`, alone.
- The network service has no release yet, so someone who takes the driver's file must build the service
  from source. A tag `service/v1.0.0`, say, would give them one; it is no part of this item.
