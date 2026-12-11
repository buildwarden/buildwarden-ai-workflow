# M2: relay-core and relay-native on the kernel path, with the OCI image

## What and why

After M1, relay-core has no behaviour and the Go relay is the only working relay. This
item ports what the Go relay does (the claim, HTTP and HTTPS proxying with TLS
interception, the signed ledger and the collector client, DNS on the build link and the
DHCP lease in vm mode) to relay-core, with relay-native as the Linux kernel-path binary
and the OCI image built from it. It follows the pinned seam specs and the decisions below,
and does not copy the Go relay's known defects. M2's done-when is this item plus
`m2-relay-appliance`, which boots the appliance under qemu against the suites.

Scoped with Jeff on 2026-12-10. The post-quantum survey behind the crypto choices is
summarised in `ledger-pq-signature`'s and `relay-tls-aws-lc-rs`'s notes.

## Decided by Jeff

All 2026-12-10, in scoping.

- M2 is done when relay-native (musl, amd64 and arm64) passes the pinned relay suites as
  an exec target in vm and container mode, the OCI image passes them as an oci target,
  and the appliance boots under qemu against them. No shape documents, no release.
- M2 is two items: this one, then `m2-relay-appliance` (image tooling, init, firewall,
  the qemu VM-image launcher, seam 8's FORM-32/35 amendment).
- Launch: seam 8's interface (FORM-28/29), with no detection or defaults; the harness
  gains `{build_if}` in a conformance pre-release; container mode takes the only
  non-loopback IPv4 interface and refuses to start if there are several.
- Resolver: no platform configuration. A claim with no `upstream_dns` is refused
  (CLAIM-32's cannot-be-read clause); the harness gains a "no resolver configuration"
  target declaration; the container driver sends `upstream_dns` at M6.
- Upstream roots: none built in. Upstream TLS trusts only the claim's `upstream_ca_certs`.
  Jeff's reason: a compromised key may need urgent revocation (there was a recent leak),
  so it is better codified that the driver is either explicitly configured or by default
  forwards its own CA certs to the relay as part of its initialization
  (`driver-forwards-upstream-ca`).
- `upstream_ca_certs` is a non-empty list of PEM bundles, or `null`: no upstream roots,
  so HTTPS from the build is refused (the intranet HTTP-only mode). Absent is refused,
  and an empty list is refused, because it far more likely means a driver that could not
  find its certs than a deliberate omission. A relay-claim change states it, and the
  suite tests both refusals.
- Upstream scheme modes (`as-requested`, `always`, `never`) and the upstream proxy they
  need are a later feature (`relay-upstream-scheme-modes`). This item adds neither, and
  its design records why: `as-requested` is today's behaviour and will be the
  configure-less default, so the later feature only adds to the spec.
- Ledger metadata records intent (what the build asked for), so validators can replicate
  the fetches; it is not signed (build-ledger v1). What the relay did upstream, and how it
  read its configuration, belong in a relay log for the CI provider, not the ledger.
- A failed ledger stream to the collector fails closed: further proxying is refused and
  the failure is reported at completion. Reconnect and resume is
  `collector-reconnect-resume`.
- Divergences from Go: where Go diverges or the spec is silent, the strict,
  spec-intended thing, each listed in the design's divergences-fixed table, with no suite
  change until M6. N19: the CA's lifetime covers the build (the claim's build timeout plus
  a margin; leaves carry the CA's expiry; no mid-build rotation; with no timeout, a
  stated fixed limit and a visible failure past it). N21: an unreadable exit code is a
  failure with a distinct reason, never 0.
- TLS: rustls (at least 0.23.46, RUSTSEC-2026-0349) with rustls-graviola, keeping the
  pure-Rust rule; hybrid X25519MLKEM768 upstream, as Go already negotiates; aarch64 Hermit
  built with `+aes,+sha2`. aws-lc-rs is attractive for FIPS and government use:
  `relay-tls-aws-lc-rs`, switched to early if graviola blocks the Hermit build.
- The build-facing CA and its leaves are ECDSA P-256, the algorithm chosen in one place.
- Hybrid key exchange is locked in: a SHOULD in the guest API (GUEST-43) and a suite case
  asserting the negotiated group, in this item's spec pre-release.
- Post-quantum ledger signing is its own item (`ledger-pq-signature`, composite, the
  default once available when the claim names no scheme). This item signs
  `ed25519-sha512` through a signer that dispatches on the scheme name.
- Runtime: tokio in relay-core without `net`, all logic over generic byte streams and a
  datagram trait; relay-native owns the sockets, netlink, the DHCP socket and port
  binding. Hermit's kernel stack is not used: Decision 12 puts the unikernel and host mode
  on the relay's own stack over frames, and Hermit's stack has one interface, addressed at
  boot, as a DHCP client.
- HTTP: the captured and the hashed header bytes are the same byte string, a plain-text,
  uncompressed HTTP/1.1-form header block. HTTP/1.1 is hashed as the wire bytes. HTTP/2
  upstream is not ruled out (`relay-upstream-http2`); this item stays HTTP/1.1 upstream,
  as Go does, with the recorder on a header-block type.
- No publication: CI builds and tests the artifacts; nothing goes to
  `ghcr.io/buildwarden/relay`. Pins start from `ledgerfirst-pins`'; this item's spec
  changes go out as pre-releases on buildwarden-specs' program trunk.
- Parity beyond the suites: every record's metadata must validate against the schemas in
  buildwarden/buildwarden's `specs/` (pinned by commit). The differential test against Go
  compares only what is material to what is produced, with room for implementation
  differences (concurrency, interleaving, chunking, timing, keys); the design names what
  is compared and what is not, and why.
- Merge order: buildwarden-specs first, buildwarden-relay after it (once Jeff has
  pushed the pre-release tags), buildwarden-ai-workflow after the relay.
- Design, 2026-12-10, pair sitting:
  - Container mode also takes `--build-if`: at the claim the relay takes that
    interface's one IPv4 address and refuses the claim (400) with none or several
    (a seam-8 pre-release amending FORM-28/29/35, and a new CLAIM-54). "Refuse to
    start" becomes "refuse the claim": the harness gives a container relay two
    interfaces under exec and none at start under oci.
  - `upstream_system_ca` and CLAIM-27 are removed from relay-claim v1 in this
    pre-release.
  - N19: an optional claim field `build_timeout_seconds` (new CLAIM-55); the CA is
    valid from the claim - 1 h to the claim + max(24 h, timeout) + 1 h, or + 25 h
    without one.
  - Fail-closed: every request the relay would record is answered `503 ledger
    unavailable`, unrecorded, and in-flight exchanges are aborted; heartbeat,
    `/exit`, the CA endpoints, health and DNS keep working; `complete.error` names
    the failure; a GUEST-46 clause, no case until M6.
  - Bodies are hashed with the transfer coding removed and the content coding kept;
    header blocks as wire bytes.
  - An unreadable exit code completes with `exit_code` 1 and the reason in `error`.
  - Q5: an `https` `collector_url` is refused at start (500), as CLAIM-23/50 allow;
    collector roots are an idea (`relay-collector-roots`).
  - Q7: Jeff pushes the specs pre-release tags.
  - Q8: D5 to D8 are narrowed in this relay-claim pre-release; cases only for the
    refusals Jeff ordered plus "an entry with no certificate".
  - Q9: inputs stream with no relay limit, hashed as they go, never cut.
  - Q10: the relay does not check the environment's metadata against a schema; it
    checks only that it names one, since types outside buildwarden-specs must stay
    possible. The parity test validates the metadata the relay writes.
  - Q11: the parity job's Go module pinning buildwarden by commit is accepted as a
    CI-only test fixture, retired at M6.
  - Q12: OCI reproducibility is a nice-to-have, not a requirement.
  - Q15: GUEST-46 as written in M2; refusing loopback and the relay's own addresses
    in every mode is an idea (`relay-refuses-self-dial`).
  - Q14: HTTP trailers are forwarded unchanged in both directions and the trailer
    block is recorded as one more header checkpoint before the close, so every
    byte the build receives stays in the ledger.
  - The design as committed, read part by part in the sitting: its What a user
    sees (launch, refusals, exit statuses, log, replies, image), Defaults (the
    timeouts and limits in its table), Security and Tests parts, and the
    divergences-fixed table. Final design review passed in the sitting.
- Build, 2026-12-10: until the specs tags exist, the relay's conformance pin modules
  point at Go pseudo-versions of buildwarden-specs#15's head commit, so the new suites
  run in the relay's CI during build and review; the relay's pin check accepts such a
  pseudo-version until then. At merge, once specs#15 has merged and Jeff has pushed the
  tags, one last relay commit moves the pins to the tags and CI runs again.
- Pins, 2026-12-11, after merging specs#15 and relay#10 before the pin move: relaxed
  pinning stays (the relay pins buildwarden-specs by commit, through `INTERIM`) until
  most of the functionality has landed, and the specs are tagged as few times as keeps
  everything moving without complex orchestration. The pin move to tags, and the
  removal of `INTERIM` with the strict check's return, wait for that.
- The program design gains a line in the M3 row (read `relay-tls-aws-lc-rs`) and in the
  M6 row (`driver-forwards-upstream-ca`), and its M2 row is split in two.

## From the old loop's observations

- N7: read the claim body strictly (CLAIM-18; a21). The spec's narrowing to a MUST is
  `claim-strict-read`.
- N12: `http://cwd//` must not reach the collector as `GET /v1/context//`, which the disk
  collector redirects to the root's listing (COLLIN-12, -29); the suite checks dot segments
  only.
- N14: an input over the limit is an error, not cut at 2 GiB and served as the collector's
  200 (COLLIN-28).
- N15: bound a capture's name: an unbounded Host makes the collector answer 400 and loses
  the capture, or ends the tunnel (COLLOUT-16; `disk-collector-refusal-ends-session`).
- N20: record a response's header fields byte for byte as sent, the relay's own 502
  included (GUEST-44, -49; RELAY-02, restated at M6, when relay-guest-api's cases should
  assert that the record equals the reply).
- N25: close a refused artifact's exchange (413 or 500) in the ledger (GUEST-29); at M6,
  relay-guest-api's refusal cases should assert no exchange is left unclosed.
- N33: refuse an artifact from 2 GiB plus one byte, keeping GUEST-29's SHOULD; at M6,
  `artifactTooLarge` can tighten to it.
- Collector redirects (N13) are `relay-no-collector-redirects`, an unscoped relay feature.
- Before relay-core runs through collector-outputs, `ledgerfirst-handler-order` lands
  (it blocks this item).
- The specs harness has no VM-image launcher. Whichever of M2, M3 or seam 8's item first
  has a VM image and a CI that boots it builds it (seam-specs a6) and runs the relay suites
  against it, qemu first: that is `m2-relay-appliance`. The Go relay VM image itself need not be validated
  (`seam-specs-relay-suite-relay-vm`, closed at M6).
- M3 (not yet filed) builds the harness's macOS exec launcher (root for loopback aliases on
  53, 80 and 443) and runs the relay suites on macos-vz (`seam-specs-relay-suite-macos-host-mode`).

