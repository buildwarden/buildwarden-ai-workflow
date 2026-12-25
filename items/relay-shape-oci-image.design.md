# relay-shape-oci-image: design

Refs: relay = buildwarden-relay at `origin/program/componentization` (d429036), specs =
buildwarden-specs at `origin/program/componentization` (b4833ff).

## Decisions

1. **The brief's approach, unchanged.** A document for the shape in buildwarden-specs
   (FORM-15): how the image is started, and how it meets the environment requirements.
   buildwarden-relay's release workflow then makes the image for amd64 and arm64 from the
   exact binaries it tested, tests it, and pushes it to the existing package
   `ghcr.io/buildwarden/relay`; the manifest names it. Jeff gives buildwarden-relay write
   access to the package once, before the first release that pushes.
2. **The shape is `oci-image/v1`**, specified in `relay-shape-oci-image/v1.md` with the
   requirement prefix `OCIIMAGE`. FORM-15 sets the directory name; the shape is named
   after it, and after the ledger's environment type `oci-image/v1` that FORM's Shapes
   section cites.
3. **One entry per architecture, holding its image as a file, and naming it by digest
   where it is also in a registry**: `os` `linux`, `arch` `amd64` or `arm64`, and
   - `files`, required, with one role, `archive`, required: a tar file of an OCI image
     layout whose `index.json` names exactly one image manifest, of the entry's platform.
     Its layers are plain or gzip tars. It may hold other files beside the layout's.
   - `image`, optional: `<repository>@sha256:<64 hex digits>`, the digest of that same
     manifest, never a tag or an index's digest. This project's releases always give it.

   Why: the manifest then names fixed content both ways, and a launcher takes the entry
   for its own architecture as it takes a binary's (FORM-14, FORM-18), without emulation.
   The file is the required one because a mirror copies it, a check reaches it (FORM-25),
   the suite runs it before it is published, and an operator needs no registry.
   **A launcher takes one of the two and never the other in its place**: when its operator
   configured a check it takes `archive`, since `image` is no file a check reaches.
