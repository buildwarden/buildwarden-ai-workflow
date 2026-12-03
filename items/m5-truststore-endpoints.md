# M5: truststore endpoints (absorbs S2)

## What and why

Saved for scoping (2026-12-03). The componentization program's S2 phase is folded in
here: Java truststore generation moves from the executor into the relay as part of the
Rust rewrite, not as a separate change to the Go relay.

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
