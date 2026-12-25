# relay-ecdsa-ca-windows-curl: design

One PR, in `buildwarden/buildwarden-relay`, on `program/componentization`.
hyperv-relay-vm is after it and carries the Windows check.

## Decisions

1. **The authority's key is RSA 2048, made with graviola; each leaf keeps
   its own ECDSA P-256 key** (the brief's approach). curl 8.8.0's parser
   knows the RSA signature algorithms, and the Go relay, with this
   combination, passed with it on windows-hyperv.
2. **Everything the authority signs (its own certificate, its CRL, every
   leaf) is signed `sha256WithRSAEncryption`, RSASSA-PKCS1-v1_5 with
   SHA-256**, and its `AlgorithmIdentifier` carries an explicit NULL
   parameter (RFC 4055, 5); the leaves' SPKI stays `id-ecPublicKey` with
   `prime256v1`. This is what Go's `x509` makes for the Go relay's RSA CA, the
   case that passed; PSS is not in every old parser's table.
3. **The algorithms are still chosen in `tls.rs` alone**, as two named
   choices, the authority's and the leaves', where `KEY_ALGORITHM` stands
   today; the start log and the tests read them from there, not from a
   literal of their own. One place to change, as m2-relay-core's Decision 6
   wanted.
4. **The authority's key identifier stays RFC 5280's method 1**: SHA-1 of
   the `subjectPublicKey` BIT STRING's value (for RSA, the DER
   `RSAPublicKey`), the same bytes in its subjectKeyIdentifier, in each
   leaf's and in the CRL's authorityKeyIdentifier. The present code takes the
   last 65 bytes of a P-256 SPKI, which is wrong for any other key.
5. **The key is made at the claim, once per relay, as today**, inside
   `Authority::new`; nothing caches or pre-makes it. graviola measured a
   median of 35 ms and a worst of 156 ms on a cloud machine, once per build;
   an RSA signature costs 0.6 ms, once per server name, since leaves are
   kept. A failure to make or encode it is the existing error of
   `Authority::new`, with its own words ("generating the CA's key: ...").
6. **No new dependency.** graviola, already admitted, supplies the RSA key,
   its encodings and the signature; rustls-graviola already verifies
   `RSA_PKCS1_SHA256`, so the relay's own tests verify the chain with the
   relay's provider. The `rsa` crate (RUSTSEC-2023-0071), which Decision 6
   of m2-relay-core ruled out, does not come in; `deny.toml` is unchanged.
7. **Nothing in the guest API or any specification changes**:
   relay-guest-api fixes no algorithm (GUEST-42, GUEST-48). `/ca.pem`, the
   claim reply's `ca_cert`, `/ca.crl` and the leaves' contents other than
   their signature keep their shape.

## How it works

At the claim, `Authority::new` makes an RSA 2048 key, encodes its SPKI,
computes the key identifier from the SPKI's bit string, and signs its
self-signed certificate and its empty CRL with it, both naming
`sha256WithRSAEncryption`. For each new server name, `leaf` makes a P-256 key
as now, builds the TBS certificate naming `sha256WithRSAEncryption`, signs
it with the authority's RSA key, and hands rustls the chain (leaf, then
authority) with the leaf's P-256 key, so each handshake signs with ECDSA as
today. The comments that cite Decision 6 (`tls.rs`, `Cargo.toml`) say which
key is which and cite this item.

## What a user sees

- The start log's CA line, at the claim, becomes exactly:
  `CA: RSA 2048, leaves ECDSA P-256, valid <RFC 3339> to <RFC 3339>, SHA-256 <hex>`
  (was `CA: ECDSA P-256, valid ...`).
- `docs/running.md`, "What is logged", names the algorithms: "the CA's
  algorithm (RSA 2048; its leaves' keys are ECDSA P-256), dates and
  fingerprint".
- The certificate at `/ca.pem` and in `ca_cert` has an RSA public key, and
  the certificates the build is served on 443 are RSA-signed. A build on
  Windows running `curl --write-out` over HTTPS, `C:\Windows\System32\curl.exe`
  8.8.0 included, gets its download instead of error 43.
- No flag, configuration key or exit code changes.

## Defaults and fallbacks

None. The algorithm is fixed, with no setting and no fallback to ECDSA.

## Security

It touches the build's TLS interception: the authority the build trusts for
every HTTPS name.

- **Strength.** RSA 2048 with SHA-256 for a key that lives one build (its
  validity is the claim's dates, at most the build's timeout plus margins),
  the Go relay's posture and above every current floor. The leaves' P-256
  keys, and every handshake signature, are unchanged.
- **Key generation is not side-channel safe in graviola** (its README). The
  key is made once, at the claim, before the relay serves the build any
  connection. Whoever can time the relay's process at that moment is the
  exposure: the build itself where it already runs beside the relay, or
  another build or process on the same host, container mode on a
  shared host the plainest case, since there the relay shares a kernel and
  CPU with others. One trace of one key generation is what it gets. A
  recovered key forges certificates that only this one build trusts, for
  traffic that only passes through this relay, the build's only path: the
  build gains nothing by it, since it chooses what it trusts and the ledger
  records what the relay received, not what the build believes; a
  co-tenant would also have to sit on that path to use it.
  The relay's other secrets (the claim token, the ledger key) are not made
  with this code. The operator who runs untrusted co-tenants on the relay's
  host already accepts that they share its CPU; `SECURITY.md` is unchanged.
  RSA signing in graviola is not covered by that caveat.
- **No new dependency**, none from the `rsa` crate's advisory; graviola is
  already pinned and admitted.

## Tests

In `crates/relay-core`, run by `cargo xtask gate`:

- The authority's certificate has an `rsaEncryption` SPKI with a 2048-bit
  modulus, and its certificate, its CRL and a leaf each name
  `sha256WithRSAEncryption` with NULL parameters; a leaf's SPKI is P-256.
- Its subjectKeyIdentifier equals SHA-1 of its `RSAPublicKey`, and equals the
  authorityKeyIdentifier of a leaf and of the CRL.
- The existing tests hold unchanged in intent, against the new chain: a
  client trusting the authority completes a handshake and gets the leaf and
  the authority; a leaf for a name or an address verifies with the CRL under
  the relay's provider and fails for another name; the refusals (no SNI,
  past not-after) and the hybrid group test. The handshake's signature
  scheme is `ECDSA_NISTP256_SHA256`, so connections still sign with P-256.
- The start log test expects `Info CA: RSA 2048, leaves ECDSA P-256, valid `.

Native: this item names no host. The Windows check, curl 8.8.0 with
`--write-out` over HTTPS, at `C:\Windows\System32\curl.exe`, is
hyperv-relay-vm's on windows-hyperv, which is after this item.
