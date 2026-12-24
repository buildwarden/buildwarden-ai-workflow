# warden and the kit are ready for the Rust relay

## What and why

At M6 each driver moves to the Rust relay. Two things in buildwarden/buildwarden stand
in the way of all five: nothing downloads a relay release, and warden's claim does not
say which CA certificates to trust, without which that relay refuses it. This item adds
both. No driver changes relay here.

It does what the idea `driver-forwards-upstream-ca` asks for, except `upstream_dns` for
the container driver, which is that driver's own M6 item's.

## Decided by Jeff

- 2026-12-23: the download is the kit's and happens during the build, from one source.
  Each build reads the manifest again and stops when the source cannot be reached.
- 2026-12-23: the CA certificates are part of this item, not one of their own.
- 2026-12-23: the brief as filed. The existing drivers' builds then also trust the CA
  certificates the host trusts; `system_ca_bundle = false` turns that off.
- 2026-12-23: a release's image is built once per architecture and shared; a platform's
  own build is allowed where the common one cannot serve.
- 2026-12-23: a root its platform flags as no longer trusted or secure, distrusted
  included, counts as revoked and is not sent.
- 2026-12-23: telling the relay only which roots to trust is enough. The list is saved
  with the build's logs, like the relay's log, and not in the ledger. Whether an HTTP
  record names the root its upstream used is a later item, `http-record-upstream-root`.
- 2026-12-23 (q1): where Windows has no list of roots or no list of disallowed
  certificates to check its roots against, a build sends them, with one warning line on
  every build that names the list. That is the default, and a setting overrides it:
  `[relay] system_ca_unchecked`, `"warn"` or `"stop"`.

- 2026-12-23 (q2): a CA certificate that is malformed is looked for before a build, the
  host's and those of `upstream_ca_certs` alike, and a setting decides what happens:
  `[relay] malformed_ca_certs`, `"refuse"` (the default), `"skip"` or `"allow"`.

- 2026-12-23 (q3): a well-formed certificate that warden cannot read does not stop a
  build as a malformed one does. It is left out, listed in `upstream-roots.pem`, and the
  build carries on.

## Decided without Jeff

- Windows' list of disallowed certificates names 90 of its 96 entries by the MD5 of
  their public key and 6 by their signature hash (its SDK header, `wincrypt.h`, says
  both are used). The design named the signature hash alone; a root is held to both.
- No certificate at hand is on that list, DigiNotar's included, so no test matches a
  real one. A test on GitHub's Windows runner asks Windows for its own verdict on
  every root that is sent instead.
- A Windows mark the design does not list, a date from which a root is disallowed as a
  CA (property 128), also keeps it out. No entry has one today.
- The properties a Windows store holds for a certificate are held to the same rules as
  the list's. A list that is there and cannot be parsed stops the build.
- Linux: where `SSL_CERT_FILE` or `SSL_CERT_DIR` is set, only what they name is read,
  and a path of theirs that cannot be read is an error.
- macOS: "never trust" in the user's or the administrator's settings counts even
  against trust in the other; trust limited to one host, program or key use is not
  trust.
- `cmd/collector` gets `-system-ca-bundle`, true by default.
- A downloaded file that fails a check is removed from the cache, so that the next
  build downloads it again.
- A shape published as an image is refused when `relay_verify` asks for a check: the
  manifest states no digest for it.
- `relay-claim` stays pinned at v0.1.0 here, since the Go relay is not held to the
  newer version's other cases. `relay-release-forms` is pinned at v0.1.0-dev.2; its
  suite judges a release, so `make conformance` does not run it.
- CI runs the tests that need the network and a real host as a step after `make test`
  on Linux and Windows; what the Windows runner sends is claimed with in a job on
  Linux, the published relay having no Windows binary. The design has them in CI on
  macOS too and names no native host: CI has no macOS job since #203, so the host
  `macos-any` runs them, by a command added to `testing.md`, "macOS".
