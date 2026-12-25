# container-rust-relay: design

Refs: driver = buildwarden-driver-container at `origin/program/componentization` (fc0c286),
kit = buildwarden at `origin/program/componentization` (84a20562).

## Decisions

1. **The brief's approach, unchanged.** The driver gets the relay with the kit's
   `relaysource.Get`, wraps its binary in a local image, or runs the image `relay_image`
   names. It builds nothing of the relay from source, in a `dev` driver either.
2. **One default source, pinned in the driver**: one relay release's URL, a constant moved
   by an ordinary change, `v0.1.0-dev.2` or a later release if there is one when this is
   built. Why: the relay a build gets no longer depends on the day.
3. **One compatible entry, `binary:linux/native`**, which is also the default of
   `relay_shapes`. Why: a relay of another architecture would run only under emulation, and
   the image's own shape is not specified yet.
4. **The wrapped image is named by its content**, `warden-relay-image:<hash>` over its
   Containerfile and the binary, and kept, as the holder's image is. It is made in the
   build's work directory from an embedded Containerfile: `FROM scratch`, the binary as
   `/relay` (0555), `USER 65532:65532`, `ENTRYPOINT ["/relay"]`. Why: no base image to pull,
   and a second build makes nothing. The name differs from `warden-relay:<build id>`, which
   an older driver's `clean` removes.
5. **The relay's container is started the same way for both images**: the launch arguments
   `--mode=container --claim-addr=0.0.0.0:8301 --build-if=eth0` after the image's name, and
   `--read-only`, `--cap-drop ALL`, `--security-opt no-new-privileges` and
   `--sysctl net.ipv4.ip_unprivileged_port_start=0`. Why: FORM-37 allows no writable
   storage, and the relay needs no capability once it may bind 53, 80 and 443 as an
   ordinary user (FORM-36), which docker allows by default and podman does not.
6. **The claim carries the relay container's own resolvers** as `upstream_dns`: the IPv4
   nameservers of its `/etc/resolv.conf`, read by the sidecar in the same run that opens
   port 53 to them. Why: this relay reads no resolver configuration, and one reading for
   the firewall and the claim cannot disagree. With none, the build stops.
7. **`relay_image` beside `relay_source`, `relay_shapes` or `relay_verify` stops the
   build**, whichever table, alias or variable set them. Why: a named image is no release,
   so none of the three could apply to it (Jeff, for `relay_source`).
8. **A relay that stops at its start is reported with its own words.** When the relay's
   container is no longer running at isolation, the error has its exit code and the last
   lines of its log, instead of the sidecar's.

## How it works

buildwarden-driver-container, in place of `relaySource`, `goRelayOCI`, `releaseRelay`,
`sourceRelay` and `buildRelayFromSource`:

```
probe of run, run, doctor:
    relay_image set (WARDEN_IMAGE included):
        "dev", or not an image reference -> refused
        relay_source, relay_shapes or relay_verify set -> refused, naming both places
    else check the three keys (the kit's; no download in the probe or doctor)

setup, the relay:
    relay_image set -> the engine has it: use it; else pull it. No other is tried
    else r := relaysource.Get(source, [binary:linux/native], check, work dir, cache)
         tag := warden-relay-image:<hash of Containerfile and binary>
         the engine has tag, or build it

start the relay container with Decision 5's flags and arguments
isolate the relay: as today; the sidecar also prints the resolvers it opened
    the container has stopped -> Decision 8's error
report relay-started with claim_values.upstream_dns := those resolvers
```

The rest of the flow, the relay's firewall included, is unchanged: in container mode what
the relay may reach is the driver's to bound. `go.mod` moves to a kit commit that has
`relaysource.Get` (b840e83 or later) and no longer names `cmd/relay` as a tool. `clean` and
`reap` no longer look for dev relay images.

buildwarden, docs only: `configuration.md` says that the container driver from its own
repository reads the three keys and links its guide, and that the bundled copy does not.

