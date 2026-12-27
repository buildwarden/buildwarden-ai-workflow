# relay-post-quantum-certificates: design

Approved by Jeff, 2026-12-27; written against `program/componentization` (specs, relay `1f8432f`,
buildwarden). The item is held until the program lands: on resume, check it against the code
as it is then, before it is marked.

"The authority" below is the relay's certificate authority of GUEST-48.

## Decisions

1. **The relay makes two authorities at its claim and answers each client with the kind it
   accepts.** One is classical (RSA 2048, P-256 leaves, as today), one post-quantum
   (ML-DSA-65 for both). It is the brief's approach.
2. **A client gets the post-quantum chain only when the handshake is TLS 1.3 and its
   `signature_algorithms` holds `mldsa65`.** Anything else gets the classical chain. ML-DSA has
   no TLS 1.2 cipher suite: a trial that picked by signature scheme alone failed a client that
   offers ML-DSA but speaks only TLS 1.2 ("no cipher suites in common").
3. **Both are on by default; the claim can turn the post-quantum one off.** A new optional
   field, `post_quantum_ca`, a boolean, absent meaning true. With `false` the relay makes,
   serves and presents the classical authority alone, exactly as today.
4. **The existing places carry both certificates, classical first.** The claim reply's
   `ca_cert` and `/ca.pem` become a PEM bundle of one or two certificates, with the same bytes
   in both places. No new path is needed, and a reader that takes only the first certificate
   gets the one every client supports.
5. **Everything that installs an authority installs every one it was given, one certificate to
   a file wherever a tool reads the file as a certificate.** `openssl rehash`, which Debian's
   `update-ca-certificates` runs, skips a file that holds two, so a build tool that looks
   certificates up by hash would find neither (checked with OpenSSL 3.0.13). `certutil` and
   macOS's `security` are treated the same way; what they do with two is untested.
6. **The two authorities have different subject names**, `BuildWarden Ephemeral CA` and
   `BuildWarden Ephemeral CA (ML-DSA)`, so that no client can pick the wrong issuer by name.
7. **Each authority signs its own CRL.** `/ca.crl` stays the classical one's, and
   `/ca-ml-dsa.crl` is the post-quantum one's; each leaf names its issuer's.
8. **Upstream, the relay offers ML-DSA signatures only when a root in the claim is an ML-DSA
   certificate.** A site with both kinds of chain sends the post-quantum one to a client that
   offers it. A relay with no root for it would then fail on a site that works today, the
   same failure the client tests showed on the build side.
9. **Post-quantum key exchange toward the build becomes a requirement**, in GUEST-42: the relay
   supports X25519MLKEM768 and prefers it when the client offers it. It does this today, and
   nothing states or tests it.
10. **aws-lc-rs replaces graviola entirely**: TLS on both sides, the authorities' keys and
    signatures, and randomness. One cryptography library is simpler than two. The ledger's
    Ed25519 and the hashes stay on their own crates.
11. **The exception to pure Rust is by name.** `deny.toml` keeps its bans on `cc`, `cmake` and
    `pkg-config` and allows each only as a dependency of `aws-lc-sys` (cargo-deny's
    `wrappers`). `docs/invariants.md` names the exception and Jeff's reason. The relay's own
    code stays free of `unsafe`.
12. **The specifications merge and are tagged first, then the executor, then the relay.** The
    executor must install both certificates before any relay presents the second.

## How it works

**buildwarden-specs**

| Specification | Change |
|---|---|
| `relay-claim` | The optional field `post_quantum_ca`. CLAIM-33: `ca_cert` is one certificate, or two with the classical first. CLAIM-55 holds for each. The identity schema's description says so; its pattern already allows it |
| `relay-guest-api` | GUEST-48: one or two authorities. GUEST-42: which signs a leaf (decision 2), and the key exchange (decision 9). GUEST-23: both in `/ca.pem`. GUEST-24: a CRL for each. GUEST-58 to 60: a store holds every certificate of `/ca.pem`, in its order |
| `executor-initialize` | INIT-9: every PEM block is a certificate, at least one. INIT-18 to 22: one file for each certificate, and the bundles get all of them. INIT-27: one entry for each |

The Java stores keep the alias `warden` for the first entry and add `warden-ml-dsa` for the
second. With one certificate their bytes are what they are today, so the existing
byte-for-byte cases stay and each gains a second case with two.

