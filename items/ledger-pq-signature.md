# Post-quantum ledger signing

## What and why

Saved for scoping on Jeff's word, 2026-12-10, while scoping `m2-relay-core`.
The ledger is evidence meant to last years, so the threat is future forgery:
NIST IR 8547 (final 2026-10-27, secondary sources) deprecates Ed25519 after
2030 and disallows it after 2035; CNSA 2.0 wants PQ software signing by 2030.
M2 keeps signing `ed25519-sha512`, through a signer that dispatches on the
scheme name, so this item adds a scheme rather than rewriting the signer.

Findings of the post-quantum survey (2026-12-10), for its scoping:

- Ledger v1 names its scheme in the header (NUL-terminated string), declares
  one uint16 signature size and a uint16 key length (build-ledger/v1.md:62-66),
  signs SHA-512 of the input "for all schemes" (286-289), and says new schemes
  need no format change (503, informative). A PQ scheme is a v1 addition.
- Every reader assumes Ed25519: the Go kit's ledger.go (258, 283, 327 ignore
  the scheme); `warden inspect` panics on a non-Ed25519 key
  (inspect_impl.go:462-465, reproduced); the driver suite
  (conformance/driver/lifecycle.go:796-807) and the specs harness
  (conformance/ledger/ledger.go:55, 186-199, 334-339). CLAIM-33 fixes
  `ledger_public_key` at 64 hex digits, so the PQ key needs a new claim member
  (additive under CLAIM-34). Go readers need Go 1.27 (crypto/mldsa).
- Two shapes:
  - composite `ml-dsa-65+ed25519-sha512` per record: every record
    quantum-resistant, hedges the unaudited ml-dsa crate, matches BSI/ANSSI's
    hybrid preference; a GET record grows from ~1,044 B to ~37,443 B;
  - seal records beside Ed25519: an ML-DSA signature over the chain head,
    ~3.3 KB per seal, old readers still verify; the tail after the last seal
    is classical only, a final seal must be guaranteed (an additive
    collector-outputs change), and new record types are not safe for old
    readers (conformance ledger.go:383).
  The scheme row must say pure ML-DSA over SHA-512(input), the context string
  and the key encoding.
- PQ signatures protect only with an out-of-band pin of the PQ key. The
  harness pins (ledger.go:202-210); the Go kit does not (driver/session.go:166
  writes only the CA; the collector only logs the key). A pin on the Ed25519
  half of a composite gives no PQ protection.
- Pure Rust: ml-dsa 0.1.3, slh-dsa 0.2.0 and ed25519-dalek 3.0.0 pass the
  relay's deny.toml and build for musl and both Hermit targets; fips204 fails
  multiple-versions. RustCrypto's crates say they have never been
  independently audited.

## Decided by Jeff

- 2026-12-10 (scoping `m2-relay-core`): the composite approach, a signature
  per record with ML-DSA-65 and Ed25519. Once it is available, it is the
  relay's default scheme whenever the claim does not name one.
