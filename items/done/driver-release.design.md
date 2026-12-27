# A tag releases a driver: design

Two PRs: `buildwarden/buildwarden` (the kit's part, which every driver's release uses), then
`buildwarden/buildwarden-driver-qemu`. The pattern is buildwarden-relay's `release.yml` and its
CONTRIBUTING.md, "Releasing"; what is not said here is done as there.

## Decisions

1. **The brief's approach, unchanged.** Tags as the relay's; a dry run on a pull request labelled
   `release`; one bare file per platform with a registry entry made from the driver's own `describe`;
   the files published are the ones the static checks ran on; the Mac file is built on Linux; the
   source of the GPL programs is linked, and offered in writing for three years.

**The kit (buildwarden)**

2. **One program, `cmd/driver-release`, holds what every driver's release does the same way**: check
   the tag, make an entry, check an entry against its file, collect licence texts. A driver runs it at
   its kit pin (`go tool driver-release`). Each repository keeps its own workflow, which the brief
   chose over a shared one. Why: five copies of these rules in shell would drift apart.
3. **A statement can be asked for any host platform.** `drivercmd` gains a call that gives a driver's
   statement, the six members a registry entry takes from `describe`, for a platform named by the
   caller. `describe` fills the same members through it, so the two cannot differ. Why: a Mac file
   cannot run on the Linux machine that builds it.

**The qemu driver**

4. **Three files: `darwin/arm64`, `linux/amd64`, `linux/arm64`**, the hosts its guide names. None for
   Windows, where the driver refuses builds, nor for Intel Macs.