- A certificate of the host's that by its own content is no CA for TLS servers is not
  sent, on every system: a relay takes any root it is given as able to sign for any
  site, which the host would not. That is one whose extended key usages leave out TLS
  server authentication; whose basic constraints say that it is not a CA; that has no
  basic constraints, but for a self-issued one of version 1, which cannot; whose key
  usage leaves out signing certificates; or that has a critical extension warden does
  not know. One that is not valid yet is not sent either. `upstream-roots.pem` names
  each with its reason, and one listed in `upstream_ca_certs` is sent as before: this
  is for the host's certificates only, since nobody chose those one by one.
- What is malformed is what the published relay refuses, and no more, read from the bytes
  in the order that relay's parser (rustls-webpki 0.103.17) reads them, not by Go's. A
  live test gives the relay one certificate of each kind, those that Go does not read
  too. Beside that parser itself, over 1.48 million changed certificates, of which Go does
  not read 1.12 million, no disagreement was found.
- What Go does not read and the relay takes is left out, whatever the setting is: a
  negative serial number, a key on secp256k1 or a Brainpool curve, a name with a
  character its type does not have, a critical key identifier, and more. One of
  `upstream_ca_certs` is skipped with its line, as before q2. Where its path gives no
  other certificate, as when it has a file of its own, the build stops all the same:
  a configured path that gives nothing to send is an error, as it was before this item.
  The error's fix asks for a certificate "that warden can read".
- So the public root EC-ACC, with its negative serial number, stops no build and is not
  sent, though the relay would take it. Ubuntu's `ca-certificates` have it up to 20211016
  (22.04's first), and not from 20230311 on.
- The platform's own word on a certificate that Go does not read is asked for before it is
  malformed: one that Windows or the keychain does not trust stops no build.
- Of a malformed certificate of the host's that Go does not read, or of version 1 with
  extensions, the dates and the basic constraints are read from its bytes, and one that
  has expired, is not valid yet or is no CA by them stops no build. Its key usages and
  extended key usages are not read, so one that only they keep from being a CA stops it,
  and so does one too damaged to read that far.
- A certificate damaged at the PEM level (no END line, a body that is not base64) is not
  what `malformed_ca_certs` decides: there is no certificate to look at. It is never sent
  and stops no build. A configured one is skipped with its line, as before; one in a
  host's bundle was passed over in silence, and now has a warning on every build and a
  place among those left out.
- A host with nothing left to send is told the first three that were left out, and why.
- Malformed certificates of both sources are named in one error. `cmd/collector` has
  `-malformed-ca-certs`, refused when wrong whatever else is given.
- `"allow"` is offered in the error only where it would send one. With it, the key usages
  that a version 1 certificate states in extensions are not read, so one that only they
  keep from being a CA is sent.
- openssl still takes a root with no basic constraints whose key usage allows signing
  certificates; RFC 5280 (4.2.1.9) does not, and it is left out here.
- What a verifier can hold against a root and does not keep it out here: its name
  constraints, which the relay holds chains to; its path length, which the relay does
  not look at, as public roots such as Firmaprofesional's have one; a weak RSA key,
  which the Rust relay refuses itself; "any" as its extended key usage, which openssl
  refuses and Go takes; Microsoft's application policies, where they are not critical; and
  that it is not self-issued, where the host trusts it all the same.
- A critical extension that Go does not handle keeps a root out, although openssl takes
  some, such as a critical `subjectAltName` with only a directory's name.
- A release's manifest in which an object has a member twice, or two that differ only in
  letter case, is refused: two readers can each take another of the two.
- macOS: trust settings that `security` fails to read stop the build. Some damaged ones
  macOS 26 itself reports as none, and they count as none. What also stops it is
  settings that name no certificate, such as macOS's one for every root without its own.
  Trust given only for TLS clients is not trust.
- Windows: a limit on any copy of a root in the store counts for all of them.
- Jeff asked for the setting on Windows' missing lists "for the driver". It is under
  `[relay]`, as `system_ca_unchecked`, and not in a driver's own table, because warden
  reads the roots for every driver. He was told so on 2026-12-23.
- `system_ca_unchecked` is checked where it is used, by `build`, `shell` and `doctor`
  (UX-08), so a wrong value is not an error with `system_ca_bundle = false`, nor for
  `clean`, `setup` or `image prepare`.
- `cmd/collector` has `-system-ca-unchecked`, `warn` by default; as a flag is given to
  one run, a wrong value of it is refused with `-system-ca-bundle=false` too.
