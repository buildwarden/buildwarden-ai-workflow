# A tag releases the hyperv driver

## What and why

The Hyper-V driver has no release, so a registry has nothing to point to. A tag `v*` now publishes the
bare `warden-driver-hyperv-windows-amd64.exe`, a registry entry made from its own `describe`, and the
licence texts, by the pattern driver-release set in the qemu driver. A pull request labelled `release`
does a dry run. The network service's release, `service/v*`, does not change.
Brief: https://claude.ai/artifact/596G8AzWTJfKttwEDsS7SV.

## Decided by Jeff

- q1, 2026-12-28 (card): the kit tag v0.7.0-dev.10 is pushed at buildwarden b75450546d52; the driver pins
  it and the check for a tag stays as it is.
- q2, 2026-12-28 (card: "Approve, test on one network"): this item's round runs on the network the machine
  has, unattended. AGENTS.md's rule, that a round of the build link's cases runs in both configurations,
  stays for every other item.

## Decided without Jeff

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
- The kit tag also has explicit-build-input, so what it breaks here is fixed here and no more: `describe`
  has no `containerfile`; `make build-link` names its script with `--script`; the guide and the release
  notes ask for `warden` v0.7.0-dev.10, since dev.9 refuses this driver (tried), and show a build that
  names its script. Image names (vm-image-by-prepared-name) are not here.
- The driver's messages keep saying `--image` where `WARDEN_IMAGE` or `warden.toml` named the image; the
  guide says so. qemu's lost the word by its design, and this item has none.
- `warden`'s releases have no file for Windows, so the guide and the notes give the `go install` line.
- The guide says how to run `warden` and the service's program where neither is on `PATH`: another
  account's elevated shell, and PowerShell. The service's installed copy cannot uninstall itself.
- Until the service has a release, docs/service.md builds it from the source archive of the driver's tag,
  with Go alone: Windows has neither make nor git. The guide and the release notes point there.
- The guide's links into buildwarden's configuration page go to the tag v0.7.0-dev.10: `main` has not
  their sections until the program lands.
- Here the rule that reserves `vX.Y.Z` lets by an admin of the organization alone; qemu's texts also
  name a GitHub app.

## Native round

`windows-hyperv`, unattended, after AGENTS.md's checks "Before the round". No file of the service
changes, so it needs no reinstall, and no case needs elevation. The pin moved: build `warden.exe` and
the suite again.

The round runs on the one network the machine has (q2); nobody removes a NAT for it. `Get-NetNat`,
or `doctor`'s row `Build network`, says which. With no NAT, or `buildwarden-hyperv-service-nat` alone, it is the service's own, and the commands
below run as written. With a durable network's NAT `<name>-nat` (the last rounds found `warden-dev`),
every command that builds or reads the network names it, or it ends `Not ready` or is refused:

- `doctor` and `build` take `--network <name>`;
- `make conformance-smoke` takes `CONFORMANCE_CONFIG=<file>`, a file under `dist` that holds
  `[driver.hyperv]` and `network = "<name>"`;
- `make build-link` takes `BUILD_LINK_NETWORK=<name>`.

The evidence names the network. With `make test`, `make build`, `make warden` and `make conformance` at
the head:

1. `dist\warden-driver-hyperv.exe describe`: `external.instructions` is docs/service.md on `main`, and
   `capabilities` has no `containerfile`.
2. `dist\warden.exe driver list` shows hyperv as the file in `dist`; `dist\warden.exe doctor --driver
   hyperv` ends `ok`.
3. `make conformance-static`, and `make conformance-smoke`, since the pin moves the kit and the guest
   executor.
4. In a directory that holds a `Dockerfile` and a `build.ps1`: `dist\warden.exe build --driver hyperv`
   is refused (`nothing names what to build`), and so is the same with `--dockerfile Dockerfile`; neither
   makes a VM or an output directory. With `--script build.ps1` the build passes, and its `input:` line
   names the script.
5. `make build-link`, once, on that network: its command lines changed, its lines and their verdicts did
   not. The two configurations' commands differ by `--network` alone, which a unit test holds.
6. AGENTS.md's "A release's file", with the dry run at the head. Its `describe` has the version
   `0.0.0-dryrun` and the page at `v0.0.0-dryrun`, which does not exist.
7. docs/driver.md's digest lines (`Get-FileHash`, `Select-String`) on that file and entry print the
   `location` line.
8. docs/service.md's `& "$env:ProgramFiles\BuildWarden\warden-hyperv-service.exe" request ping`, not
   elevated, answers `"ok":true`. And, in PowerShell in a new directory under `dist`, the lines of its "Get
   it", with `archive/<head>.zip` for the tag's archive, which does not exist yet, write
   `dist\warden-hyperv-service.exe` there; its `version` says `dev (protocol 3)`. It is not installed.
9. The host is as the round found it: no VM, switch or build directory of the round's stays.

## Needs Jeff

- After the merge: push the tag `v1.0.0-dev.1` on `program/componentization`, alone.
- The network service has no release yet, so someone who takes the driver's file must build the service
  from source. A tag `service/v1.0.0`, say, would give them one; it is no part of this item.