## Decided without Jeff

- The `upstream_ca_certs` refusals: the design's wordings ("What a user sees") and
  Decision 3's `upstream_ca_certs: ` prefix disagree, so the cases require only
  `invalid claim: ` and the field's name; the model relay uses the design's wordings.
- CLAIM-55 also refuses a `build_timeout_seconds` that is not a positive integer (400);
  `caLifetime` checks the CA's not-after with and without the field, within a minute.
- The design's https-collector variant became its own case, `collectorHTTPS`, at an
  unreachable address (500 before anything is dialled).
- D5 to D8 are narrowed as MUSTs inside CLAIM-8, 12, 25 and 50; the new observations are
  N34 to N39 (N38 the CA lifetime, N39 DetectSelfIP).
- Test origins count ClientHellos, so the `null` case proves no handshake was tried.
- `token_required` is refused on an external relay (the harness cannot start one without
  a token); `no_resolver_config` is accepted on every launcher.
- The sandbox's `Stop` is idempotent: `caLifetime` stops its first relay before the
  runner does.
- relay-native: `--<name>` without `=` reads "is not an argument: write
  --<name>=<value>", as `-<name>` does; an argument that is not UTF-8 is refused by name.
  Until the claim endpoint exists, well-formed values exit 1 saying nothing is served.