**Merge order**: the driver first, then buildwarden. No tag of Jeff's is needed.

## What a user sees

- **`relay_source`, `relay_shapes`, `relay_verify`** under `[driver.container]` and
  `[driver]`, as the driver contract has them. Defaults: the pinned release's URL,
  `["binary:linux/native"]`, `none`. `describe` lists all three, and the compatible entry.
- **`relay_image`, `[runtime] relay_image`, `WARDEN_IMAGE`**: an image whose entry point is
  the relay and takes its launch arguments. The guide shows the four-line Containerfile
  that makes one. An image of the Go relay is not supported.
- Lines: `[warden] Downloading relay <version> from <source>` (the kit's, on a download),
  `[warden] Building relay image: <tag>` (only when it is built), and
  `[warden] Using relay image: <image>` or `[warden] Pulling relay image: <image>`.
- Errors, each with `To fix:`:
  - `<where> is "dev": the driver no longer builds a relay from source` / `remove it to use
    the released relay, or set relay_source to a relay binary you built`
  - `<where relay_image> and <where other key> are both set: a named relay image is not
    taken from a release` / `remove one of them; to keep <key> for other drivers, set it
    under their own [driver.<name>] tables`
  - `the relay (<image or source>) stopped as it started, exit code <n>:` and the last
    lines of its log / `check that <where> names a relay that takes the launch arguments`
  - `the relay's container has no IPv4 resolver in /etc/resolv.conf` / `give the container
    runtime an IPv4 DNS server`
- **Gone**: `relay_image = "dev"`, and the Go toolchain's use for the relay in a `dev`
  driver, which still builds the executor and the holder.
- **Docs in the same change**: the guide (the relay, its keys, naming an image, "Building
  from source"), `how-it-works.md`, and AGENTS.md's native cases, whose `relay_image =
  "dev"` case becomes those below.

## Defaults and fallbacks

- The default source is the pinned release, the default entry the host's Linux binary, the
  default check none. A source that cannot be reached is an error: nothing else is tried.
- A named image that the engine has is not pulled again. A tag that moved is therefore not
  noticed; the guide says to name a version or a digest.
- None other. `eth0` is what the three runtimes name a container's one interface; it is not
  looked up, and a relay that finds none there refuses to be claimed.

## Security

- **The relay's container** goes from the runtime's defaults to no capabilities, a
  read-only root, no new privileges and an ordinary user. A named image gets the same
  flags; its user is its own.
- **What the relay may reach** is unchanged: the same firewall, applied and checked before
  the relay is reported. The resolvers in the claim are the ones it already opens.
- **The binary**: no check by default, as the driver contract says, and `relay_verify` turns
  one on. It is copied into the build's directory before it is checked and wrapped, so what
  was checked is what runs.
- **The claim token** stays in the container's environment, as today.

## Tests

- **Unit**: the refusals above from each place a key can be set, in the probe and doctor;
  the image's tag follows the binary's content; the resolvers read from the sidecar's
  output (one, several, IPv6 only, none); the relay's command line, for both images; a
  named image present, missing and unpullable. The contract's static tier covers the three
  keys.
- **CI, docker**: the lifecycle tier and the build-link cases with the default relay.
- **`container-any`, `linux-any` (docker and podman, rootful and rootless) and
  `macos-finch`**, on each:
  1. a default build over HTTP and HTTPS with an artifact, twice: the first downloads and
     wraps, the second does neither; `warden inspect` passes and `relay.log` names the
     pinned version;
  2. `relay_source` as a local binary, then as a release directory with
     `relay_verify = "manifest"`;
  3. `relay_image` naming an image built locally by the guide's Containerfile, then a
     reference that does not exist, which fails and tries nothing else;
  4. `relay_image` with `relay_source`, refused before anything is created;
  5. `warden shell`, where the host's existing cases include it;
  6. `make build-link`, and the host's existing cases in AGENTS.md.
- **`macos-any`**: `make build` and `make test`.
