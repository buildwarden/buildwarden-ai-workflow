# m2-relay-core: design

Refs: specs = buildwarden-specs@674a92f, relay = buildwarden-relay@62bfabb,
bw = buildwarden@480069a2 (each `origin/program/componentization`), wf =
buildwarden-ai-workflow@658292e (`origin/main`). "(asked)" marks a point Jeff
has still to answer; the text is written for the recommended answer.

## Decisions

The brief's approach, unchanged in substance:

1. **Launch is seam 8's interface** (FORM-28/29): `--mode`, `--claim-addr`,
   `--build-if`, a required `WARDEN_CLAIM_TOKEN`, each `--name=value`, with no
   detection and no defaults. The harness gains `{build_if}` in a conformance
   pre-release. Container mode takes `--build-if` too: at the claim the relay
   takes that interface's one IPv4 address, and refuses the claim (400) when it
   has none or several; seam 8 (FORM-28/29/35) and a new CLAIM-54 say so. Why:
   seam 8 forbids detection and defaults, a new binary has no compatibility to
   keep, and the harness gives a container relay two interfaces (exec) or none
   at start (oci), so "the only non-loopback interface, at start" cannot work.
2. **No platform resolver configuration.** A claim with no `upstream_dns` is
   answered `400 claim refused: `, naming `upstream_dns` (CLAIM-32's
   cannot-be-read clause). The harness gains a "no resolver configuration"
   declaration. Why: the relay reads no file (relay:docs/invariants.md, "No
   filesystem"; RELAY-07).
3. **No built-in upstream roots.** `upstream_ca_certs` is a non-empty list of
   PEM bundles, trusted as the only roots, or `null`: no upstream TLS, so the
   build's HTTPS is refused and its HTTP is served. An absent field and an
   empty list are each refused with `400 invalid claim: upstream_ca_certs: `.
   A relay-claim change states this (CLAIM-26/27), and the suite tests both
   refusals. Why: trust is the operator's, and a compromised root must be
   revocable at once; an empty list more likely means a driver that could not
   find its certs.
4. **The upstream scheme is as-requested.** The build's `http` goes upstream
   as HTTP and its TLS as HTTPS. There are no scheme modes and no upstream
   proxy. Why: as-requested is today's behaviour and the later
   configure-less default, so `relay-upstream-scheme-modes` only adds a field.
   CLAIM-26 says so in a sentence.
5. **TLS is rustls ≥ 0.23.46 (RUSTSEC-2026-0349), default features off, on
   rustls-graviola.** Upstream TLS offers X25519MLKEM768 first, with a key
   share in its first ClientHello. The aarch64 Hermit build of relay-core uses
   `+aes,+sha2`. Why: pure Rust (relay:deny.toml bans cc, cmake and
   pkg-config), with hybrid post-quantum key exchange.
6. **The build-facing CA and its leaves are ECDSA P-256**, with the algorithm
   in one constant. The CA's lifetime covers the build (N19): an optional
   claim field `build_timeout_seconds` (new CLAIM-55) sets it, leaves carry
   the CA's not-after, and nothing rotates mid-build. Why: RUSTSEC-2023-0071
   rules out RSA, and one constant makes the change one line.
7. **Hybrid key exchange is locked in** by a SHOULD in GUEST-43 and a
   relay-guest-api case that asserts the negotiated group. The runner has no
   severities, so the case fails like a MUST's (specs:conformance/runner/runner.go:3).
8. **The ledger signs `ed25519-sha512` through a `Signer` chosen by scheme
   name.** An unknown name is refused. Why: `ledger-pq-signature` then adds a
   scheme without rewriting the signer.
9. **The runtime is split.** relay-core uses tokio with `rt`, `sync`, `time`
   and `io-util`: no `net`, and no `macros` (its attributes break
   `forbid(expect_used)`: relay:docs/invariants.md:95-96). All its logic runs
   over byte-stream, listener, dialer and datagram traits, with the clock and
   the RNG injected. relay-native owns sockets, netlink, the DHCP socket and
   port binding, through safe crates. A lint-sources row bans `tokio::net` and
   `std::net::{TcpStream,TcpListener,UdpSocket}` in relay-core. Why:
   Decision 12 runs relay-core over frames at M3, and the logic is tested in
   memory.
10. **HTTP/1.1 is hand-rolled on httparse, and h2 is used only for the claim
    tunnel**, as its client. A `HeaderBlock` type is the one byte string that
    is hashed and captured. A response's block is exactly what goes to the
    build, including the relay's own `Connection: close` and its own 502
    (N20). A request's block is the bytes received from the build, which is
    the intent. Bodies are hashed with their transfer coding removed and their
    content coding kept, as the pinned suites and Go do. Upstream stays HTTP/1.1. Why: hyper re-frames
    messages, and Go's re-serialisation is N20.
11. **The strict thing, wherever Go diverges or the spec is silent**, as the
    table below lists. No suite change for these comes before M6.
12. **A failed ledger stream fails closed.** Every request the relay would
    record (proxying, served inputs, artifact uploads) is answered `503 ledger
    unavailable`, unrecorded, and exchanges in flight are aborted;
    `/heartbeat`, `/exit`, `/ca.pem`, `/ca.crl`, `/health` and DNS keep
    working; `complete.error` carries `ledger stream failed: <cause>`. A
    GUEST-46 clause states it, with no case until M6. Never a 404 for inputs:
    that is N24's fail-open.
13. **An unreadable exit code is a failure, never 0** (N21). The completion
    carries `exit_code` 1 and an `error` that names the value.
14. **Nothing is published.** CI builds static musl binaries (amd64 and
    arm64) and the OCI image, and runs the suites. Nothing goes to ghcr. There
    are no shape documents, no `relay-release.json` and no release.
15. **Spec changes go out as `-dev` pre-releases on buildwarden-specs'
    program trunk, and all five pinned suites move.** relay-claim and
    relay-guest-api carry requirement changes. collector-outputs,
    collector-inputs and bootstrap-config are re-released only on the new
    harness. Why: each pin module builds its suite against the harness its
    go.mod names (relay:conformance/README.md:16-27), and every suite parses
    every target (relay:xtask/src/conformance.rs:63-93). An old harness
    refuses `{build_if}` and the new keys (specs:conformance/target/placeholders.go:22,
    target.go:258).
16. **The harness gains three target-format additions:** `{build_if}`,
    `[relay] no_resolver_config = true` and `[relay] token_required = true`.
    Why: FORM-28 puts the token in the environment, which the harness never
    counts as required (specs:conformance/target/declared.go:78-101), so the
    CLAIM-9 tokenless case would start relay-native without one.
17. **Parity:** every record's metadata the relay writes validates against the schemas in
    buildwarden's `specs/`, pinned by commit, and a differential run against
    the Go relay compares material content only (Tests, UC4).
18. **The program design** splits its M2 row in two and gains an M3 line
    (read `relay-tls-aws-lc-rs`) and an M6 line (`driver-forwards-upstream-ca`).

### Divergences fixed

Each row is Go's behaviour, then what the Rust relay does. "Spec" means the
pinned text already allows or requires the Rust behaviour. No suite case
changes before M6, apart from those Decisions 3 and 7 add.

| Id | Go (bw) | Rust | Rule |
|---|---|---|---|
| D5 | An unknown `capture_mode` captures nothing. A PEM entry with no certificate is ignored (relay/relay.go:314-323, proxy.go:41-43). | `400 invalid claim:` for both. | CLAIM-25, CLAIM-26, GLOBAL-10 |
| D6 | Opens the ledger before checking the environment, so a bad environment leaves a header-only ledger (relay.go:211-226). | Checks the environment first. The 500 stays. | CLAIM-28, CLAIM-50 |
| D7 | Upgrades any authorized POST to the tunnel (relaycfg.go:238-251). | Requires `Connection: Upgrade` and `Upgrade: warden-tunnel`; otherwise `400 invalid claim: not a tunnel upgrade`. | CLAIM-11, CLAIM-12 |
| D8, N26 | Accepts a bare token and stray spaces; `bearer` gets 401 (relaycfg.go:223). | Exactly `Bearer`, one space, then the token, compared in constant time. | CLAIM-5 to CLAIM-8 |
| D9 | Serves fixed `artifacts` paths for any method, so `GET /exit` completes the build (relay.go:499-525). | Each fixed path answers only its method. Any other method gets `404 not found`, never an upload. | GUEST-30 to GUEST-32 |
| D10 | Proxies a non-GET for `cwd` (relay.go:534). | `404 not found`, never proxied. | GUEST-17 |
| D11 | Cuts the request that crosses 256 MiB and answers 200; the budget check races (controlplane.go:29-46). | Reserves the budget atomically; the crossing request gets `413 output limit exceeded`. | GUEST-38 |
| D18 | A recordable request after completion panics the relay (ledger.go:134-145). | Records nothing and never crashes: `503 build complete`, and the connection closes. Unrecorded endpoints still answer. | GUEST-55 |
| D19 | Sends `ready` and the 200 before binding its ports, and ignores a failed UDP 53 bind (relay.go:245-251, dns.go:32). | Binds 53/udp, 53/tcp, 80, 443 and 8300 before `ready` and the 200. A failed bind is `500 relay start failed: `. | CLAIM-44, CLAIM-45, GUEST-51 |
| N5 | Does not see a collector refusing `PUT /v1/ledger` before it replies (relay.go:211-220). | A refusal seen before the 200 is a start failure (500). One seen after fails closed. | CLAIM-50, GLOBAL-11 |
| N6 | One tunnel for life; a closed tunnel spends the relay. | Kept (a22). | CLAIM-15, CLAIM-22 |
| N7 | Lenient JSON (relaycfg.go:267-270). | Strict: member names match case, duplicates refused, nothing after the object, base64 standard with padding, and `null` refused for every member except `upstream_ca_certs`. The same holds inside `environment` and `build_link`. | CLAIM-17, CLAIM-18 |
| N8 | Lenient CBOR for the environment metadata (relay.go:476-478). | One map with text keys: no tag, no null or undefined, no repeated key, nothing after it. | CLAIM-28 |
| N9 | A stalled claim body holds the relay. | The whole claim request has 30 s. After that, `400 invalid claim: not received in time`, and the relay stays claimable. | CLAIM-46 |
| N10, D17 | Reads `/etc/resolv.conf`. | Moot: no file is read (Decision 2). | CLAIM-32 |
| N11 | A refused vm claim leaves its address on the interface (vmlink.go:60-66). | Every check that can refuse runs before any interface change. | CLAIM-48 |
| N12 | Turns `http://cwd//` into `GET /v1/context//`. | Strips one leading and one trailing `/`, as GUEST-33 says, so `//` is the root, fetched as `/v1/context/`. The relay never sends an empty, `.` or `..` segment. | COLLIN-12, GUEST-33 |
| N13 | Follows collector redirects (collector_client.go:42). | Never follows one: a 3xx counts as not 200. This meets `relay-no-collector-redirects` for the Rust relay; that idea still owns the spec text. | COLLOUT-25, COLLIN-28 |
| N14 | Cuts an input at 2 GiB and serves it as the collector's 200 (collector_client.go:228). | Never cuts an input: inputs stream with no relay limit. | COLLIN-28 |
| N15 | Capture names are unbounded (relay.go:903-914). | Go's shape, with only `[A-Za-z0-9._-]` (anything else becomes `_`), at most 255 bytes including the suffix (host and path cut first), never empty or only dots. | COLLOUT-16 |
| N17 | Keeps a connection open after a response that ends when it closes (proxy.go:300-307). | Closes it once the body is sent. | GUEST-47 |
| N19 | CA and leaves are valid for −1 h to +24 h; leaves count from their own creation (relay.go:337-338, proxy.go:245-246). | The CA runs from the claim −1 h to the limit of Defaults row "CA lifetime" (`build_timeout_seconds`). Leaves carry the CA's dates. Past the limit, new handshakes on 443 are refused, logged once, and reported in `complete.error`. | GUEST-42, GUEST-48 |
| N20 | The recorded response head is not what was sent (relay.go:607-616). | The recorded and captured block is exactly the `HeaderBlock` sent, the relay's 502 included. | GUEST-44, GUEST-49, RELAY-02 |
| N21 | An unreadable exit code reads as 0 (relay.go:505-508, controlplane.go:56-61). | Readable is an optional `-` then decimal digits, within i64, from one `code`. Anything else completes with `exit_code` 1 and `error: exit code "<v>" could not be read`. The reply stays `200 ok`. Absent or empty is 0. | GUEST-22, GUEST-39 |
| N22 | Matches `Connection: keep-alive` exactly (proxy.go:391). | Parses `Connection` as a case-insensitive token list. | GUEST-47 |
| N23 | Reserved names match exactly (dns.go:59-62, relay.go:528). | `artifacts` and `cwd` match ASCII case-insensitively, with a trailing dot ignored, in DNS and in HTTP. | GUEST-18 |
| N24 | Any collector failure on `bootstrap`, `build-script` or `cwd` becomes 404. | Kept, outside fail-closed (`collector-failure-fails-open` is out of scope). | — |
| N25 | A refused artifact (413 or 500) leaves its record open (relay.go:650-680). | Closes the exchange: a close with size 0 and `http-body {"status":413\|500}`, and no partial-body checkpoint. | GUEST-29 |
| N33 | Stores an artifact of 2 GiB + 1 byte (relay.go:670). | Counts the bytes itself and refuses anything over 2,147,483,648 with 413. | GUEST-29 |
| L1 | A failed ledger write is logged and the build goes on (ledger.go:298-300, collector_client.go:188-195). | Fails closed (Decision 12). | GLOBAL-11, RELAY-02 |
| R1 | Uses the system roots, plus the claim's PEM; absent means system roots (proxy.go:29-46). | Decision 3. | CLAIM-26 |
| R2 | Reads resolv.conf when `upstream_dns` is absent. | Decision 2. | CLAIM-32 |
| R3 | Detects its mode and defaults every flag (G2). | Decision 1. | FORM-28, FORM-29 |
| R4 | RSA-2048 CA. | P-256 (Decision 6). | GUEST-48 |
| O1 | Forwards DNS over TCP through a UDP client, so a truncated answer reaches TCP clients (dns.go:49-54). | Forwards over the transport the query came on, and retries over TCP on TC, the relay's own lookups included. | GUEST-12, GUEST-15 |
| O3 | No timeouts on either side (proxy.go:53-96, 283-354). | The timeouts in Defaults. | — |
| O4 | Sends CONNECT upstream as an ordinary request, and passes on a 101. | `400 not proxied: CONNECT and Upgrade`, recorded as an exchange with no upstream. | RELAY-02, GUEST-41 |
| O5 | Proxies an `https:` absolute-form target on port 80 over HTTPS. | The same, under the claim's roots. With `null`, 502 and no connection opened. | GUEST-41, GUEST-43 |
| O7 | The transport drops interim 100 and 103 responses. | The same: neither forwarded nor recorded. | RELAY-02 |
| O6 | Forwards HTTP trailers and records them nowhere. | Forwards them unchanged, in both directions, and records the trailer block as one more `http-headers` checkpoint before the close, hashed and captured as a `HeaderBlock`. | RELAY-02, GUEST-44 |
| O8 | Signs a leaf for an empty SNI, then sends 502 (proxy.go:318-341). | Refuses a handshake with no SNI (an alert), and logs it. | GUEST-42 |
| O9 | Records an upstream status outside 100–599, which breaks `http-body`'s schema. | Answers 502 and records the 502. | metadata-http-body |
| O10 | Hashes `DumpRequest`'s re-serialisation, and adds a `User-Agent` upstream (relay.go:550). | Hashes the received bytes. Forwards the head unchanged except the target, which goes in origin form. Adds no header. | Decision 10 |
| H1 | Writes `"environment": null` in the header metadata when there is no environment (ledger/ledger.go:27-31). | Leaves the key out, as build-ledger v1 says. | build-ledger v1 |
| P1 | The direct-collector transport honours `HTTP(S)_PROXY` (relay.go:188-199). | No environment variable configures anything but the token. | CLAIM-31, FORM-28 |

## How it works

### buildwarden-specs (`feat/m2-relay-core`, merges first)

**Harness, conformance → v0.3.0-dev.3**

- `{build_if}`:
  - It joins the relay placeholders (placeholders.go:14-24).
  - Its value is the sandbox's `Names.Build`, which is reserved before `Build` (sandbox.go:131-139). Both the exec start (launch/relay.go:172-173) and the oci start (:251-252) pass it.
  - A target is refused when it uses `{build_if}` with `relay.link = "frames"` or the external launcher (target.go:352-389).
  - `claimHeld` expands with `build_if` set (launch/relay.go:73-91), so a missing `{claim}` is not masked.
- `no_resolver_config` sets `Declared.NoResolverConfig`, and then `ResolverConfig = launcher != "external" && !NoResolverConfig` (declared.go:91-101).
- `token_required` is an error unless `{token}` appears in argv or env. Then `NoClaimToken = !requiredInArgv && !TokenRequired` (declared.go:99-100).
- The model relay (conformance/relay):
  - It refuses an absent or empty `upstream_ca_certs` with the CLAIM-26 prefix, and accepts `null` for that member only (claim.go:132-133).
  - It drops `upstream_system_ca` and SystemRoots.
  - With `null`, it opens no upstream TLS and answers 502.
  - An https direct collector is refused at start, as CLAIM-23 and CLAIM-50 allow.
  - It sets `CurvePreferences` explicitly.
- The claimant always sends `upstream_ca_certs`: the field loses `omitempty`, and a nil slice means `null`, documented as "no roots" (claimant.go:48-59). It drops `UpstreamSystemCA`.
- The origin:
  - sets `CurvePreferences` to [X25519MLKEM768, X25519, P256] (origin.go:139-147);
  - records `Exchange.Group` from `r.TLS.CurveID`;
  - counts TLS handshakes on 443 even when no request follows, so a case can prove that no connection was opened.
- In-process configurations gain `container-without-resolver-config`, whose relay has `ResolvConf = nil` and which declares `NoResolverConfig`. `inprocess.Suite` needs some configuration to run every case (inprocess.go:25-28).
- The Models table moves relay-claim and relay-guest-api to v0.2.0 (version.go:35-52).
- go.work: replace v0.3.0-dev.3 with `./conformance`. `make check-release PROGRAM=1` holds it (README.md:229-246).
- The docs name the new keys: the format comment (target.go:8-41), README conventions (:122-126) and sandbox/doc.go:30-35.

**relay-claim → v0.2.0-dev.2** (its CHANGELOG is already headed `## v0.2.0`)

- **CLAIM-26** is rewritten as Decision 3, with the as-requested sentence (Decision 4).
  - The schema becomes `"type": ["array","null"]`, `"minItems": 1`, and `required: ["collector_url","upstream_ca_certs"]`. Update `v1.openapi.json` to match.
  - The field table says "array of strings, or null | Yes".
  - The example claim gains the member.
  - The Errors-table row for `400 invalid claim` cites CLAIM-26.
  - An entry that holds no PEM certificate, or one that cannot be parsed, is refused too .
- **CLAIM-27** and `upstream_system_ca` are removed. The identifier is never reused. The row, the schema property, the not-machine-checked entry and the Conformance list go with them.
- **CLAIM-18**: the leniency paragraph excepts `upstream_ca_certs`, whose `null` is a value of its own.
- **CLAIM-20**: notes that `upstream_ca_certs` is required, so it is not an optional field.
- **CLAIM-23**: no text change; the Rust relay refuses an `https` `collector_url` with `500 relay start failed: collector_url: https needs roots this relay does not have` (idea `relay-collector-roots`).
- **CLAIM-32**, clarity only: "a relay that reads no resolver configuration has none". Add the informative line "a claimant sends `upstream_dns` unless it knows its relay reads one".
- **CLAIM-55**, new and optional: `build_timeout_seconds`, a positive
  integer; the CA's not-after is the claim + max(24 h, it) + 1 h, and without
  it the claim + 25 h. Schema, field table, one case (the CA's not-after).
- **Container-mode address**: a new CLAIM-54, "a container-mode relay takes as its address the one IPv4 address of the interface `--build-if` names, when it is claimed; with none or several it answers `400 claim refused: `". It is not machine-checked.
- **Known divergences**, new N34 onward, sourced from this design:
  - Go reads an absent or empty `upstream_ca_certs` as system roots;
  - Go reads `null` as absent;
  - the Go claimants omit the field (bw:driver/session.go:134-140, cmd/collector/main.go:57-64);
  - Go accepts `upstream_system_ca`;
  - Go verifies an https collector against system roots;
  - Go detects its container address (DetectSelfIP).

  D5's `upstream_ca_certs` half is rewritten, and so are D5 to D8 . The intro's pointer moves from the deleted `docs/design/seam-specs.md` to wf:docs/history/designs/seam-specs.md.
- **The CHANGELOG** says plainly that the change is incompatible: every claimant that omits `upstream_ca_certs` is now refused. It also says the suite needs conformance v0.3.0-dev.3. The README index row gains "`v0.2.0` is next".
- **Cases**:
  - `base()` (helpers.go:135-141) and `authorizedClaim` (claim.go:33) send the harness CA.
  - New `upstreamRootsInvalid` (CLAIM-26, CLAIM-48): the member absent, `[]`, and `["not a certificate"]` .
  - `undecodable` gains "upstream_ca_certs a string".
  - `upstreamRoots` gains a `null` variant: accepted, an HTTP fetch succeeds, and the origin sees no handshake on 443. It drops the `upstream_system_ca` variants.
  - New `noResolverConfig` (CLAIM-32, CLAIM-48, CLAIM-49): it applies under `NoResolverConfig` and expects `400 claim refused:` naming `upstream_dns`, then a 200 to `base()`.
  - `resolverDefault` reports not applicable, with the reason "the target declares that the relay reads no resolver configuration".
  - `collectorAtURL` gains an https variant expecting the 500.

**relay-guest-api → v0.2.0-dev.1** (new `## v0.2.0`)

- **GUEST-43**:
  - The upstream is verified against the roots in `upstream_ca_certs` and no others.
  - With `null` the relay opens no upstream TLS connection at all, the `https:` absolute form on port 80 included, and answers as GUEST-46.
  - Add: "The relay SHOULD offer X25519MLKEM768 (0x11EC), with a key share in its first ClientHello."
- **GUEST-46**: add "A relay whose claim gave no upstream roots refuses every upstream TLS connection", and the fail-closed clause.
- **Cases**:
  - New in proxy.go: "the relay's upstream TLS negotiates X25519MLKEM768 with an origin that supports it" (GUEST-43).
  - New: "with `upstream_ca_certs` null, a request inside TLS is answered `502 upstream unreachable` and recorded, the origin sees no TLS handshake on 443, and a request over HTTP is proxied" (GUEST-43, GUEST-46, GUEST-49). This needs `webOpts.noRoots` (web.go:57-80).
  - `relayRun.claim` (helpers.go:99) sends the harness CA.
  - `UpstreamSystemCA` is removed (web.go:77-80).
- **The CHANGELOG and the README row** are updated.

**collector-outputs → v0.2.0-dev.2, collector-inputs → v0.2.0-dev.1, bootstrap-config → v0.2.0-dev.1**

- Each removes `UpstreamSystemCA: &no` (relay_side.go:214, :222 and :93 respectively).
- Each requires conformance v0.3.0-dev.3.
- Each CHANGELOG says "released with the harness at conformance/v0.3.0-dev.3; no requirement changes".

**relay-release-forms → v0.1.0-dev.2**

- FORM-28's container line becomes `relay --mode=container --claim-addr=<a>:<p> --build-if=<name>`.
- FORM-29 requires `--build-if` "in vm and container mode".
- FORM-35's container sentence: "the interface `--build-if` names, holding the relay's one IPv4 address by the time it is claimed, and a route upstream".
- The fixture accepts `--build-if` in container mode (fixturerelay/main.go:159-165).
- m2-relay-appliance's FORM-32/35 amendment then takes dev.3.

**Tags**, after the PR merges, one per push, harness first:

1. conformance/v0.3.0-dev.3
2. relay-claim/v0.2.0-dev.2
3. relay-guest-api/v0.2.0-dev.1
4. collector-outputs/v0.2.0-dev.2
5. collector-inputs/v0.2.0-dev.1
6. bootstrap-config/v0.2.0-dev.1
7. relay-release-forms/v0.1.0-dev.2

Jeff pushes them.

### buildwarden-relay (`feat/m2-relay-core`, after the specs tags)

**relay-core**, with the module layout the builder's:

- **Claim read** (pure): the strict decode of N7, then validation of CLAIM-17 to CLAIM-33 and Decisions 2 and 3. It returns `invalid claim: …` or `claim refused: …`.
- **Claim endpoint**: a state machine over a byte stream. Order: method, then token, then state, then body.
  - It accepts one tunnel and one claim (409 for a second).
  - It enforces 16 MiB and 30 s.
  - The tunnel is the h2 client over the upgraded stream. The bytes already buffered are handed to h2 first. Every request uses authority `collector.tunnel` and scheme `http`.
- **Start**, in CLAIM-44's order:
  1. Everything that can be refused is checked first (400, relay still claimable): the claim, the roots parsed, the environment checked (D6), the mode's checks.
  2. Mode configure: vm addressing through `ModeHooks`.
  3. Every port is bound.
  4. The CA is generated.
  5. `PUT /v1/ledger` is opened and the header written.
  6. The environment records are written and `PUT /v1/environment` sent.
  7. `ready` is sent.
  8. The 200 goes out with the identity (CLAIM-33/34).

  A failure from step 2 on is `500 relay start failed: <why>`. The relay is spent, logs why, and exits 1.
- **Collector client**: one transport trait, with two implementations: the h2 tunnel, or HTTP/1.1 to a direct `collector_url` over the dialer.
  - Chunked uploads with a `Warden-Hash` trailer for captures and for the ledger.
  - Only the statuses the specs name count as success. Nothing is followed on a redirect.
  - Signals have 15 s. An input's response head has 5 minutes, and its body is streamed.
- **Ledger**: one writer task (RELAY-01).
  - It writes the header, then records that chain type, previous signature, open signature, size and hash block.
  - Hashes are blake2b_256, sha256, sha1 and md5. Schemas are the six `$id`s in Go's order.
  - The key is zeroized at finish.
  - A detected stream failure (an early reply, a reset, a write error) sets the fail-closed state.
- **Recorder**: records per path as Go does (bw:relay/relay.go:147-154, 527-777), on `&HeaderBlock`:
  - header metadata omits the standard list and redacts `Authorization`, `Cookie`, `Set-Cookie` and `Proxy-Authorization`, in wire order;
  - `http-open` is `{method, url, protocol}`, where `url` is absolute and inside TLS is `https://<SNI>/…`.
- **Proxy**: one loop per connection on 80 and on 443 after TLS termination.
  - It routes per GUEST-17 and N23 and applies keep-alive per GUEST-47, N17 and N22.
  - The relay's own replies carry `Content-Length`.
  - It holds the completion gate (D18) and the fail-closed gate.
- **Reserved hosts**: `artifacts` and `cwd` (GUEST-19 to GUEST-34), with N12, N21, N25 and N33.
- **Control plane** (8300): `/health`, `/ca.pem`, `/v1/output` (D11) and `/v1/complete` (N21).
- **Interception**:
  - The CA and its empty CRL (GUEST-24).
  - A leaf per SNI, cached for the relay's life: P-256, a 128-bit serial, one DNS or IP SAN, DigitalSignature, serverAuth, the CRL distribution point, and the CA's dates.
  - The chain sent is [leaf, CA].
  - The rustls server refuses a missing SNI (O8). Its ALPN offers only `http/1.1`.
- **Upstream TLS**: a rustls client on graviola, with the claim's roots only. With `null` there is no client config at all.
- **DNS**: GUEST-12 to GUEST-16, with O1. Reserved A answers have TTL 0.
- **Egress**: GUEST-46 as written. With a build link, every address inside it is refused. In container mode nothing is refused (an idea, `relay-refuses-self-dial`, for every mode). A name is refused when any address it resolves to is.
- **DHCP**: a pure reply function plus a serve loop over the datagram trait (GUEST-8 to GUEST-11).
- **Heartbeat**: activity is `/heartbeat` and the start of each proxied request. A beat every 2 s while activity is under 4 s old (GUEST-20).
- **Captures**: N15. Upload failures are logged only: captures are not the ledger.
- **Completion** runs once:
  1. finish the ledger;
  2. end the PUT and await its reply;
  3. send `complete` with `exit_code`, and `error` naming any ledger failure, N19 expiry or N21.

  After completion the relay keeps serving its unrecorded endpoints until it is stopped.

**relay-native**

- Arguments (FORM-28/29) and `WARDEN_CLAIM_TOKEN`, read through a pure parser.
- `RLIMIT_CORE` 0 through rustix.
- A multi-threaded tokio runtime with `net`, `signal` and `time`.
- The claim listener at `--claim-addr`.
- `ModeHooks`:
  - **vm**: find `--build-if` by netlink name at start. At the claim: an address and route dump, the collision check, flush, then add `relay/len` (CLAIM-37), or keep the address already there (CLAIM-38). The DHCP socket on 67 with `SO_BINDTODEVICE` and `SO_BROADCAST`.
  - **container**: at the claim, the one IPv4 address of `--build-if`; none or several gives `400 claim refused: `. A `build_link` is refused (CLAIM-40).
  - **bind**: 53/udp, 53/tcp, 80, 443 and 8300 on the relay's address only (GUEST-2, FORM-36).
- SIGTERM and SIGINT end the relay promptly.
- On other systems the binary compiles: Linux-only dependencies sit under `cfg(target_os = "linux")`, and elsewhere `main` refuses to run.

**OCI image**: `FROM scratch`, holding only `/relay`, the static musl binary, mode 0555, owned 0:0.
- `USER 65532:65532`.
- `ENTRYPOINT ["/relay"]`, with no `CMD`, `EXPOSE`, `ENV` or `VOLUME`.
- OCI labels for source, revision, licenses, title and version. Reproducibility is a nice-to-have, not a requirement: if `SOURCE_DATE_EPOCH` and no `created` label make the image reproducible with minimal configuration, good; nothing fails when it is not.
- linux/amd64 and linux/arm64. It is tagged locally as `buildwarden-relay:conformance` and never pushed.

**Conformance**:
- The five pin modules are rewritten from nothing at the versions above and tidied with `GOWORK=off` (relay:conformance/README.md:29-49).
- `conformance/targets/` gains `relay-vm.toml`, `relay-container.toml` and `relay-oci.toml` (What a user sees).
- xtask:
  - `cargo xtask conformance build` (unprivileged) builds relay-native as a `--locked` release for the host's musl triple and checks that the ELF is static (no PT_INTERP, no DT_NEEDED). It stages the binary at `target/conformance/relay`, builds the image when an oci target exists, and builds the suites.
  - `conformance run` runs them, as root, with no cargo, rustup or `go build` in it.
- Musl targets join rust-toolchain.toml.

**Gate** (`cargo xtask gate`):
- The aarch64 Hermit step sets `CARGO_TARGET_AARCH64_UNKNOWN_HERMIT_RUSTFLAGS="-C target-feature=+aes,+sha2"` in its own environment, since `.cargo/config.toml` holds only the alias (invariants.md:99).
- Debug musl builds of relay-native for both architectures (aarch64 through `rust-lld`).
- The new lint-sources row (Decision 9), with its fixture. invariants.md gains both rows.

**Dependencies**: deny.toml is unchanged. `multiple-versions = "deny"` is kept by lock pins: serde 1.0.228 and futures-util 0.3.33 (ciborium enables serde's derive), and no tokio `macros`. relay-core's tests build their runtime by hand with paused time.

**Parity** (`parity/`, outside `conformance/`, which xtask reads as pin modules):
- `parity/gorelay/go.mod` requires `github.com/buildwarden/buildwarden` at the pseudo-version of a pinned commit (480069a2 to start). From that one pin it builds the Go relay (`tool …/cmd/relay`, `CGO_ENABLED=0`) and reads the schemas from the module cache.
- `parity/driver/go.mod` requires the harness at the pins' version. It runs the scenario (Tests, UC4) against `parity/targets/go-vm.toml` and `rust-vm.toml`.
- check-pins holds the pseudo-version's hash equal to a full commit in pins.toml.
- loop-profile's `triggers.seam` gains `parity/`.

**CI**:
- `conformance` becomes a matrix over ubuntu-24.04 and ubuntu-24.04-arm.
  - Steps: setup-go, the musl target, then the unprivileged build, `docker version`, and `sudo env "PATH=$PATH" target/debug/xtask conformance run`.
  - Timeout 45 minutes. No cache is saved from a root step.
  - If an arm runner has no Docker, the job installs it from apt; it never skips the oci target.
- A new `parity` job on ubuntu-24.04, as root, runs on every PR.
- `ci-ok` needs both.

**Docs**:
- README: "Status" and a new "Running the relay" section.
- A new `docs/running.md` holds "What a user sees" exactly.
- conformance/README.md: the pins table. conformance/targets/README.md.
- SECURITY.md and AGENTS.md: "no relay behaviour yet" becomes present tense.
- CONTRIBUTING.md: the musl targets, the image, and running conformance as root.
- The crate docs of relay-core and relay-native.

### buildwarden-ai-workflow (`feat/m2-relay-core`, after the relay PR)

docs/program/componentization.md:
- The M2 row (:368) becomes two rows: "M2 core (`m2-relay-core`): relay-core and relay-native over the kernel path, vm and container mode, and the OCI image" and "M2 appliance (`m2-relay-appliance`): the qemu appliance and the VM-image launcher".
- The M3 row gains "read `relay-tls-aws-lc-rs` first; switch early if graviola blocks Hermit".
- The M6 row gains "`driver-forwards-upstream-ca`: each driver sends `upstream_ca_certs`, and `upstream_dns` for container".

### Merge order

1. The specs PR merges.
2. Jeff pushes the tags in the order above.
3. The relay PR moves its pins, and merges when `conformance` (both architectures) and `parity` pass.
4. The wf PR merges.

buildwarden's own pins do not move, so the Go relay's CI is unchanged (bw:tools/conformance/*/go.mod; the weekly run uses releases only).

## What a user sees

**Launch** (relay-native, binary `relay`):

```
relay --mode=vm --claim-addr=<address>:<port> --build-if=<name>
relay --mode=container --claim-addr=<address>:<port> --build-if=<name>
WARDEN_CLAIM_TOKEN=<token>
```

- `--claim-addr`:
  - accepts `<IPv4>:<port>` or `[<IPv6>]:<port>`, with a port from 1 to 65535;
  - accepts `0.0.0.0` (the oci `{claim}` is `0.0.0.0:8301`);
  - refuses a host name.
- `--build-if` is a Linux interface name of 1 to 15 bytes, with no `/`, NUL or white space, and not `.` or `..`.
- `WARDEN_CLAIM_TOKEN` must be non-empty, valid UTF-8, and of RFC 6750 b64token characters.
- `--mode=host` and `--fd` are refused (host mode is M3).
- Only the `--name=value` form is accepted. Repeated, positional and unknown arguments are refused. There is no `--help` and no `--version`.
- No other environment variable is read: no `RUST_LOG`, no `*_PROXY`, no `SSL_CERT_*`.

**Launch refusals**, on stderr. Every problem is reported, each on its own line, then the usage block. The exit status is 2, and nothing is served.

```
relay: --mode is missing: give --mode=container or --mode=vm
relay: --mode=<v> is not a mode this binary runs: give container or vm
relay: --mode=host: this binary does not run host mode
relay: --claim-addr is missing: give --claim-addr=<address>:<port>
relay: --claim-addr=<v> is not <address>:<port> with a port from 1 to 65535
relay: --build-if is missing: <mode> mode takes the build link's interface name
relay: --build-if=<v> is not an interface name
relay: --fd is taken in host mode only
relay: -mode is not an argument: write --mode=<value>
relay: --mode is given twice
relay: unknown argument "<arg>"
relay: WARDEN_CLAIM_TOKEN is not set: the launcher gives the claim token in it
relay: WARDEN_CLAIM_TOKEN is empty
relay: WARDEN_CLAIM_TOKEN holds characters a bearer token may not
usage: relay --mode=container --claim-addr=<address>:<port> --build-if=<name>
       relay --mode=vm --claim-addr=<address>:<port> --build-if=<name>
       with the claim token in WARDEN_CLAIM_TOKEN
```

**Exit statuses:**

| Status | When |
|---|---|
| 2 | A launch refusal (FORM-29) |
| 1 | The claim listener cannot bind; vm `--build-if` names no interface at start (`relay: --build-if=<name>: no such interface`); `500 relay start failed: ` (CLAIM-50); a listener that dies |
| 0 | SIGTERM or SIGINT after a completion sent with the ledger finished and acknowledged |
| 1 | SIGTERM or SIGINT otherwise, with the reason logged |

A 400, 401, 405 or 409 leaves the relay running and claimable. After completion the relay serves until it is stopped.

**Log**: stdout carries nothing. stderr carries one event per line: `<RFC 3339 UTC with milliseconds> <INFO|WARN|ERROR> <message>`. There is no level control.

What is logged:
- At start: the version, mode, claim address and build interface.
- Each claim refusal and its reason.
- At the claim:
  - the collector (the tunnel, or the URL's host) and the capture mode;
  - the resolvers ("from the claim");
  - the upstream roots, as a count plus each root's SHA-256 fingerprint and subject, or `upstream TLS off (upstream_ca_certs null)`;
  - the relay's address and build link;
  - the CA's algorithm, dates and fingerprint.
- Per upstream connection: host, address, port, TLS version, group, suite and verification result. Each 502 and its cause.
- Resolver timeouts. Collector failures.
- At completion: the exit code, and whether the ledger and the completion were delivered.

Never logged: either token, `Authorization` or `Cookie` values, or any body.

**Ports**:
- The claim endpoint is TCP at `--claim-addr`, from start until the 200. Only the tunnel stays open after that.
- Build-facing, on the relay's address only: 53/udp, 53/tcp, 80, 443 and 8300.
- In vm mode with a `build_link`: 67/udp on `--build-if`.
- The environment gives the low ports, and `CAP_NET_ADMIN` in vm mode (FORM-36).

**Claim replies the relay words** (the prefixes are the spec's):

```
400 invalid claim: upstream_ca_certs is required: a non-empty list of PEM bundles, or null for no upstream TLS
400 invalid claim: upstream_ca_certs: the list is empty; send null for no upstream TLS
400 invalid claim: upstream_ca_certs[<i>] holds no PEM certificate
400 invalid claim: upstream_ca_certs[<i>]: <parse error>
400 invalid claim: the member "<name>" is null
400 invalid claim: not a tunnel upgrade
400 invalid claim: not received in time
400 claim refused: upstream_dns is absent and the relay has no resolver configuration
400 claim refused: build_link: container mode does not take one
400 claim refused: --build-if=<name> holds no IPv4 address | holds more than one IPv4 address  
```

An `https` `collector_url`: `500 relay start failed: collector_url: https needs roots this relay does not have`.

**Guest replies the relay adds**. Each is text/plain with one line, per GUEST-56:

| Where | Status | Body | When |
|---|---|---|---|
| Proxy | 502 | `upstream unreachable` | HTTPS under `upstream_ca_certs: null` (recorded) |
| Any recordable | 503 | `ledger unavailable` | After a ledger-stream failure, unrecorded |
| Any recordable | 503 | `build complete` | After completion (D18), unrecorded |
| Proxy | 400 | `not proxied: CONNECT and Upgrade` | O4, recorded |
| Proxy, artifacts, control | 431 | `request header too large` | Head over 1 MiB, unrecorded, connection closed |
| 443 | TLS alert | | No SNI, or past the CA's not-after (logged) |

**Completion `error` values** (COLLIN-23):
- `ledger stream failed: <cause>`
- `exit code "<v>" could not be read`
- `the build ran past the relay's CA, valid until <RFC 3339>`

They are joined with `; ` when there are several.

**Target files** (relay `conformance/targets/`):

```toml
# relay-vm.toml
role = "relay"
os = ["linux"]
launcher = "exec"
[exec]
argv = ["../../target/conformance/relay", "--mode=vm", "--claim-addr={claim}", "--build-if={build_if}"]
env = { WARDEN_CLAIM_TOKEN = "{token}" }
[relay]
mode = "vm"
link = "ip"
build_link = { prefix = "10.100.0.0/30", relay = "10.100.0.1", guest = "10.100.0.2" }
no_resolver_config = true
token_required = true

# relay-container.toml: argv --mode=container, --claim-addr={claim}, --build-if={build_if};
#   [relay] mode = "container", link = "ip", address_by_launcher = true, no_resolver_config, token_required
# relay-oci.toml: launcher = "oci", [oci] runtime = "docker", image = "buildwarden-relay:conformance",
#   args as relay-container, the same env and [relay]
```

## Defaults and fallbacks

There is no fallback of any kind for a missing configuration: each one is refused.

| Item | Value | Source |
|---|---|---|
| Upstream roots | Only the claim's. No system or compiled-in roots. `null` means none. | Decision 3 |
| Resolvers | Only `upstream_dns`. Absent is refused. | Decision 2 |
| Upstream scheme | As requested | Decision 4 |
| Launch values | None default (FORM-29) | Decision 1 |
| Claim body | ≤ 16 MiB | CLAIM-52 |
| Claim request time | 30 s for head and body (N9) | Strict |
| Environment payload | ≤ 1 MiB | CLAIM-53 |
| Artifact | ≤ 2 GiB (2,147,483,648 bytes); one more byte gets 413 | GUEST-29, N33 |
| Artifact name | ≤ 255 bytes; empty becomes `unnamed` | GUEST-27, GUEST-28 |
| Console output | 256 MiB per build; the crossing request gets 413 | GUEST-38, D11 |
| Input | Response head within 5 min; body streamed, no relay limit | N14 |
| Signals | 15 s for a reply; no retry | Go kept, COLLIN-33 |
| Upstream resolver | 5 s each, in list order; then SERVFAIL | GUEST-15, GUEST-16 |
| Reserved DNS answers | TTL 0; NOERROR with no answer for other types | GUEST-13, GUEST-14 |
| DHCP | Lease 0xffffffff, stateless, Go's option order, 300-byte pad | GUEST-8 to GUEST-11 |
| Heartbeat | Every 2 s while activity is < 4 s old; none at ≥ 5 s | GUEST-20 |
| CA lifetime | Not-before is the claim − 1 h. Not-after is the claim + 25 h (24 h, GUEST-42's floor, plus a 1 h margin), or the claim + max(24 h, `build_timeout_seconds`) + 1 h when the claim gives one. | N19 |
| Leaves | The CA's dates; cached per SNI for life | N19 |
| CA and leaf key | ECDSA P-256 in one constant; CA CN `BuildWarden Ephemeral CA`, O `BuildWarden`; random 128-bit serials; CRL number 1 with the CA's dates | Decision 6, GUEST-24 |
| TLS versions | 1.2 and 1.3, both sides | — |
| Upstream groups | X25519MLKEM768, X25519, P-256, in that order | Decision 5 |
| ALPN | `http/1.1` only, both sides | Decision 10 |
| Build-facing timeouts | 30 s to read a request head; 10 s for a TLS handshake; no idle or body timeout | O3 |
| Upstream timeouts | 10 s to connect, per address in order; 10 s for a TLS handshake; no response-head or body timeout (long polls) | O3 |
| Upstream reuse | None shared: an upstream connection belongs to one build connection while host and port stay the same | — |
| Header block | ≤ 1 MiB everywhere: 431 from the build; a recorded 502 for an upstream | — |
| Fairness (Go's DRR) | Not built in M2; RELAY-06 is measured at M3 | — |
| Capture name | N15's shape, ≤ 255 bytes | COLLOUT-16 |
| Capture failure | Logged; not fail-closed | — |
| Ledger header | blake2b_256, sha256, sha1 and md5; the six schema `$id`s in Go's order; `environment` left out when there is none | build-ledger v1 |
| Core dumps | `RLIMIT_CORE` 0 | Go kept |
| Entropy | Blocks until seeded | FORM-33 |
| Container address | The one IPv4 address of `--build-if` at the claim | Decision 1 |
| OCI user | 65532:65532, relying on the runtime's unprivileged-port setting | — |

## Security

The item builds the security boundary between an untrusted build and
everything else. The posture holds for these reasons:

- **Build side.**
  - Every request the relay serves or proxies is parsed by one strict HTTP/1.1 reader with bounded heads (1 MiB) and bounded head-read and handshake times.
  - What the build sends is hashed exactly as received, and what it gets back is recorded exactly as sent (Decision 10, N20). So the ledger cannot drift from the bytes (RELAY-02).
  - CONNECT, Upgrade and SNI-less TLS are refused rather than tunnelled.
  - Reserved names cannot leak upstream under another spelling (N23).
- **Interception CA.**
  - The CA is per build: P-256, generated after the claim from a seeded OS RNG, with its key held in memory only.
  - Leaves never outlive the CA (N19).
  - The ledger key is zeroized at finish, and core dumps are off.
- **Upstream trust.**
  - The relay trusts only roots its operator sent. There is no system or compiled-in store, and no environment variable can widen it.
  - `null` turns upstream TLS off and opens no connection at all.
  - Hybrid X25519MLKEM768 is offered first, protecting recorded fetches against later quantum decryption.
- **Collector side.**
  - The tunnel is one h2 connection for life (N6).
  - No redirect is followed (N13).
  - Collector names are bounded (N15).
  - A ledger stream that fails stops everything recordable (fail closed). That turns "the build goes on unrecorded" into a visible failure.
  - N24's fail-open on `bootstrap` stays, named, and is owned by `collector-failure-fails-open`. The fail-closed path does not widen it, because it answers 503, never 404.
- **Claim endpoint.**
  - The token is mandatory (FORM-29) and compared in constant time.
  - The claim is read strictly (N7) with size and time bounds.
  - Every refusal happens before any interface or port changes (N11).
- **Process.**
  - relay crates keep `forbid(unsafe_code)`, read no file, spawn nothing, and take no configuration beyond seam 8.
  - The OCI image is `FROM scratch`, one file, non-root.
  - The supply chain stays pure Rust under the unchanged deny.toml.
- **Scope note.** Container mode refuses no egress address (GUEST-46 as written). What the container reaches is the driver's.

## Tests

**UC1: the pinned suites pass as exec vm, exec container and oci, on amd64 and arm64.**
- CI's `conformance` matrix runs 3 targets × 5 suites on ubuntu-24.04 and ubuntu-24.04-arm, as root. Each `bw-conformance-*` exits 0.
- Before the matrix:
  - the static-ELF check;
  - an xtask smoke test that runs the built binary through each FORM-29 refusal (missing, empty or malformed values, an argument of the other mode, no token) and checks exit 2 before anything listens. relay crates cannot spawn processes, and the relay-release-forms launch cases need host mode.
- relay-native unit tests: the argument parser, and the container address choice as a pure function with 0, 1 and 2 addresses.
- buildwarden's run 48621969718 is the baseline. The expected not-applicable counts are vm 3 and 6, container 6 and 11 for relay-claim and relay-guest-api, plus the new declarations' cases.

**UC2: HTTP, HTTPS with hybrid key exchange, names, lease, every byte recorded and signed.**
- relay-guest-api:
  - proxy.go:48, 122, 143, 188, 218, 241, 322, 381, 420 and 465;
  - dns.go:58-295;
  - lease.go:291, 317, 375.
- relay-claim: modes.go:249 and ordering.go:202. The harness verifier knows only ed25519-sha512 (specs:conformance/ledger/ledger.go:20-24).
- The new GUEST-43 case asserts `Exchange.Group == X25519MLKEM768`.
- relay-core in-memory tests:
  - a rustls upstream asserts `negotiated_key_exchange_group()`;
  - the signer refuses an unknown scheme;
  - records verify;
  - hash blocks match known vectors for all four algorithms;
  - a known CBOR header is produced;
  - DNS order and the 5 s failover under paused time, plus SERVFAIL and the TC retry (O1);
  - DHCP DISCOVER→OFFER and REQUEST→ACK, with malformed messages ignored;
  - the heartbeat at 2 s and 4 s.

**UC3: refusals and `null`.**
- relay-claim: the new `upstreamRootsInvalid`, the `null` variant of `upstreamRoots`, and `noResolverConfig`.
- relay-guest-api: the null-roots case, which proves that no handshake reached 443.
- Unit tests:
  - the strict claim read (N7): duplicate, unknown and wrong-case members, trailing data, `null` elsewhere;
  - each `upstream_ca_certs` refusal;
  - D5, D7 and D8;
  - fail-closed: after a reset of the ledger stream, a proxied request, an input and an artifact each get 503 `ledger unavailable`, and `complete.error` names the failure;
  - N12, N14 (no cut), N15, N19 (dates, and refusal past not-after under a fake clock), N21 (the grammar table), N25, N33 (by Content-Length, and by streaming against an injected small limit with the constant asserted), D11, D18, O4, O8 and O9;
  - `HeaderBlock`: captured bytes equal hashed bytes, for requests, responses and the relay's 502.
  - trailers (O6): a chunked response and a chunked request with trailers; the trailer block reaches the other side unchanged and is recorded as a header checkpoint before the close.
- In specs, `make check` runs every case under the in-process configurations, `container-without-resolver-config` included.

**UC4: schema validity and the differential against Go.** CI's `parity` job runs on ubuntu-24.04 as root. It drives one vm-mode claim into each relay: capture_mode `all`, the harness resolver, `upstream_ca_certs` holding the harness CA, and a typed environment. It then scripts these exchanges, some concurrently:
1. an HTTP GET, small;
2. an HTTP GET of 5 MiB;
3. a chunked response, and a gzip one the build asked for;
4. an HTTPS GET with custom headers, `Authorization` and a cookie;
5. an HTTP POST and an HTTPS PUT;
6. HEAD, 204 and 304;
7. an HTTP/1.0 request, and two requests on one kept-alive connection;
8. an unreachable upstream, and an unverifiable one;
9. `/build-script` and `/bootstrap`;
10. a `cwd` file, a listing, and a missing path;
11. a named and an unnamed artifact;
12. `/exit` 0.

- **Schema check**, on both ledgers:
  - each record's CBOR metadata that the relay writes is decoded, round-tripped to JSON, and validated with santhosh-tekuri/jsonschema v6 against the schema its header index names (index, then `$id`, then file);
  - the environment record's metadata is the claimant's: it is checked only to name a schema, never validated, since its type may come from outside buildwarden-specs;
  - `format` is asserted;
  - a value JSON cannot represent fails;
  - the header is checked against build-ledger v1's table;
  - a Go failure is reported as a Go defect.
- **Compared**:
  - the header's version, scheme, hashes, and schemas by `$id` through the index;
  - the multiset of channels, keyed by kind plus `http-open`'s method, url and protocol, or by artifact name;
  - per channel, which parts exist, and that each opened channel is closed;
  - each direction's whole-body digest, after checking every record's hash block against its chunk for all four algorithms;
  - the `http-body` status;
  - `http-headers` metadata as a multiset of (lower-case name, value), without `Connection`;
  - header blocks parsed into field multisets;
  - the environment payload digest and its metadata;
  - artifact digests and metadata;
  - the completion's exit code.
- **Not compared, and why**:
  - keys, signatures, `ledger_public_key`, the CA and the leaves: random, and the algorithm differs on purpose;
  - times and heartbeats;
  - record order across channels, and chain positions: concurrency;
  - the number and size of checkpoints: chunking;
  - CBOR bytes: values are compared instead;
  - raw header-block bytes, and the 502's header fields: Go re-serialises them (N20, O10);
  - capture names (N15);
  - DNS, DHCP, `/ca.pem`, `/ca.crl` and listings, which neither relay records;
  - the TLS group;
  - the header's `environment: null` (H1);
  - every divergence row, each proved by a Rust test instead.

**Gate and CI:**
- `cargo xtask gate` covers lints, the bans, deny with the new dependencies, the unit and in-memory tests, the Hermit builds (aarch64 with `+aes,+sha2`), the debug musl builds, and the new lint-sources row.
- In specs, `make check` and `make check-release PROGRAM=1`.
- In wf, `make test` and `make lint`.

**Native hosts**: the item names none, so it has no native cases.