- The interim pins (Jeff's answer): the specifications at buildwarden-specs#15's head
  require harness `v0.3.0-dev.3`, which has no tag, so a pseudo-version alone cannot
  resolve. Each pin module also maps that version by one `replace` line to the harness at
  the same commit. `cargo xtask conformance` accepts such a line, and a pseudo-version,
  only of that one commit (`INTERIM` in xtask), and refuses every other commit and
  `replace` as the trunk does; a test holds the repository's own pins to the check.
- The claim reader: relay-core decodes JSON, base64 and CBOR with its own strict readers,
  no dependency. The environment's payload is read as strictly as the claim (a repeated
  member is unusable, 500). A PEM entry's blocks must be base64 and one DER sequence;
  that each is a certificate the TLS library accepts is checked when the roots are built.
  `build_timeout_seconds` is plain decimal digits (`1e3` and `1.0` are refused).
- The exit code (N21): two `code` parameters are unreadable, as "from one `code`" reads.
- A capture name over 255 bytes cuts its path first, then its host, then its method.
- DNS: a message with QR set is dropped; another opcode gets NOTIMP; a query that is not
  one well-formed question gets FORMERR, as the Go relay's DNS library does.
- HTTP: a chunk-size line is at most 4 KiB and a chunk size at most 16 hex digits.
- TLS: the build-facing CA and leaves are signed through graviola's ECDSA P-256 with the
  certificates' DER written by relay-core; a leaf's CN is its host; the CA's not-after is
  capped at 9999-12-31; an IP literal in SNI is treated as no SNI and refused.
