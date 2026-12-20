# M5: truststore endpoints (absorbs S2)

## What and why

The relay serves its per-build CA only as PEM, so whatever needs another format
converts it: today the executor writes `certs.jks`. M5 has the relay serve its CA
in the formats in common use, JKS and PKCS12 now, as a `/ca.<format>` family on
`artifacts`, specified first in buildwarden-specs (relay-guest-api v1, in place)
and then served by relay-core, unrecorded, with `keytool` integration tests. The
componentization program's S2 phase is folded in here (2026-12-03).

## Decided by Jeff

- 2026-12-03: S2 is folded into M5 (option i). One item: a buildwarden-specs entry first
  (the truststore endpoints, JKS and PKCS12, and the relay guest API's first version),
  then the relay entry implementing them in relay-core. The s2-truststore-endpoints idea
  is dropped.
- 2026-12-03: the truststore is not recorded in the ledger: it is ephemeral on purpose,
  derived from the per-build CA, so GUEST-50's exemption for `/ca.pem` and `/ca.crl`
  extends to it, and the umbrella's "Gains" line saying it is recorded goes.
- 2026-12-03: the Go relay never serves it. relay-core carries integration tests of its
  output against `keytool` (and the PKCS12 equivalent), as the executor's
  `TestWriteJKSMatchesKeytool` does today, with a JDK in CI on the same OSes.
- 2026-12-03: the executor stops writing `certs.jks` (`cmd/warden-io/jks.go` goes) when
  the Go relay is retired, the last step of M6: only then does every driver run a relay
  that serves it.
- 2026-12-03, a program-wide principle: a change to the component model may ride the
  refactor without a parity step in the Go code, provided its design shows plainly that
  it does not meaningfully alter a security boundary. Here: the truststore is public
  data derived only from the CA certificate the relay already serves, and unrecorded
  like it.
- 2026-12-20 (scoping): the point is that the CA certificate is available in the
  common formats in use, so neither the executor nor native build tools convert it;
  new formats are added as they become standard practice. Paths `/ca.jks` and
  `/ca.p12` on `artifacts` only; added to relay-guest-api v1 in place (v0.x), no
  v2.md and no version query (the first consumer's item decides that); no executor
  change in M5; no native host.
- 2026-12-20: no wait on `m3-relay-host-mode`: it is separate from host mode, so it
  may start now and merge the trunk in once host mode ships.
- 2026-12-20 (design): PKCS12 under `changeit` with an HMAC-SHA256 MAC, salted from
  the certificate; JKS identical to INIT-27's.
- 2026-12-20 (design): reserve no names. The method tells the truststores from
  artifacts (uploads are `POST`, the formats `GET`), so `ca.jks` and `ca.p12` stay
  valid artifact names; the existing fixed paths are left as they are.

## Decided without Jeff

- Requirement IDs are GUEST-58 to GUEST-60, not 57 to 59 as the design's
  trigger line says: GUEST-57 was taken by `relay-control-plane-build-link`
  before this build, and Decision 2 puts new IDs after the last one.
- The Go relay's missing truststores are a Known divergence G1 in
  relay-guest-api v1.md (D and N numbers belong to the seam-specs design);
  G1 is that document's own number.
- The harness gains `conformance/truststore`, the writer its relay serves the
  stores with; the suite reads each store with its own reader (digest, MAC,
  alias, attributes) and holds the bytes to that writer, since GUEST-59 and
  GUEST-60 fix every byte. The writer's test has keytool and OpenSSL read
  both where they run.
- GUEST-46's list of endpoints that go on after a ledger failure names the
  truststores, since they are unrecorded like `/ca.pem`.
- relay-core writes HMAC-SHA256 and the RFC 7292 key derivation by hand: no
  new crate. Its tests hold both stores byte for byte to vectors from the
  executor's `writeJKS` and the harness writer.
- The keytool and OpenSSL test is in `xtask/tests/truststore.rs`, with
  relay-core as xtask's dev-dependency: relay code may not spawn a process,
  and xtask may. It is required on CI's ubuntu-24.04 test job
  (`RELAY_REQUIRE_TRUSTSTORE_TOOLS=1`), with that runner image's JDK and
  OpenSSL; nothing is installed, so `pins.toml` gains no tool.
- q1 asked to pin relay-guest-api at buildwarden-specs#20's head; every
  conformance pin and `parity/driver` moved there with it, since `check-pins`
  holds them all to one harness, and the four other specifications are the
  same at `3619a2c` and `b5e12a1`. A module's pseudo-versions must all name
  one of the interim commits.

## Merge order

1. buildwarden/buildwarden-specs#20.
2. buildwarden/buildwarden-relay#14, its pins at buildwarden-specs#20's head
   (`b5e12a1`, an interim commit, q1) until the specifications' tags are made.

## From the old loop's observations (2026-12-09)

The fold of S2 into M5 did not carry S2's executor half: observations N1, N3, N4 and N28 to
N30, the divergences D12 to D14 and the executor-initialize suite (a11). They are
`executor-initialize-conformance`, at the end of M6 (Jeff, 2026-12-09); N2, the executor's proxy
transport, is `proxy-bypasses-relay`, after the program. buildwarden-specs
`executor-initialize/not-machine-checked.txt` still names S2's item, and
`executor-initialize-conformance` repoints it.
