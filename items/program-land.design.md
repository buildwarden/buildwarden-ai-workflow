# Landing the componentization program: design

"The program branch" is `program/componentization`; P is its head. "The round" is the tags under "The
chain". Nothing here tags or merges to `main` without Jeff.

## Decisions

1. **As the brief says.** A: ready the program branch, so that `main` accepts pre-release tags and pins
   until 1.0.0. B: one linked `-dev` round there, in dependency order, then builds with released files
   only on all three machines. C: one merge commit per repository into `main`, specifications first; the
   registry publishes from `main`; the loop's rules drop the program branch; the held items resume.
2. **A change goes in at the only moment that keeps every repository able to release.** Before the
   round: what must be in the tags, and what lets either branch pass. In the landing pull request: what
   names one branch. After it: settings and the loop's own repository. The table is under "What
   changes when".
3. **Until 1.0.0, `main` takes a pin at a release, a `-dev.N` or an `-rc.N`.** It takes no commit pin and
   no `replace` line. A pre-release is a tag nobody can move; a commit pin has no release behind it.
4. **`driver-release` accepts a pre-release on the program branch or on `main`, before the warden tag.**
   Each driver runs it from its kit pin, so a warden tag without this would leave all five drivers unable
   to release from `main` until the next warden.
5. **Every specification is tagged again; no other unchanged thing is.** The harness and all eleven
   specifications changed since their last tags (at least their `go.mod`, which requires the untagged
   harness `v0.3.0-dev.11`). The ledger's ten documents have no tag at all. The hyperv driver has no
   commit since its release, but its kit pin and default relay move, so it is released too.
6. **After the round, the landing pull requests touch no tagged directory of the specifications.** All
   wording inside `conformance/`, the specifications and the ledger is changed before the round.
   Otherwise `main` would differ from its own tags on its first day.