- The collector client opens one HTTP/1.1 exchange per request through the tunnel; the
  claim endpoint takes one request per connection.
- Proxy: CONNECT's URL is recorded as written; a reserved-host request whose path cannot
  be decoded gets 404; an input is streamed when the collector gives a Content-Length,
  else read whole to give its length, with no relay limit (Q9); `/health` and `/ca.pem`
  answer any method; `/v1/output` is refused (503) once the ledger has failed. A
  proxied exchange, an input or an artifact in flight when the ledger fails is dropped
  where it stands and its build connection ends. A kept upstream connection is reused
  only while nothing waits to be read on it.
- Start: the design binds the ports (its step 3) before the ledger is opened (step 5);
  the relay opens the ledger and sends the environment's PUT first, then binds every
  build-facing port before `ready` and the claim's 200. A port that cannot be bound still
  fails the start (500, D19), leaving the collector a ledger of its header alone.
- A build-facing listener's accept or receive that fails for the moment (out of
  descriptors or memory, or an error a peer brought, as accept(2) lists) is logged and
  tried again after 100 ms; any other error ends the relay with status 1.
- relay-native: the design names rustix for `RLIMIT_CORE` and tokio's `signal`; both go
  through nix (`resource`, `signal`), SIGTERM and SIGINT waited for on a thread of their
  own, because tokio's `signal` brings a second windows-sys and deny.toml refuses
  duplicates.
- vm mode: route netlink through netlink-packet-route and netlink-sys alone (rtnetlink
  brings a second nix, syn and thiserror). CLAIM-36 reads routes from every table and
  counts only those that leave by another interface. CLAIM-37 also brings the interface
  up. CLAIM-38 refuses an interface with several IPv4 addresses, as CLAIM-54 does, rather
  than pick one; the kept address's network is the build link that CLAIM-41 refuses.
- Conformance: `cargo xtask conformance` alone still builds and runs; the image's
  Dockerfile is `image/Dockerfile`, built from `target/conformance`; `run` reads the
  host's OS from Rust (as GOOS spells it), so it runs no `go` at all.
- Log: relay-core writes through a `Log` the platform gives. Each upstream root is logged
  by its SHA-256 fingerprint without its subject, which would need a certificate parser.
  Every refused claim request is logged (an error at 5xx, else a warning); a collector
  input it answers 404 is absent and not logged; a completion that delivered less than
  everything is an error line.
- The launch refusals (FORM-29) are checked by `conformance build` on the staged binary
  (11 malformed launches, exit 2, nothing on stdout), since relay crates cannot spawn.
- Parity: the ledger holds no payloads, so each record's hash block is not checked
  against its chunk; each direction's body is compared by size, and by its hash block
  when one record holds it. A response's first line is compared by its status (Go writes
  an HTTP/1.0 status line as 1.1), the relay's own 502 blocks are left out with their
  fields (N20), and `Date` with `Connection`. The scenario's environment type is
  `parity/v1`. The pin of the Go relay is `[parity] buildwarden` in pins.toml, checked by
  `check-pins`, which also holds the driver's harness lines to the conformance pins'.
- A stop exits 1 with its reason when no completion was delivered with the ledger
  finished and acknowledged, and 0 after one, as the exit-status table says.

## Merge order

1. buildwarden-specs#15 merged (9c2b093); no tags pushed.
2. buildwarden-relay#10 merged (e252e4d) with its pins at buildwarden-specs#15's head
   commit and the `INTERIM` allowance in `xtask/src/conformance.rs`, by Jeff's decision
   of 2026-12-11 (above).
3. buildwarden-ai-workflow#21 merges.