4. **The image is the release's binary alone**: one root file system holding `/relay`,
   byte for byte the file of the release's binary for `linux` and the entry's `arch`
   (mode 0555, owner 0:0), and nothing else; its configuration's platform is the entry's,
   its entry point `["/relay"]`, no `Cmd`, and its user `65532:65532`. This is what
   `image/Dockerfile` makes today. Why: the image runs the relay the release describes
   (as LINUXVM-5 holds the VM's), and FORM-10 already makes the binary need no other file.
5. **Container mode, started on the launch interface**: the launcher runs the image's own
   entry point and user, unchanged, with the arguments `--mode=container
   --claim-addr=<address>:<port> --build-if=<name>` and `WARDEN_CLAIM_TOKEN` in its
   environment, and nothing else. The launcher chooses the claim address and the
   interface's name: the image fixes neither. The relay meets CLAIM-40 and CLAIM-54, and
   the launcher claims it without a `build_link` and with `upstream_dns`, since the image
   holds no resolver configuration the relay reads (CLAIM-32).
6. **Each environment requirement is met by the image or required of the launcher**, in
   the document's own numbered requirements:
   - Entropy (FORM-33) and time (FORM-34): the host's kernel, which the container shares.
     The image sets neither.
   - Network (FORM-35): the launcher's: the interface `--build-if` names, in the
     container's network namespace, holding its one IPv4 address by the claim, a route
     upstream, and the claim address reachable from the claimant. What the container may
     reach is the launcher's to bound: a container-mode relay refuses no address itself.
   - Privileges (FORM-36): the launcher starts the container with
     `net.ipv4.ip_unprivileged_port_start` at most 53 in its network namespace, so that
     the image's ordinary user binds 53, 80 and 443. It needs no capability and no root.
     podman's default is 1024 (container-rust-relay, Decision 5).
   - Storage (FORM-37): the launcher gives the container a read-only root and no volume;
     the image writes nothing.
   - Memory (FORM-38): the binary entry's `memory_mib`, where it states one: the image's
     relay is that binary (Decision 4). The shape entry states none.
   - Output (FORM-39): the relay writes its log to its standard error, which is the
     container's log, and the launcher keeps it.
   - The relay's exit: the launcher starts the container with no restart, so a relay that
     has exited is never claimable again with the same token. The launcher stops and
     removes the container itself when it is done with it.
7. **The image's tag is the release's own tag, with its `v`**: `v1.0.0-dev.1` makes
   `ghcr.io/buildwarden/relay:v1.0.0-dev.1`. No name holds "rust". The tag names an index
   of exactly the release's two images, by the digests the entries give, so one reference
   works on amd64 and arm64. It is the only tag a release pushes, and it is never moved.
   `latest` and the Go relay's tags (v0.1.0 to v0.6.0, v0.7.0-dev.1 to v0.7.0-dev.7) are
   left alone.
8. **The relay's versions start at 1.0.0**: its next pre-release is `v1.0.0-dev.1`, and
   `release check-tag` refuses a tag below `v1.0.0`, since the package's v0 tags are the Go
   relay's. Nothing else assumes a version:

   | Where | What the change of version asks |
   |---|---|
   | `release.yml` | Nothing: it takes any `v*`, and a suffix makes a pre-release, never `latest` |
   | `xtask release` | The refusal above, and its tests' accepted tags; `RELAY_VERSION` and the manifest take any version |
   | The relay | Nothing: `Cargo.toml` stays `0.0.0`, and the start line gives `RELAY_VERSION` |
   | specs | Nothing: a manifest's `version` is free text (FORM-5), and the documents' `v0.x` is their own release's |
   | The kit | Nothing: it compares and orders no version; its live test names v0.1.0-dev.2 exactly |
   | The container driver | Nothing: its default source is the exact URL of v0.1.0-dev.2 |
   | relay `CONTRIBUTING.md` | The operator's example version |

   The published v0.1.0-dev.1 to dev.3 stay as they are.
9. **The archive is the image the suites ran.** The `build` job saves the very image the
   `oci` target's suites ran on, and builds no second one. `verify` runs the shape's suite
   on that file, on each architecture's runner, before anything is pushed. `publish` pushes
   those exact bytes: a registry digest that differs from the entry's fails it.
10. **The suite starts the archive as the document has a launcher start it**, in the
    harness's sandbox with `docker`: no privilege, a read-only root and no volume but the
    sandbox's resolver file, the relay's links given as an `oci` target's are, and one claim
    taken. It never pulls, and never resolves `image`: it only compares its digest. Why
    never: before a release is published that reference does not resolve yet.

## How it works

**buildwarden-specs**, `feat/relay-shape-oci-image`:

```
relay-shape-oci-image/
    v1.md                    the document, in the README's sections (decisions 2 to 6)
    v1.entry.schema.json     the entry (decision 3)
    cases/                   below
    cmd/bw-conformance-relay-shape-oci-image/
    spec.go, doc.go, go.mod, CHANGELOG.md (v0.1.0), not-machine-checked.txt
conformance/                 the release attachment starts a release's OCI archive
                             (beside StartVM); the changelog's v0.3.0 says so
README.md, Makefile, go.work the new directory, as each other's
```

The harness hands docker the archive's image under a name of its own and removes it after,
so that every conforming archive runs, whether or not `docker load` takes it as it is, and
no tag of the host's is replaced. The cases:

- the entry against the schema, and at most one per `arch`;
- the archive's size and digest as stated;
- the archive an OCI layout of one image manifest, every blob of its digest, for the
  entry's platform; where `image` is given, its digest that manifest's;
- the image's root holding `/relay` alone, the release's binary byte for byte, with the
  mode, owner, entry point, user and absent `Cmd` of Decision 4;
- for the harness's own architecture: the image serves, logs container mode and takes a
  claim with `upstream_dns` and no `build_link`; and without `WARDEN_CLAIM_TOKEN` it exits
  with a non-zero status.

A release with no `oci-image/v1` entry has every case not applicable. Every requirement of
the launcher is in `not-machine-checked.txt`. `relay-release-forms` is not changed.

**buildwarden-relay**, `feat/relay-shape-oci-image`, after the specs:

```
release.yml, env: IMAGE: ghcr.io/buildwarden/relay

build, each leg, after the suites and before any other build:
    docker tag buildwarden-relay:conformance "$IMAGE:<tag, or dev in a dry run>"
    docker save that name > release/oci-image_$ARCH.tar

release manifest <dir> [-image <repository>]:
    as today, and for each oci-image_<arch>.tar:
        no relay_linux_<arch>: refuse
        not a layout of one image manifest for linux/<arch>: refuse
        the entry {shape oci-image/v1, os linux, arch, files {archive}},
        and with -image, image "<repository>@<that manifest's digest>"

assemble: release manifest release -image "$IMAGE"; the notes as below
verify:   docker present, as in build; release check runs this suite too

publish (contents: write, packages: write), after its checks of today:
    the tag in $IMAGE: absent, or an index of exactly the two entries' digests;
        anything else, or no clear answer: stop
    create the draft release with every file, the archives included
    log in to ghcr.io with the job's token
    push each archive's image to its entry's image reference, keeping its bytes
    if the tag is absent: tag the index of the two
    read the tag back: exactly the two digests, one linux/amd64, one linux/arm64
    publish the draft
```

`publish` uses the runner's own programs (skopeo and docker buildx) and still checks out and
runs nothing of the repository. The release becomes visible last, so a manifest anyone can
read names images that resolve. Run again after a failure with the same files, it ends the
same. The image's labels stay `image/Dockerfile`'s, with the release's version and commit.

`docker save` writes an OCI layout with docker's own `manifest.json` beside it, which plain
`docker load` takes (tried 2026-12-25 on Docker 29.9 with this Dockerfile).

**Merge order.**

1. relay-simplify (specs#30, relay#31) and relay-release-hyperv-disk (specs#29, relay#29)
   change the same workflow, `release.rs`, harness and lists, and both are built. This item
   is built on the trunks that hold them. If one has not merged by then, whichever merges
   later takes the trunk in. What each asks here:
   - relay-simplify: the harness's release attachment, whose methods it renames, is extended
     as it leaves it; a binary's modes are `container` and `vm`; the document cites
     FORM-28, FORM-29, FORM-35 and FORM-36 as it leaves them.
   - relay-release-hyperv-disk: the shapes of a manifest are written in the order
     `linux-vm/v1`, `hyperv-vm/v1`, `oci-image/v1`; the suites of a release become four;
     the notes and the list of files grow after its own.
2. This item's specs PR merges. Jeff tags the harness's next `conformance/v0.3.0-dev.N`,
   then `relay-shape-oci-image/v0.1.0-dev.1`, one to a push.
3. The relay's branch moves its pins from the specs commit to those tags; its PR merges with
   a `release` dry run green.
4. Jeff gives buildwarden-relay write access to the package: `ghcr.io/buildwarden/relay`,
   Package settings, Manage Actions access, add `buildwarden-relay` with the role Write.
5. Jeff tags `v1.0.0-dev.1`, once all three items have merged, so that the first release of
   that line carries the image. If he needs a pre-release sooner, it takes `v1.0.0-dev.1`
   and the image starts with the next one; nothing in the code depends on which.

## What a user sees

- **An image to run**: `ghcr.io/buildwarden/relay:v1.0.0-dev.1`, for linux/amd64 and
  linux/arm64, the entry point `/relay`, the user 65532:65532. With the container driver:

  ```toml
  [driver.container]
  relay_image = "ghcr.io/buildwarden/relay:v1.0.0-dev.1"
  ```

- **A relay release's files** gain, for each `<arch>`, `amd64` and `arm64`,
  `oci-image_<arch>.tar`: the image, as the shape `oci-image/v1`. `docker load -i` takes it,
  as `ghcr.io/buildwarden/relay:<the release's tag>`.
- **`relay-release.json`** gains, for each architecture,

  ```json
  {
    "shape": "oci-image/v1",
    "os": "linux",
    "arch": "amd64",
    "image": "ghcr.io/buildwarden/relay@sha256:<hex>",
    "files": {
      "archive": {"name": "oci-image_amd64.tar", "size": <n>, "sha256": "<hex>"}
    }
  }
  ```

  and `specs` names `relay-shape-oci-image/v<x.y.z>`.
- **The release's notes**: the first paragraph also names the container image `oci-image/v1`
  for each architecture and links its document at its tag. A section "## The container
  image" gives the image's reference by tag, each architecture's by digest, and says that
  `oci-image_<arch>.tar` is the same image.
- **`cargo xtask release manifest <dir> [-image <repository>]`**: the repository the images
  are, or will be, pushed to, with no tag and no digest. New refusals:
  - `release: <dir> holds oci-image_<arch>.tar but no relay_linux_<arch>: an image ships with its binary`
  - `release: oci-image_<arch>.tar is not an OCI image layout of one image for linux/<arch>: <what it is>`
  - `release: -image <value> is not a repository: give it as <registry>/<path>, with no tag and no digest`
  - `release: -image is given and <dir> holds no oci-image_<arch>.tar`
  - the "no file of a release" refusal lists `oci-image_<arch>.tar`, and `release: wrote ...`
    lists `the shape oci-image/v1 for <arch>`.
- **`cargo xtask release check-tag`**: `the tag v0.2.0 makes no release: the relay's versions
  start at v1.0.0, and the v0 tags of ghcr.io/buildwarden/relay are the Go relay's`.
- **`cargo xtask release check`** on Linux needs docker for a release that carries the image;
  without it the suite fails and says so.
- **The publish job**: `ghcr.io/buildwarden/relay:<tag> is already another image, and a tag is
  never moved: tag another version`.
- **buildwarden-specs**: `relay-shape-oci-image/v1.md`, its schema, and
  `bw-conformance-relay-shape-oci-image` with the README's `run`, `requirements` and
  `version`, and every suite's exit codes. No exit code changes.
- **Docs in the same change**: relay `README.md` (the image is released), `CONTRIBUTING.md`
  "Releasing" (the files, the versions from 1.0.0, the image's tag, the package access and
  re-running a failed publish; for an operator: `docker build` with `image/Dockerfile`,
  `docker save`, `-image`), `docs/running.md` (running the image, and what its launcher
  gives it), `conformance/README.md`; specs `README.md`.

## Defaults and fallbacks

- `release manifest` without `-image` writes entries with no `image`: an operator's build is
  in no registry unless they say which. The workflow always gives it.
- A release directory without `oci-image_<arch>.tar` has no `oci-image/v1` entry for it. The
  workflow's `assemble` job requires both.
- The suite runs the image with `docker` and no other runtime.
- `image` and `archive` do not stand in for one another (Decision 3).
- No tag moves, `latest` included. A tag that is there already is accepted only when it
  names exactly this release's two images, which is what a re-run finds.

## Security

- **The `publish` job's token gains `packages: write`**, and no other job's does. It still
  runs only on a tag, checks out nothing and runs nothing of the repository. Until it, no
  job holds a credential of the registry. Pull requests' dry runs never push.
- **What the grant reaches**: with it, a tag's run could write any tag of the package, the
  Go relay's and `latest` included. What holds it: the job pushes two digests and the
  release's own tag, only after finding that tag absent or already right, and `check-tag`
  refuses the v0 versions before anything is built.
- **What is pushed is what was tested**: the archives are held to the manifest's sha256, and
  the registry's digests to the entries'.
- **No trust root**: the document defines no check and no signature (FORM-15).
- **The image's posture is unchanged**: an ordinary user, no capability, a read-only root.
  Its launcher opens the ports from 53 up in the container's own network namespace only.
  What the container may reach is the launcher's to bound (Decision 6).
- **The claim token** is in the container's environment, which whoever can inspect the
  host's containers can read; the document says so.

## Tests

- **Unit** (specs suite), on fixture releases: a whole entry passes, with and without
  `image`; each fails: two entries for one `arch`, no `archive`, a tag or an index's digest
  in `image`, a digest of another image, a wrong size or sum, two manifests in the layout, a
  blob that is not its digest, another platform, another relay, a second file in the root,
  another user or entry point, a `Cmd`. No entry: not applicable. Every requirement is cited
  or listed.
- **Harness**: a release's archive starts in the sandbox and is claimed; its image and
  container are gone afterwards; an archive without docker's `manifest.json` runs too; a
  host without docker is an error that names it.
- **Unit** (relay xtask): the entries from a directory with the archives, with and without
  `-image`; each refusal above; a directory without them gives the manifest it gave before;
  `check-tag` accepts v1.0.0-dev.1 on the program trunk and refuses v0.2.0-dev.1. The tests
  that accept v0 tags move to v1, their intent the same.
- **CI** (relay): the `release` dry run on the PR passes on both architectures: the saved
  image, the manifest, the notes, and `release check` with every suite, the image run on its
  own architecture's runner.
- **What only a tag shows** is the push: Jeff's `v1.0.0-dev.1` is its first run. After it:
  the tag resolves to the two digests, `latest` still has the digest it had before, and
  `release check` passes on the published release's https location.
- **The use cases**: an operator's release is the unit and dry-run path without `-image`.
  The container driver's `relay_image` runs an image of this Dockerfile already
  (container-rust-relay); this item changes no driver and names no host.