7. **The landing branch is `feat/program-land`, made from P, plus one commit that names `main`.** The
   commits under the tags stay ancestors of `main`, so every tag check, and the one pseudo-version pin
   left (the relay's `parity/gorelay`), holds after the program branches are gone.
8. **warden is released for Windows on x86-64.** Today it has no Windows file, so use case 1 cannot be
   met there.
9. **The Hyper-V network service has its first release in the round, `service/v0.1.0`** (Jeff, q2). No build
   runs on Windows without the service, and today only Go can make it. It is a full version, because its
   workflow publishes no other, and it is on the program branch: that workflow checks the tag's form and no
   branch. It is tagged before the driver, at the same commit, because the driver's release notes and guide
   send the reader to it.
10. **The chain is a chain of items; program-land keeps C.** Each repository waits for a tag of the one
    before, and one item has one head per repository. The loop's own change is a separate item, because
    its profile requires `macos-any` and the Mac has no clone of firecracker, hyperv or registry.

## What changes when

| Repository | Before the round (program branch) | In the landing pull request | After |
|---|---|---|---|
| specs | Wording that says a pre-release belongs to a program branch, in `conformance/`, `build-ledger/README.md`, `speccheck`, `ledgercheck`; README "Releases" (also its `wf tag-next`, which is gone): until 1.0.0 `main` is held to the pre-release rules | `ci.yml` and the Makefile use those rules on `main`; `release.yml` `PROGRAM: main`; README links | |
| buildwarden | `cmd/driver-release/tag.go` (decision 4); `check-pins.sh`, `pin-specs.sh`, `specs/pins_test.go` and the weekly `pin` job, which has no base branch (decision 3); GLOBAL-08, `CONTRIBUTING.md`; `.goreleaser.yaml` and `RELEASE_TARGETS` (decision 8) | `tag.go` accepts `main` alone; the program branch's clauses leave `AGENTS.md`, `CONTRIBUTING.md`, `docs/`, UX-03, `specs/driver-contract/v1.md` and the workflows' comments | |
| relay | nothing | `PROGRAM` in `xtask/src/release.rs` is `main`; `release.yml`, guides, profile | the kernel update's setup |
| each driver | nothing beyond its round pull request ("The pins that move", "The Hyper-V service") | `docs/releasing.md`, README, `AGENTS.md`, comments, profile | |
| registry | nothing | `publish.yml`, `publishingBranch` in `cmd/registry/add.go`, README | the program branch stops deploying |
| the loop | nothing | nothing | item `program-end` |

"Profile" is `trunk: main` in `loop-profile.yaml`. A link to a file on the program branch becomes the same
link on `main`, except in a released text or a changelog.

**Half landed is safe.** Before its landing a repository releases from the program branch and after it
from `main`; a pre-release tag's commit is on both. A pin is a tag, so it does not depend on which
repositories have landed. The registry is the one place where two branches could both publish: an old
run of the program branch, run again, would serve the registry as it was then. So `main` may deploy
before its merge, and the program branch is stopped right after it, before any entry is added.

## The chain

Every tag is annotated, on the program branch, at the merge commit of the pull request its row names, once
that commit's own runs on the branch are green. For warden this is what keeps a number from being spent: its
release first compares the code with v0.6.0 (tier 1), as every push to the branch does. That comparison is
green since pull request 227.

| # | Tag | Needs first | What its own CI proves |
|---|---|---|---|
| 1 | `conformance/v0.3.0-dev.11` | `land-ready` merged | the tag's commit, version and changelog |
| 2 | the eleven specifications, below | 1 green | the same, the harness tag exists, `go install` at the tag, six binaries |
| 3 | the ledger's ten, all `v0.1.0-dev.1` | 1 green | `ledgercheck` |
| 4 | relay `v1.0.0-dev.2` | 2 and 3; `round-relay` merged | no commit pin; every suite and the parity run; images and files published |
| 5 | warden `v0.7.0-dev.11` | 4; `round-warden` merged | tier 1; the archives, the Windows one included |
| 6 | `service/v0.1.0` | `round-hyperv` merged | the tag's form; that the program links only its two modules; the archive and its checksum. No test runs: the commit's `ci` ran them |
| 7 | the five drivers, `v1.0.0-dev.2` | 5; each `round-<driver>` merged; for hyperv, 6 green | the driver contract's static checks on the released file; its registry entries |
| 8 | none: the registry's entries | 7; `round-registry` merged | the entries, each file's digest, the published address |

Row 2: relay-claim `v0.2.0-dev.7`, relay-guest-api `v0.2.0-dev.6`, collector-outputs `v0.2.0-dev.7`,
collector-inputs `v0.2.0-dev.6`, bootstrap-config `v0.2.0-dev.6`, executor-initialize `v0.2.0-dev.1`,
relay-release-forms `v0.1.0-dev.7`, relay-shape-linux-vm `v0.1.0-dev.4`, relay-shape-hyperv-vm
`v0.1.0-dev.2`, relay-shape-oci-image `v0.1.0-dev.2`, driver-registry `v0.1.0-dev.2`.

**The pins that move**

- `round-relay`: every suite, the ledger's ten, `bench` and the parity harness go to rows 1 to 3; `INTERIM`
  is emptied. `parity/gorelay` keeps its warden pseudo-version.
- `round-warden`: every suite and the ledger go to rows 1 to 3; the `replace` of the harness goes; the
  published relay its live tests download is row 4.
- `round-<driver>`: the kit pin is row 5, the default relay row 4, and the guides' and
  release notes' versions follow. `warden` is downloaded wherever hyperv's texts build it with Go.
- `round-registry`: its driver-registry suite and harness. The entries are not in it: the Windows machine
  merges this item, and an entry's merge is Jeff's until he sets it up otherwise
  (`registry-entries-auto-merge`).

**The Go modules.** Go names a commit by its tag once it has one, so a pseudo-version of a commit that is
itself tagged is refused as stale; a tag on a later commit changes nothing. After the round no pin is a
commit but `parity/gorelay`. Go's proxy can remember for a while that a version does not exist, so no one
looks up a version of the round before its release run is green. `go.sum` changes only with a pin.

## The Hyper-V service

**Versions.** The driver checks one thing of an installed service: that it answers at protocol 3. It shows the
service's version and compares it with nothing, and `warden` checks only that the service is registered. So
the released driver works with the service built from source, the released service with the older driver, and
nothing has to be swapped at one moment.

**`round-hyperv` also changes**, and no source of the service, so its round stays unattended:

- `docs/service.md`, "Get it", `docs/driver.md` and the notes in `release.yml`: the service is downloaded at
  `service/v0.1.0`, its archive checked against the `.sha256` before it is opened. Building it with Go stays,
  second. This is right in the tagged commit, since the archive holds the page.
- `docs/service.md`, "Install", step 3: it has the reader compare the SHA-256 that `install` prints with the
  release's `.sha256`. That is the archive's digest and never matches. It is compared with
  `Get-FileHash` of the unpacked file.
- `docs/releasing.md`: a tag `service/vX.Y.Z` goes on a commit of the branch whose `ci` passed; the workflow
  checks its form alone.
- `AGENTS.md`, "The record": for a released service the commit is its tag's, and the version is not `dev`.

**The swap on the Windows machine** is in `round-proof`'s round, which is therefore attended.

1. The session, not elevated, with no build running: downloads the archive, checks and unpacks it into a
   directory `S`; copies `%ProgramFiles%\BuildWarden\warden-hyperv-service.exe` and the line of
   `.dev\hyperv-service-installed` to `S\before`. `uninstall` deletes the installed file, so this copy is the
   way back.
2. Jeff, elevated: `S\warden-hyperv-service.exe uninstall`, then `S\warden-hyperv-service.exe install`.
3. The session writes the record: the commit of `service/v0.1.0` and the SHA-256 `install` printed. Without it
   every later `windows-hyperv` round is given back. The released service stays installed.

**What it does to a build.** The service makes a build's switch at the start and removes it at the end, and
carries none of its traffic. The build's switch, the durable network `warden-dev` and its NAT are Windows' own
and stay through both commands. So a build that runs is not cut off, but one that starts or ends between the
two commands fails; one that ends then leaves its switch, which `warden clean --driver hyperv` removes once the
service answers. Hence no build during the swap.

**To undo it:** the same two commands with `S\before\warden-hyperv-service.exe`, and the old line back in the
record. If `install` says the service is marked for deletion, close the Services console and run it again.

**If its release fails:** before anything is published, the run is run again whole. A fault in the code is
`service/v0.1.1`, and `round-hyperv`'s texts name that instead, before the driver is tagged.

## Items

For Jeff to file or strike at the review. All are `fix`: this design is theirs. "@P" is the program branch.

| Item | Repositories | Hosts | After | Problem |
|---|---|---|---|---|
| `land-ready` | specs, buildwarden @P | macos-any | `driver-docs-old-copy-fallback`, `driver-repos-old-container-named` | `main`'s rules refuse the pre-releases the landing brings, and warden has no Windows file |
| `round-relay` | relay @P | none | `land-ready` | the relay pins specifications at commits and old pre-releases |
| `round-warden` | buildwarden @P | macos-any | `round-relay` | the same for warden |
| `round-container` | container @P | macos-finch, container-any, linux-any, macos-any | `round-warden` | the driver pins an old kit and runs an old relay |
| `round-qemu` | qemu @P | macos-qemu, linux-kvm | `round-warden` | the same |
| `round-vz` | vz @P | macos-vz | `round-warden` | the same |
| `round-hyperv` | hyperv @P | windows-hyperv | `round-warden` | the same, its guide has the user build warden and the service, and the service has no release |
| `round-firecracker` | firecracker @P | linux-kvm | `round-warden` | the same |
| `round-registry` | registry @P | none | the five above | the registry's suite is an old pre-release |
| `round-proof` | buildwarden @P | macos-vz, macos-qemu, macos-finch, linux-kvm, windows-hyperv | `round-registry` | nothing has run the round's released files; the installation page and `INTEGRATION_DRIVER` name older ones |
| `program-land` | the nine @main | none | `round-proof` | C |
| `program-end` | buildwarden-ai-workflow @main | macos-any | `program-land` | the loop's rules still have a program branch |

`wf` sees merges, not tags. So the first step of each item that needs a tag is to look for the tag's green
release; when it is missing, the item asks Jeff for it, with the commit and the commands, as a question that
blocks `build`. That question is also his notice that the tag is due. `round-relay` asks for rows 1 to 3,
`round-warden` for 4, the drivers for 5, `round-registry` for 6 and 7, and `round-proof` for the entries. The five
drivers' questions are one card: his one answer is recorded on each.

These items raise triggers when they are built, since they change guides, workflows and `go.mod`: Jeff then owes
each a design review before it merges. The five drivers' reviews are put to him on one card.

**program-land's entries**, merged in this order, each `after` the one before: specs, buildwarden, relay,
container, qemu, vz, hyperv, firecracker, registry. The relay and the drivers have no profile on `main`, so
Jeff takes their `profile:` keys out of `config.yaml` first and puts them back afterwards. Meanwhile `wf` runs no
gate there: the builder runs each repository's gate by hand, and `ci-ok` holds the merge.

## The pull requests into main

- `main` is an ancestor of P everywhere, so each is up to date and merges without a conflict. The merge
  is a merge commit; the registry also allows a squash, which is not used.
- The required check is `check` in specs and `ci-ok` elsewhere. Every workflow they need already runs for
  `main`.
- Workflows that act for the first time once on `main`: the relay's `appliance-update` (Tuesdays) and
  `appliance-merge`, which fail and say what is missing until Jeff's setup is there; the weekly runs of
  relay, specs and buildwarden in their new form; buildwarden's book, deployed at the merge.

## The end of the program, in the loop's repository

`program-end` removes `LOOP.md`'s "Program items" and the program branch from "Never", `DESIGN.md`,
`AGENTS.md` and `README.md`. Two rules of that section stay, in "PR ready, publish and merge": who merges a
trunk, and that a development tag is pushed by Jeff, and only when a consumer's pin needs one.
`docs/program/componentization.md` moves to `docs/history/designs/`, and the budget's exception for
`docs/program/` goes. No rule is loosened.

Resume at its merge: configuration-bugfixes, ledger-key-check, prebuilt-artifacts,
relay-claim-attempt-timeout (its entries move to `main`), relay-parallel-hashing,
relay-post-quantum-certificates, vm-from-host-path, workdir-in-context. Not runtime-former-values-removal,
which waits for the change that prepares 1.0. failed-build-never-passes, collector-failure-fails-open and
proxy-bypasses-relay are free when program-land merges.

## What only Jeff can do, in order

Where a step is his word, he gives it on a card, and a session does the rest: files the items, writes
`config.yaml`, records answers. **Tags are the exception:** `LOOP.md`, "Never", lets no agent make one, with him
there or not, so steps 2 to 5 are his to run. The idea `allow-tag-through-direct-approval` would let a session
run them on his approval; if he wants that for this round, it is scoped and merged first. Each step is one paste, in
Git Bash or any shell, in a clone of the repository; run again, it passes over what is already pushed. First, once per shell,
with `C` the merge commit the card names:

```sh
git fetch origin
tag() { git ls-remote --exit-code origin "refs/tags/$1" ||
  { git tag -f -a -m "$1" "$1" "$C" && git push origin "refs/tags/$1"; }; }
green() { sleep 30; gh run watch --exit-status \
  "$(gh run list -w "$2" -b "$1" -L 1 --json databaseId -q '.[0].databaseId')"; }
```

1. **Now, on one card:** review this design; say that the items are filed, with program-land's entries. `land-ready` also waits for
   `driver-docs-old-copy-fallback`, whose design review he owes, and `driver-repos-old-container-named`.
2. **Tag the specifications**, when `land-ready` has merged, in buildwarden-specs:

   ```sh
   tag conformance/v0.3.0-dev.11 && green conformance/v0.3.0-dev.11 release.yml &&
   for t in relay-claim/v0.2.0-dev.7 relay-guest-api/v0.2.0-dev.6 collector-outputs/v0.2.0-dev.7 \
     collector-inputs/v0.2.0-dev.6 bootstrap-config/v0.2.0-dev.6 executor-initialize/v0.2.0-dev.1 \
     relay-release-forms/v0.1.0-dev.7 relay-shape-linux-vm/v0.1.0-dev.4 relay-shape-hyperv-vm/v0.1.0-dev.2 \
     relay-shape-oci-image/v0.1.0-dev.2 driver-registry/v0.1.0-dev.2 \
     build-ledger/v0.1.0-dev.1 metadata-artifact/v0.1.0-dev.1 metadata-environment/v0.1.0-dev.1 \
     metadata-environment-container/v0.1.0-dev.1 metadata-http-body/v0.1.0-dev.1 \
     metadata-http-headers/v0.1.0-dev.1 metadata-http-open/v0.1.0-dev.1 metadata-redacted/v0.1.0-dev.1 \
     environment-oci-image/v0.1.0-dev.1 environment-vm-disk-chain/v0.1.0-dev.1; do tag "$t" || break; done
   ```

   One tag to a push: a push of more than three starts no run.
3. **Tag the relay**, `tag v1.0.0-dev.2`, then keep the kernel's source for three years (its
   `CONTRIBUTING.md`, "Keep the source").
