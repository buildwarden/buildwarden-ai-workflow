# relay-shape-oci-image: design

Refs: relay = buildwarden-relay at `origin/program/componentization` (c78af92), specs =
buildwarden-specs at `origin/program/componentization` (b4833ff).

Stopped at q1 (how the release tests the image before it is pushed, and so what a shape
entry holds). The sections after Decisions wait on it.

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
3. **One entry per architecture, naming its platform's image by digest**: `os` `linux`,
   `arch` `amd64` or `arm64`, and `image` a reference of the form
   `<repository>@sha256:<64 hex digits>` that resolves to one image manifest of that
   platform, not to an index. Why: the manifest then names immutable content, as FORM-4
   does for a file, and a launcher takes the entry for its own architecture the way it
   takes a binary's or a `linux-vm/v1` entry (FORM-14, FORM-18), without emulation.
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
7. **The package's `latest` and the Go relay's tags are left alone**, and a release adds
   no moving tag of its own: each release pushes one tag, of its version, that it never
   moves, as a release tag is never moved. Its form is q1's second part (asked):
   recommended `rust-v<version>`, such as `rust-v0.1.0-dev.3`.

## How it works

Waits on q1.

## What a user sees

Waits on q1.

## Defaults and fallbacks

Waits on q1.

## Security

Waits on q1.

## Tests

Waits on q1.
