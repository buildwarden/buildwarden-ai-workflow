# Windows curl 8.8.0 fails on ECDSA-signed certificates with --write-out

## What and why

Windows' curl 8.8.0 with `--write-out` fails with error 43 on a certificate signed with ECDSA,
which is how the Rust relay's authority signs every site's. The authority now has an RSA 2048 key,
as the Go relay's does, and the site certificates keep ECDSA P-256 keys, so handshakes are
unchanged. The check with curl 8.8.0 itself is hyperv-relay-vm's, on windows-hyperv.

## What was seen

- Through the Rust relay, the build image's curl 8.8.0 (Schannel) fails at once with error 43 on
  any HTTPS URL when `--write-out` is used (evidence/minimal-vm-hyperv/windows-hyperv-a597e4e0d6f8.md).
- It is curl's bug, not the relay's certificates. Checked on windows-desktop, 2026-12-25, with no
  relay in the path, the image's curl 8.8.0 and `-w x`: error 43 on example.com, github.com and
  www.cloudflare.com, whose certificates are signed with ECDSA (Cloudflare's with SHA-384 only);
  it works on www.google.com and www.microsoft.com, signed with RSA. Without `-w` all five work,
  and curl 8.23.0 works on all five with it.
- Cause, in curl's source (`lib/vtls/x509asn1.c`): with `-w`, curl reads the chain with a parser
  of its own. In 8.8.0 a signature algorithm missing from its table is a fatal error, and the
  ECDSA ones with SHA-2 are missing. 8.7.1 did not fail on an unknown one; 8.9.0 has the names.
- The Go relay's CA is RSA, so such a build works today and stops working when the hyperv driver
  moves to the Rust relay, whose CA is ECDSA.

## Decided by Jeff

- 2026-12-25 (card): "Relay signs with an RSA key again", from the brief at
  https://claude.ai/artifact/9SWkcDfNHh3KNS8Zg4RDtx. It changes, for the authority alone, his
  choice of ECDSA P-256 for the authority and its leaves (m2-relay-core).
- Design review, 2026-12-25 (card): "Approve" (security, surface).

## For the designer

- `crates/relay-core/src/tls.rs` has the key, `KEY_ALGORITHM`, the curve and `SIGNATURE`; one
  `Key` serves the authority and the leaves today, and the key identifier assumes a P-256 point.
  The start log's `CA: ECDSA P-256` line and its test change. relay-simplify moves this crate.
- m2-relay-core's Decision 6 ruled RSA out for RUSTSEC-2023-0071. That advisory is about the
  `rsa` crate, which this does not bring.
- graviola 0.4.6 on a cloud machine (Xeon 2.1 GHz), 200 keys of 2048 bits: median 35 ms, p95
  110 ms, worst 156 ms. An RSA signature took 0.6 ms, once per site name; P-256 took 0.02 ms.
- graviola's README: RSA key generation "is currently not side-channel safe. Avoid doing it in
  untrusted multi-tenant or physical environments". The key lasts one build. The design's
  Security part says what that means, container mode on a shared host included.
- relay-guest-api fixes no algorithm (GUEST-42, GUEST-48), so no specification changes.

## Decided without Jeff

- The authority signs with `sha256WithRSAEncryption` (PKCS #1 v1.5, NULL parameters), not PSS:
  what Go's x509 made for the Go relay's CA, the combination that passed curl 8.8.0.
- The key identifier is computed from the SPKI's bit string, as RFC 5280's method 1 says for any
  key; the P-256-only slice goes.
- The start log's line reads `CA: RSA 2048, leaves ECDSA P-256, valid ... to ..., SHA-256 ...`,
  and `docs/running.md` names both algorithms, so the log says what the build is served.
- The key is made at the claim as today, not ahead of it: 35 ms median, 156 ms worst, once a
  build, is not worth a second path.
- The handshake's scheme is tested by asking the leaf's key to choose among RSA and P-256
  schemes, the call rustls makes in a handshake, not by recording one.
- `parity/driver/compare.go`'s comment still says the two relays' CA algorithms differ. It is on a
  seam path and nothing it compares changes, so it is left and filed as relay-parity-ca-comment.