4. **Tag warden**, `tag v0.7.0-dev.11`.
5. **Tag the service and the five drivers** in one sitting. In hyperv's clone, signed in as an administrator of the
   organization, since GitHub lets no one else push a full version:
   `tag service/v0.1.0 && green service/v0.1.0 release-service.yml && tag v1.0.0-dev.2`. In each of the other
   four, `tag v1.0.0-dev.2`. `C` differs in each.
6. **Merge one pull request of entries** in the registry, after `round-registry`. On his answer a session copies
   the entry files of the five releases, byte for byte, to their places on one branch, `add/round`, and opens it; its CI
   makes every check that `registry add` makes. (`registry add` opens one per driver, and each of the five would
   have to be brought up to date after the one before.)
7. **At the Windows machine**, for `round-proof`: `/native attended windows-desktop`, and the two elevated commands
   of "The swap on the Windows machine".
8. **One landing sitting**, when `round-proof` has merged:
   - before program-land's build, his word to delete the six `profile: loop-profile.yaml` lines of the relay
     and the drivers in `config.yaml`;
   - registry, Settings, Environments, `github-pages`: add `main` to the deployment branches (any time
     before; it changes nothing until `main` publishes);
   - review and merge the nine pull requests, in order;
   - the same page: remove `program/componentization`;
   - his word for `config.yaml`: every repository has the one trunk `main`, and the six profiles are back; and who
     merges. It is `jeff` everywhere on `main` today, and the Windows machine would have nothing left to merge.