5. **What `describe` says of the platform comes from one function of the platform** (the guests and
   QEMU's program name), which the driver calls with its own. `tools/statement` prints it for any of
   the three. A test in `make test`, on whatever host it runs, builds the driver, runs its `describe`
   and requires the same statement. That is the brief's test on the Mac.
6. **`make build` takes `VERSION` and `GOOS`/`GOARCH`.** With `VERSION` unset the driver says `dev`,
   as today. It also gets `-trimpath`, so that a file does not hold the builder's paths.
7. **A released driver's `external.instructions` is the installation page at its own tag**,
   `https://github.com/buildwarden/buildwarden-driver-qemu/blob/v<version>/docs/installation.md`. A
   `dev` build keeps the page on `main`. Why: `main` has no such page until the program lands, an
   entry is never changed, and a page at a tag matches the driver it describes.
8. **The source of what is embedded is pinned beside the packages** and moves with them (below).
9. **Nothing compensates for a package Alpine has removed.** The release fails and says so (below).

## How it works

### The files of a release

For the tag `v1.0.0-dev.1`, exactly these seven:

| File | What |
|---|---|
| `warden-driver-qemu-darwin-arm64`, `warden-driver-qemu-linux-amd64`, `warden-driver-qemu-linux-arm64` | The driver, `warden-driver-<name>-<os>-<arch>`, with `.exe` for a Windows host |
| `registry-entry-qemu-darwin-arm64.json`, `registry-entry-qemu-linux-amd64.json`, `registry-entry-qemu-linux-arm64.json` | Its registry entry, `registry-entry-<name>-<os>-<arch>.json` |
| `third-party-licenses.txt` | The source offer, then the licence texts of everything in the files |

**This is what registry-publish copies.** An entry file is one JSON object, UTF-8, indented by two
spaces, ending in one newline: byte for byte the registry's
`drivers/<name>/<version>/<os>-<arch>.json`. Its members, in this order and with no other:

```json
{
  "name": "qemu",
  "version": "1.0.0-dev.1",
  "spec_version": [
    1
  ],
  "host": "linux/amd64",
  "guests": [
    "vm:linux/amd64",
    "vm:windows/amd64"
  ],
  "external": {
    "executables": [
      "qemu-system-x86_64",
      "qemu-img"
    ],
    "instructions": "https://github.com/buildwarden/buildwarden-driver-qemu/blob/v1.0.0-dev.1/docs/installation.md"
  },
  "location": "https://github.com/buildwarden/buildwarden-driver-qemu/releases/download/v1.0.0-dev.1/warden-driver-qemu-linux-amd64#sha256:<64 hex digits>"
}
```

`external` is absent when the driver states none. `yanked` is never in a release. A driver file with
several names (container's) has one entry file per name, all with the same `location`.

### driver-release

```
check-tag <tag>          the tag's form, v1.0.0 or later; the commit is on its branch:
                         -dev.N and -rc.N (N from 1) on program/componentization, X.Y.Z on main
                         -> prints the version, the tag without its v
entry -name <name> -url <base> -o <dir> [-statement <json>] <file>
    <file> is named as above, and its Go build information says that platform
    this host is that platform: copy it to a scratch directory as warden-driver-<name>, run describe
        (-statement is refused)
    it is not: take -statement, which must name that platform (without it: refused)
    the version is a semantic version without build metadata; add location; write the entry
check <entry> <file>     the digest is the file's; the build information is the entry's host;
                         on that host, describe gives the entry's statement
                         -> says whether describe was run or not
licenses -o <file> [-first <file>] [-add <dir>] <package>...
                         -first's text, then the licence, copyright and notice files of Go and of each
                         module the packages are built from on any released platform, then <dir>'s;
                         a module with no such file is an error
```

### The qemu driver's `release.yml`

Triggers, concurrency and hardening as the relay's: a tag `v*`, or a pull request labelled `release`,
again at each push to it. A read-only token and no secret, no `pull_request_target`, actions pinned by
commit, checkouts without credentials, no cache restored, a timeout on each job.

```
check     tag: driver-release check-tag. Dry run: the version is 0.0.0-dryrun
build     two machines, ubuntu-24.04 (amd64) and ubuntu-24.04-arm (arm64); each, for its platform:
            make build VERSION=<version>; make test-assets
            make driver-conformance, static tier, on that file
            take that same file, under its release name; driver-release entry
          the arm64 machine then builds darwin/arm64 the same way, in place of the two test steps:
            test-assets for its guest files; driver-release entry -statement <tools/statement>
          print the digests; upload the files
assemble  all three drivers and entries are there; driver-release check on each
          download every pinned source file and check it (below)
          write third-party-licenses.txt and the release's notes; upload
publish   tag only, the one job that can write (contents: write); it checks out nothing and runs
          nothing of the repository
            each file's digest is its entry's; the files are exactly the seven
            a published release of this tag: refuse. A draft left by a failed run: delete it
            create a draft with the seven files and the notes, then make it public:
            a tag with a suffix as a pre-release, never "latest"
```

- A dry run builds the pull request's head, not its merge with the trunk, so that its files are those
  of the commit the machines validate. It keeps them 14 days, as the run's artifact `release`. Its
  entries name a version and an address that do not exist, and `check-tag` refuses such a tag.
- The Mac file is compiled without cgo; Go's linker gives it the ad-hoc signature Apple silicon asks
  for. It is not notarized.
- The notes say: the commit; the file for each host and what each host was checked for; how to install
  and to check a digest; the `warden` it needs; the source offer.
- A failed run is run again with **Re-run failed jobs**. A fault in the code is a new version: a tag is
  never moved and a published release never replaced.

### A package Alpine has removed

Alpine keeps only a branch's current package, so the pinned `linux-virt` or `busybox-static` can be
gone when a tag is pushed. `make build` then stops, as today, naming the package and the pins to set;
nothing is published, and no other version or place is tried. The pins move by an ordinary item, which
the native hosts validate since it changes the kernel builds boot, and the next version is tagged:
the failed one stays unused. To avoid wasting a number, `docs/releasing.md` has whoever tags first
re-run the trunk's last `ci`, whose `build` job downloads both packages each time. Alpine can still
move between the two.

A published release is not affected: its files hold the kernel and BusyBox already.

### The source of what is embedded

What the driver file holds besides this project's own Apache-2.0 code, checked in the packages pinned
today:

| Program | Licence | Source |
|---|---|---|
| The kernel and the initramfs's eight modules, Alpine's `linux-virt` 6.12.120-r0 | GPL-2.0-only | kernel.org's `linux-6.12` and `patch-6.12.120`; Alpine's `main/linux-lts` |
| BusyBox, Alpine's `busybox-static` 1.37.0-r15 | GPL-2.0-only | busybox.net's file; Alpine's `main/busybox` |
| musl 1.2.5-r12, linked into that BusyBox | MIT | musl's file; Alpine's `main/musl` |
| utmps 0.1.2.3-r2 and skalibs 2.14.3.0-r0, linked into it too | ISC | Alpine's copies of skarnet.org's files, at distfiles.alpinelinux.org; Alpine's recipes |
| Go's runtime and library, in the driver and the three `warden-io` | BSD-3-Clause | its text is enough |
| The driver's Go modules | MIT, BSD-3-Clause, Apache-2.0 | their texts are enough |

The initramfs's `init` and lease script are this repository's. BusyBox is one program with what is
linked into it, so the offer covers musl, utmps and skalibs too.

`tools/build-vm/sources` pins, for each of the five Alpine recipes, the package's version, the commit
of Alpine's `aports` it was built from, and each upstream file's URL with the SHA-512 Alpine's recipe
gives. `build-initramfs.sh` compares the two downloaded packages' own metadata (version, recipe,
commit, licence) with it and stops when they differ: whoever moves a package must move its source. The
packages do not record the three libraries' versions, so the file says to take the ones the branch had
when BusyBox was built. utmps and skalibs are downloaded from Alpine's distfiles, not from skarnet.org,
which the release's dry run could not reach (Jeff, 2026-12-27); the sums are the same, and there is no fallback.

`tools/build-vm/fetch-sources.sh <dir>` downloads all of it, the recipes' directories included, and
checks each file. The release runs it, so none is published with a link that is already dead. Jeff
runs it to make the copy he keeps.

The offer is a tracked text, the relay's words for the kernel's with these programs in them. It is in
the notes and at the head of `third-party-licenses.txt`. If the relay's wording changes, this follows.

### Documents

- buildwarden: `driver-registry.md` says that a file which cannot run where it is built has its entry
  made from the same source's statement; `contributing/structure.md` gets the program's line.
- qemu: a new `docs/releasing.md` (the tags, before tagging, a dry run, a failed run, the copy of the
  source); `docs/installation.md` gets "From a release" first; README and AGENTS.md point to them.

### What the four drivers that follow take from this

The tags, the names and form of the files, `driver-release`, the jobs and their hardening, and the dry
run. Each has its own platforms, build and, where it embeds some, sources. vz runs `check-tag` and
`entry` on the Mac, where its file does run.

**Merge order**: buildwarden, then buildwarden-driver-qemu, whose kit pin moves to it. No tag of
buildwarden is needed.

## What a user sees

- **Releases** of buildwarden-driver-qemu with the files above.
- **`docs/installation.md`, "From a release"**: download the host's file and its entry with `curl`,
  compare the digest, `chmod +x`, and save it as `warden-driver-qemu` beside `warden` or on `PATH`.
  It needs QEMU and `warden` v0.7.0-dev.9 or later; no Go. A Mac refuses a file downloaded with a
  browser, as it is not notarized; one from `curl` runs.
- **`describe`** of a released driver: `version` is the release's, and `external.instructions` is
  Decision 7's.
- **`driver-release`**, for maintainers: the commands above; it exits 0, 1 when something is refused,
  2 when it is called wrongly. Its refusals name the tag, file or member and what was wanted, such as
  `the tag v1.0.0-dev.1 is not on program/componentization: tag a commit of it`.
- **`make build VERSION=<version>`**.
- **The label `release`** on the repository, which this item's PR carries.

## Defaults and fallbacks

- `VERSION` unset: `dev`. A dry run: `0.0.0-dryrun`.
- No fallback: not for a removed package, a source that does not answer, a missing platform, or an
  entry whose file cannot run (`-statement` is asked for, never assumed).

## Security

The boundary is who can publish a program that others run. Whoever can push a tag can publish, with no
other approval, and that is as with the relay (Jeff, q1). Anyone with write access to the driver's
repository can push a pre-release's tag, `v*-dev.*` or `v*-rc.*`. Only `vX.Y.Z` is reserved, to an
admin of the organization and the one GitHub app the rule lets by. No tag can be moved or deleted. A
tag runs the `release.yml` of its own commit, so `check-tag` guards against a mistake, not against
someone with write access. The loop's rule, not GitHub, keeps agents from making a tag. This item
changes no tag rule.

A dry run never publishes, and the only job with a token that can write runs no code of the
repository. The packages are held to pinned SHA-256s and the published files to the digests the checks
ran on. A digest shows that a file is the one released, not who made it:
nothing is signed, as the relay's releases are not. The driver's behaviour, the build link and the
relay do not change.

## Tests

- **A tag releases**: unit tests of `check-tag` over a scratch git repository: each accepted and
  refused form, below v1.0.0, a tag on the other branch and on neither. The first real tag is the
  proof of `publish`, which no dry run reaches.
- **Entries**: `entry` and `check` over small built drivers: this host's platform; another's with and
  without `-statement`; a statement or file name of another platform; a version that is not semantic;
  two names for one file; a changed byte. The golden entry is the form above, and it passes the
  published schema of `driver-registry`.
- **Statements**: the kit's call equals `describe`; Decision 5's test; `tools/statement` for each of
  the three platforms against tracked files.
- **Licences and source**: a module with no licence file is refused; `sources` and the script's pins
  agree; changed package metadata stops the script.
- **The workflow**: this item's PR carries the label, so its dry run passes on the head reviewed.

Native, a new case of AGENTS.md, "A release's file", from the artifact `release` of the dry run at the
pushed head (`gh run download`), after which the artifact's lost execute permission is restored:

1. `macos-qemu` with `darwin-arm64` and `linux-kvm` with `linux-amd64`: `driver-release check` passes
   and says that it ran `describe`. On the Mac this is what holds the statement made on Linux.
2. The driver contract's static tier passes on that file. For the Mac file it is the only run.
3. That file alone in an empty directory as `warden-driver-qemu`, first on `PATH`, `warden` elsewhere,
   no `go` on `PATH`: `doctor` ends with `ok`, and a direct-boot build and a `FROM alpine:3.21` build
   pass, with `warden inspect`.

Both hosts also run the cases they have, since `make build` changes. `linux/arm64` has no such machine
(`qemu-any` waits for one): its file is built and passes the static tier on GitHub's arm64 Linux, and
no build has been run with it. The notes and the installation page say so.