On Linux the files are `warden-ca.crt` and `warden-ca-ml-dsa.crt`. In `exclusive` mode
`/etc/ssl/certs` holds one certificate file and one hash link for each, and the bundle with
both. The hook restores the same set.

**buildwarden.** The executor follows INIT. warden reads the operator's switch and sends
`post_quantum_ca: false` when it is off, and leaves the field out otherwise, so an older relay
is still claimed. `<output>/ca.cert.pem` is the reply's `ca_cert`, so it holds both.

**buildwarden-relay.** `tls.rs` holds two `Authority` values where it holds one, each with its
own leaf cache, and the resolver picks between them. A post-quantum leaf is made only when a
client that accepts one asks for that name.

The build needs a C compiler and cmake. On CI each architecture builds on its own runner, with
the distribution's `musl-tools`.

## What a user sees

- `warden.toml`: `[relay] post_quantum_ca = true`, the default. `false` turns the post-quantum
  authority off for every build. No flag and no variable, as for the other relay switches.
- With `false` and a relay that does not know the field, the build stops with the existing
  message for a relay that is too old. Such a relay makes no post-quantum authority, but the
  driver cannot tell that from the refusal.
- `<output>/ca.cert.pem` holds two certificates.
- In the build: a second certificate in the system's trust store and in the Java truststore.
- The guide says what the switch is for: a tool that offers ML-DSA but was given its own trust
  file with only the first certificate fails, naming the certificate.

## Defaults and fallbacks

- `post_quantum_ca` absent, in the claim or in `warden.toml`: on.
- A client that does not meet decision 2 gets the classical chain. This is a choice the
  handshake makes, and is not logged for each connection.
- No ML-DSA root in the claim: the relay does not offer ML-DSA upstream (decision 8).
- Making the post-quantum authority fails: the claim fails. The relay does not go on with one.

## Security

- The build link's boundary is unchanged. Both authorities are made at the claim, live for one
  build, and sign nothing but their leaves and CRLs. Either key lets its holder read the
  build's TLS, so the pair is as strong as the weaker one; a post-quantum authority adds
  compatibility here and not strength.
- Upstream trust is still the claim's roots alone. ML-DSA chains are now checked, by aws-lc.
- C code enters the relay's trust boundary: it parses nothing but key material and signatures,
  while TLS and X.509 parsing stay in rustls and webpki. It leaves with a FIPS-validated
  variant to consider, out of scope here.
- The exception is limited to one named crate, and the gate fails on a second.

## Tests

- **Use case 1.** Conformance cases for `relay-guest-api`: a TLS 1.3 client that offers
  `mldsa65` gets the post-quantum chain; one that does not, and a TLS 1.2 client that does, get
  the classical one; each chain verifies against `/ca.pem`; X25519MLKEM768 is chosen when
  offered. `executor-initialize`: one and two certificates, in `append` and `exclusive`, with a
  lookup by hash directory and by bundle. Then a real build with OpenSSL 3.5, OpenSSL 3.0 and
  Java 21.
- **Use case 2.** With `post_quantum_ca: false`, the reply, `/ca.pem`, both stores and every
  handshake are the classical authority's alone, and `/ca-ml-dsa.crl` is `404`.
- **Use case 3.** An upstream with an ML-DSA chain is reached when its root is in the claim. An
  upstream that has both chains is reached with only the classical root.
- **Native.** Windows and macOS guests install both and their own tools (`curl`, .NET,
  `security`) still connect; which hosts is settled when the item resumes.
- **Speed.** `cargo xtask bench` before and after, on a machine with KVM. The change is not
  merged with throughput below graviola's unless Jeff says so.

## What the trial showed

2026-12-27, one 2.1 GHz cloud core, scratch code only; nothing was pushed.

- The relay with rustls's aws-lc-rs provider in place of graviola's builds static for
  x86_64 and aarch64 musl, and its 185 unit tests pass. The aarch64 binary was cross-compiled
  and not run. Its certificates were still made with graviola.
- Client and server in one process, no relay: 5,420 MiB/s sealing and 4,675 opening, against
  graviola's 4,692 and 3,840. aws-lc used AES-256 and graviola AES-128, so its lead is
  understated.
- Full TLS 1.3 handshakes a second, both ends on the one core: P-256 chain 1,825 (graviola
  1,466); ML-DSA-65 chain 1,353.
- rustls verified an ML-DSA-65 chain from a configured root, and one resolver served both kinds
  of client.
- aws-lc-sys 0.48.0 and aws-lc-rs 1.20.0 declare only licences `deny.toml` already allows.