9. **The relay's kernel update**, any time after its merge: a GitHub App with contents and pull requests
   write, installed on buildwarden-relay alone; there, Settings, Environments, `appliance-update`, for the default
   branch only, with the secrets `APPLIANCE_UPDATE_APP_ID` and `APPLIANCE_UPDATE_APP_KEY`; the labels
   `appliance-update`, `needs-review` and `qualify`.
10. **Review and merge `program-end`**, and give his word to release the held items.
11. **Keep the program branches until `rc.1`:** the texts under the round's tags link to them.

A failed release is run again by "Re-run failed jobs", never all jobs, for the relay and container. A tag is never
moved: a fault in a released file is a fix and the next `-dev` number, and what pins it moves again.

## What a user sees

- warden's releases gain `buildwarden_<version>_windows_amd64.zip` with `warden.exe`, listed in
  `checksums.txt`. There is no Windows on arm64 file: no driver runs there. The installation page says how
  to use it.
- The installation page gives the pre-release line until 1.0.0, because the plain line installs the latest
  full release, v0.5.0, which the page no longer describes:
  `curl -sSfL https://raw.githubusercontent.com/buildwarden/buildwarden/main/install.sh | sh -s -- v0.7.0-dev.11`
- A release `service/v0.1.0` of buildwarden-driver-hyperv, with
  `warden-hyperv-service_0.1.0_windows_amd64.zip` (the program, `LICENSE` and its page) and its `.sha256`.
  As the only full version there, GitHub marks it the repository's latest release; no text or program of
  ours reads that mark. `doctor`'s row and `request ping` then say version 0.1.0 where a source build says `dev`.
