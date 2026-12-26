# Each relay release publishes the relay's container image

## What and why

The container driver will run a named relay image (container-rust-relay), but no release
publishes one that holds the Rust relay. Jeff, 2026-12-24: "We likely didn't include the
container build/publishing as a part of the VM image releases, but we certainly could as
we do have a container package in the github organization for the relay today and could
reuse it".

## Decided by Jeff

- 2026-12-24: the brief, on a card ("Approve both"), at priority 4, after the VM image's
  release work. He was told that `latest` stays the Go relay's until that is retired, that
  v0.1.0 to v0.6.0 are taken, and that he gives the relay repository write access to the
  package.
- 2026-12-25 (q1): the image's name stays consistent and does "not include rust in the name";
  chosen on a card: `relay:v1.0.0-dev.1`, in the existing package. The relay's next pre-release is
  v1.0.0-dev.1 and the image's tag is the release's tag. In his words: "I think I might be alright
  with actually tagging the new relay with 1.0 while we use the pre-release tagging/versions as
  that will be the intent once the componentization program finishes and they begin to stabilize
  and settle". A package named `buildwarden-relay` was the other option.
- 2026-12-25 (q1, card): "Test it as a file first" (1a): the entry carries the image as an archive
  file too; `verify` tests it, and `publish` pushes those exact bytes.

## Decided without Jeff

- The shape is `oci-image/v1`, in `relay-shape-oci-image/v1.md`, with the prefix `OCIIMAGE`:
  FORM-15 sets the directory name, and the ledger already names the environment type so.
- One entry per architecture, whose `image` names that platform's image by digest, not an
  index or a tag: the manifest then names fixed content, and a launcher picks the entry as
  it picks a binary, for its own architecture only.
- In the shape the archive file is required and `image` optional, so that an operator needs no
  registry; this project's releases carry both. A launcher uses one, never the other in its
  place, and the archive when a check is configured, since a check reaches only files.
- The image is the release's binary alone, as `image/Dockerfile` makes it: `/relay` byte for
  byte, entry point `/relay`, user 65532. The entry has no `memory_mib`: the binary's applies.
- The launcher sets `net.ipv4.ip_unprivileged_port_start` at most 53, gives a read-only root
  and no volume, starts the container with no restart, and claims with `upstream_dns` and
  no `build_link`. It chooses the claim address and the interface's name.
- The release's tag names an index of the two architectures' images, so one reference works on
  both; a release pushes no moving tag, and refuses a tag that already names another image.
- `release check-tag` refuses versions below 1.0.0: the package's v0 tags are the Go relay's.
- `release manifest` names a registry only when told, by a new `-image <repository>`: an
  operator's manifest must not name this project's package.
- The archive is saved from the image the `oci` target's suites ran, not built again.
- The release is made visible last, after its images and its tag are in the package.

- The harness hands docker the archive's layout with a `manifest.json` of its own, since
  docker's classic image store loads by that file alone; its one manifest is annotated with a
  name of the harness's own in docker's full form (`docker.io/library/...`): docker 29's containerd
  store keeps a short name as it is, under which `docker run` then finds nothing.
- The build job saves with `docker save --platform linux/<arch>`: with docker's containerd image
  store a plain `docker save` writes an index holding the image and a provenance attestation,
  which is not one image manifest (OCIIMAGE-3). `release manifest` refuses such a file and says so.
- `release manifest` reads the archive with a small tar and JSON reader of xtask's own
  (`xtask/src/oci.rs`), adding no dependency; it reads only the manifest's digest and platform,
  and leaves every blob's digest and the image's content to the shape's suite.
- The publish job logs in to ghcr.io before it reads the tag, not after creating the draft, so
  that a private package's tag is read with the same credential that pushes.
- The relay pins the new suite at Jeff's tag, `relay-shape-oci-image/v0.1.0-dev.1`. While the item
  was built it named buildwarden-specs#31's head (`INTERIM`), which is empty again.
- Merging the specs trunk (the release's binary in container mode, no `Declared.Launches`): a
  release's image is still started in the Linux sandbox alone, so `Declared.Containers` is Linux
  alone, as `Boots` is.
- The specifications all require the harness's next development tag, `v0.3.0-dev.9` (ci's
  check-release asks it of a change to the harness), and the relay's pin of this suite takes it at
  that tag, with no replace line; the other pins stay at `v0.3.0-dev.8`. A test holds each pin
  module to its go.mod and go.sum, as a suite's binary was once committed in one.
- Every step of the publish job runs in `release/` under bash with pipefail, set once for the job,
  and an xtask test holds it there (f6). The dry run skips the job, so its own steps were run in
  order against a throwaway local registry, with the GitHub release calls alone stubbed.
- buildwarden-relay#33 holds the relay's change on a new branch, to replace #32, whose history
  holds a 16 MB suite binary committed by mistake.

## Merge order

1. relay-simplify, relay-release-hyperv-disk and this item's buildwarden-specs#31 have merged.
2. Jeff's tags `conformance/v0.3.0-dev.9` and `relay-shape-oci-image/v0.1.0-dev.1` are pushed.
3. The buildwarden-relay PR (#33), whose pins are at those tags.
4. Jeff tags `v1.0.0-dev.1`. He gave buildwarden-relay write access to the package on 2026-12-25.

## For the designer

- buildwarden-relay's `image/Dockerfile` already makes the image, and its conformance has
  an `oci` target. CI never pushes it.
- The kit refuses a shape published as an image when `relay_verify` asks for a check,
  since the manifest states no digest for it.
- `release.yml`'s publish job is the only one that can write, and runs nothing of the
  repository. Pushing the image needs `packages: write`: keep it to that job.
- podman sets no `net.ipv4.ip_unprivileged_port_start`, so the non-root image cannot bind
  53, 80 and 443 there unless its launcher sets it (container-rust-relay, Decision 5).
