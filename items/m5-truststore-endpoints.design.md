# m5-truststore-endpoints: design

## Decisions

1. **The brief's approach.** The relay serves its CA in the formats in common
   use, as a `/ca.<format>` family on `artifacts`: `GET /ca.jks` and
   `GET /ca.p12` now, beside `/ca.pem`. They are specified first in
   buildwarden-specs, `relay-guest-api/v1.md` edited in place (v0.x), then
   served by relay-core. Neither is recorded. No executor, Go relay, driver or
   ledger change; no native host.
2. **New requirement IDs go after the last one** (GUEST-57 on), placed in
   "The reserved host `artifacts`" beside GUEST-23 and GUEST-24. Existing IDs
   are never renumbered, so cases and divergences that cite them stand.
3. **One requirement states the family**: every `/ca.<format>` the relay
   serves holds the authority's certificate (GUEST-48) alone, the same
   certificate as `/ca.pem`, derived only from it, the same bytes on every
   request and for the same certificate. Then one requirement per format
   gives its exact layout. A later format is one more requirement of that
   kind.
4. **JKS (`/ca.jks`)**, `Content-Type: application/x-java-keystore`: exactly
   INIT-27's keystore today. JKS version 2, one trusted-certificate entry,
   alias `warden`, type `X.509`, the certificate's `NotBefore` in milliseconds
   as its creation time, and the integrity digest under the password
   `changeit`. The executor and the relay then produce identical bytes for
   the same CA, so M6's switch from generating to fetching changes nothing
   the build sees.
5. **PKCS12 (`/ca.p12`)**, `Content-Type: application/x-pkcs12`: a PFX
   (RFC 7292) holding one unencrypted `certBag`, the X.509 certificate, with
   `friendlyName` `warden` and Oracle's trusted-key-usage attribute
   (`2.16.840.1.113894.746875.1.1` = `anyExtendedKeyUsage`), so that `keytool`
   and the JDK see a trusted-certificate entry, not a bare certificate.
   It carries a MAC under the password `changeit`: HMAC-SHA256, with the key
   derived by RFC 7292 Appendix B, 10000 iterations and a salt taken from the
   certificate (the first 20 bytes of the SHA-256 of its DER), so the bytes
   are deterministic. This reads in the JDK from 8u301 and 11.0.12, OpenSSL
   1.1 and later, and .NET.
6. **Not recorded.** GUEST-50 extends from `/ca.pem` and `/ca.crl` to every
   `/ca.<format>`: they are the relay's own trust material.
7. **No name is reserved: the method tells them apart.** Artifacts are only
   uploaded (`POST`), and a `GET` to a path that is not fixed is a `404`
   (GUEST-32), so `GET /ca.<format>` takes nothing from uploads. The new paths
   are served for `GET` alone; a `POST` to `/ca.jks` or `/ca.p12` is an
   upload like any other name. GUEST-30's list of names that cannot be
   artifacts does not grow, and GUEST-32 says a `GET` to a served
   `/ca.<format>` is that path's request. The existing fixed paths keep their
   reservation; this item does not change them. (Jeff, 2026-12-20)
8. **`artifacts` only.** The control plane (GUEST-37) is unchanged. A
   `/ca.jks` on it is a `404` under GUEST-40.
9. **Versioning.** The "Versioning" paragraph stops promising that the
   version query comes with the truststores. It says that the first item
   whose executor fetches them decides how the build environment learns what
   the relay serves. `not-machine-checked.txt`'s S2 lines are
   `executor-initialize-conformance`'s to repoint, so they are left as they
   are.
10. **Hand-written in relay-core**, on its `tls/der.rs` and its existing
    `sha1` and `sha2`, with HMAC written by hand or through RustCrypto's
    `hmac` at the version the digest crates already pin. No new C and nothing
    outside `deny.toml`'s rules. Both keystores are built once, at the claim,
    when the authority is, and kept as bytes in `Guest` beside `ca_pem` and
    `ca_crl`.

## How it works