- `driver-release`, `check-pins.sh` and `cargo xtask` name `main` where their errors named the program branch.
- No flag, configuration key or exit code changes.

## Defaults and fallbacks

- Each driver's default relay moves from `v1.0.0-dev.1` to `v1.0.0-dev.2`.
- warden chooses the newest driver in the registry, pre-releases included, as today: so `1.0.0-dev.2`.
- `go run ./cmd/registry add` adds to `main` by default once the registry has landed.
- None is added.

## Security

- **Who can release is unchanged.** Full versions stay reserved to Jeff by the tag rules, and all tags are
  immutable. As today, anyone with write access can push a `-dev` or `-rc` tag; it must be on the named branch.
  Between the round and buildwarden's landing `driver-release` accepts two branches, both of which move
  only by pull request.
- **`main` accepts more pins than before**, pre-release tags, until 1.0.0. It still accepts nothing a branch
  can change under it.
- **One branch publishes the registry** at a time, as "Half landed is safe" says.
- **The service runs as LocalSystem**, and its release is not signed, as the driver's is not: the checksum
  tells that the file is the one released, not who made it. Its code, its pipe's access and `install`'s
  checks do not change. Only an administrator of the organization can push its tag, and a `-dev` or `-rc` tag of it
  publishes nothing.
- The relay's update key is only in an environment that the default branch alone can use.

## Tests

- `land-ready`: `check-pins.sh` and `tag.go` each accept a `-dev` on either branch and with no base branch, and
  refuse a commit pin, a `replace` line and a tag on neither branch. The specs' own checks pass on P by the rules
  `main` will have. The release build makes the Windows file.
- Each round item: its repository's CI, its suites at the new tags, and its hosts, at released pins. The
  drivers' pull requests have the label `release`, for the dry run.
- `round-hyperv`, on `windows-hyperv`, unattended, with `warden-dev`: AGENTS.md's checks before the round, the static
  and smoke suites, `doctor --network warden-dev`, and "A release's file". Not the build link's cases: the change does not touch
  the link's code or its program, and they need both networks and Jeff. In CI, `release-build` makes the
  service's archive as the tag will. The tag's own run and its publishing are unproved until the tag.
- program-land: each pull request's own CI against `main`; no text names the program branch but history;
  after each merge, `main`'s run is green and, for the registry, the published address passes the suite. After
  buildwarden's, the installation page's own line installs `v0.7.0-dev.11`: until then `main`'s `install.sh` is
  the old one, which expects files the archive no longer has, so `round-proof` takes the program branch's.
- `round-proof`, **released files only**: `warden` from its release archive, alone in a new directory;
  `WARDEN_DRIVER_DIR` an empty directory; `WARDEN_REGISTRIES`, `WARDEN_CONFIG` and `WARDEN_DRIVER_INSTALL` unset;
  no `warden-driver-*` on `PATH` and no clone in use. The script fetches one https address and writes a file to
  the output. The commands below are one script on the item's branch, `tools/native/released-files.sh`, which
  takes warden's version: an unattended session may set a `WARDEN_*` variable only through a branch's own
  script. What needs root or elevation is outside it, typed as written here.

  Each build passes when it exits 0, prints `downloading <driver> 1.0.0-dev.2` and relay 1.0.0-dev.2,
  `driver.json` has `installed_from` and version 1.0.0-dev.2, and `warden inspect out` lists the fetch.

  **Mac** (`macos-vz`, `macos-qemu`, `macos-finch`)

  ```sh
  curl -sSfL https://raw.githubusercontent.com/buildwarden/buildwarden/program/componentization/install.sh | INSTALL_DIR=$PWD/bin sh -s -- v0.7.0-dev.11
  bin/warden driver which
  bin/warden build --script build.sh -o out-vz .
  bin/warden build --driver qemu --script build.sh -o out-qemu .
  bin/warden build --driver finch --image alpine:3.20 --script build.sh -o out-finch .
  ```

  **Linux** (`linux-kvm`), after the same first two lines. The driver is given to `setup` by its path, since
  `sudo` drops the variable and that machine's rules refuse `sudo env`. At the end
  `sudo systemctl restart warden-firecracker.service` puts the machine's own slots back.

  ```sh
  bin/warden driver install firecracker
  sudo "$PWD/bin/warden" setup --driver "$WARDEN_DRIVER_DIR/warden-driver-firecracker"
  bin/warden build --driver firecracker --script build.sh -o out-fc .
  bin/warden build --driver qemu --script build.sh -o out-qemu .
  bin/warden build --guest container:linux --image alpine:3.20 --script build.sh -o out-c .
  ```

  **Windows** (`windows-hyperv`), attended, with `warden.exe` from the zip, after "The swap on the Windows
  machine"

  ```powershell
  & "$env:ProgramFiles\BuildWarden\warden-hyperv-service.exe" request ping   # "ok":true, "service_version":"0.1.0"
  .\warden.exe driver which
  .\warden.exe build --network warden-dev --script build.ps1 -o out-hv .
  .\warden.exe doctor --driver hyperv --network warden-dev                    # Network service: version 0.1.0; ends ok
  .\warden.exe build --driver docker --image alpine:3.20 --script build.sh -o out-c .
  ```

  Nothing of the build stays: no VM and no switch `warden-<id>`. The older service `WardenHyperV`, which
  `doctor` names there, is another one and is left alone.