**buildwarden-specs** (merges first). `relay-guest-api/v1.md`:
- the `artifacts` table gains the two rows;
- GUEST-57 (the family), GUEST-58 (JKS) and GUEST-59 (PKCS12) are added;
- GUEST-31, GUEST-32 and GUEST-50 name the new paths, `GET` only; GUEST-30's list is unchanged;
- the Versioning paragraph changes as Decision 9 says;
- `CHANGELOG.md` gets an entry.

The suite gains cases in `artifacts.go`:
- each path answers `200` with its content type;
- each parses to exactly the claim reply's `ca_cert`, under alias `warden`;
- two `GET`s give the same bytes;
- the ledger holds no record of either;
- a `POST` to either is stored as an artifact of that name, and the `GET` still answers the keystore.

Parsing a keystore in the suite is the builder's choice: a small reader in
the suite, or a Go library that reads trusted-certificate entries and
SHA-256 MACs.

**buildwarden-relay** (after the specs PR merges, and after merging its
trunk in once `m3-relay-host-mode` ships):
- a `truststore` module in relay-core: `jks(cert_der, not_before_ms) -> Vec<u8>`
  and `pkcs12(cert_der) -> Vec<u8>`;
- the claim builds both beside `ca_pem`;
- `reserved.rs` serves `GET /ca.jks` and `GET /ca.p12` like `/ca.pem`,
  unrecorded, and leaves a `POST` to them to the artifact path;
- the pin of the relay-guest-api suite moves to buildwarden-specs#20's head
  as a second interim commit beside `3619a2c` (xtask's `INTERIM` becomes a
  list, with its test), and the relay passes the guest suite against it in
  CI during review; the tags replace it later (q1, Jeff, 2026-12-20).

## What a user sees

From inside a build:
- `GET http://artifacts/ca.jks`: `200`, `application/x-java-keystore`, the
  JKS of Decision 4;
- `GET http://artifacts/ca.p12`: `200`, `application/x-pkcs12`, the PKCS12
  of Decision 5.

Both are also served by interception on port 443. Uploads are unchanged: an
artifact may still be named `ca.jks` or `ca.p12`. Nothing else changes: no
flag, configuration, exit code or log line.

## Defaults and fallbacks

- Password `changeit` for both formats: the JDK's own default, and the value
  INIT-27 and the baseline's `MAVEN_OPTS`/`GRADLE_OPTS` already use. It is
  public: the stores hold no key.
- No fallback: a relay that does not serve a format answers `404`, as for
  any unknown fixed path. What a consumer does then is its own item's
  decision (Decision 9).

## Security

The boundary is environment to relay. The posture is unchanged (Decision 20
of the program design):
- the new paths serve public data derived only from the CA certificate that
  `/ca.pem` already serves unauthenticated;
- they hold no key, and their password is a fixed public value;
- they are unrecorded, like `ca.pem`, because they are not inputs that can
  change what a build produces.

The writers parse nothing from the build. They take the relay's own
certificate DER and emit bytes, so the build has no input to them.

## Tests

- **Specs suite** (use cases 1 and 2): the cases above, run against the Rust
  relay. The Go relay fails them, and that is expected, since it never
  serves them (Decision 9 of the note). The suite records this as a known
  divergence of the Go relay.
- **relay-core unit tests**: the JKS bytes for a fixed certificate equal the
  executor's `writeJKS` output for the same certificate (a vector copied from
  `jks_test.go`'s certificate); the PKCS12 parses, its MAC verifies under
  `changeit`, and the same certificate gives the same bytes.
- **keytool integration tests** in relay CI (ubuntu, a JDK installed in the
  job):
  - `keytool -list -keystore ca.jks -storepass changeit` and the same with
    `-storetype PKCS12` for `ca.p12` each show one `trustedCertEntry`,
    `warden`, whose SHA-256 fingerprint is the certificate's;
  - `openssl pkcs12 -in ca.p12 -passin pass:changeit -nokeys` gives the
    certificate.

  These tests are skipped with a message, not passed, where no JDK is found
  locally, and they are required in CI.
- **Use case 3** (the executor fetching) is M6's to test.
- **No native host.**
