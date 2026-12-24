# kit-relay-release: design

Refs: kit = buildwarden@4c4d01d4 (`origin/program/componentization`), forms =
`relay-release-forms/v0.1.0-dev.2`, claim = `relay-claim/v0.2.0-dev.2`, contract =
`specs/driver-contract/v1.md`.

## Decisions

**The release**

1. **One call in `driver/relaysource` does it all**: read the source, run the check on
   its manifest, resolve the entry, get that entry's files, check them, and hand the
   driver files in a directory it names. A driver cannot then get the order wrong
   (FORM-40). `Release`, `Resolve` and `Check` stay the parts it is made of; their
   signatures may change, since the kit is unstable.
2. **The kit names no default source.** The caller passes the driver's own, a constant
   that names one release version (GLOBAL-12).
3. **What a source value means.** A path: a directory holds `relay-release.json`; a file
   whose content is a JSON object is a manifest, its files beside it; any other file is a
   single binary. An `https` URL: one whose last segment is `relay-release.json` is the
   manifest; otherwise `relay-release.json` is asked for under it, and only when the
   server answers 404 or 410 is the URL itself taken as a single binary. That is one
   source read as the contract defines it, not a second source.
   `http` is refused, and so is a URL with a user name or password, which would end up
   in messages and in the ledger's metadata, or with a query or fragment.
4. **The manifest is held to its schema** (FORM-41, FORM-42): an embedded copy of
   `v1.manifest.schema.json`, which a test holds to the release pinned by a new module
   `tools/conformance/relay-release-forms`. `make pin-specs` moves it with the others.
5. **The files used are copies in the build's own directory, and the check reads the
   copy.** A file changed at its source after the check is then never run. A local source
   is copied the same way and is not cached.
6. **The cache holds only files downloaded from a manifest's URL**, in
   `<cache>/relay/<key>/`, the key a SHA-256 over the source's value and the manifest's
   digest (DRV-77). A file enters it whole, by a rename. A single binary at a URL is
   downloaded on each build. `warden clean --cache` empties it, as it does today.
7. **Shapes need no code of their own.** Whatever roles a shape's entry has are handed
   over by role. A platform's own image is another shape name, first in its driver's list.

**The CA certificates**

8. **warden reads the host's CA certificates before anything is created**, where it reads
   `upstream_ca_certs` today, and drops the expired: a relay takes a root as given and
   does not look at its dates.
   - Linux: the first bundle of Go's list of places, or `SSL_CERT_FILE` and
     `SSL_CERT_DIR` where they are set, as Go does.
   - macOS: what `/usr/bin/security` gives: the system's roots, and the user's and
     administrator's own certificates where their trust settings allow them for TLS. A
     system root whose trust was removed is left out.
   - Windows: decision 12.
9. **The claim always carries `upstream_ca_certs`**: one entry for the host's, one for
   the configured, or `null` when there are none of either.
10. **`upstream_system_ca: false` is still sent when `system_ca_bundle = false`**, for the
    Go relay. The Rust relay refuses it as an unknown field; warden then claims once more
    without it, which asks for the same thing, since that relay has no roots of its own.
    Marked `TRANSITIONAL(go-relay)`: it goes when the Go relay does.
11. **`cmd/collector` does as warden does**, with the host's certificates by default.

12. **On Windows, what is sent is what Windows trusts for TLS without a condition.**
    Windows installs many of its roots only when a program first meets them: the Windows
    machine held 57, and its full list has 545. The certificates come from two places:
    the user's `ROOT` store, which includes the machine's, and the full list, which
    `certutil -generateSSTFromWU` writes without administrator rights.
    Each is then held to Windows' own lists, read from the registry on every build
    (`AuthRoot\AutoUpdate`: `EncodedCtl` and `DisallowedCertEncodedCtl`) and to the
    `Disallowed` store. A certificate is left out when it is expired or disallowed, or
    when its entry in the list:
    - has usages (property 9) without server authentication;
    - has disallowed usages (122) with server authentication among them, or a disallowed
      date (104) that has passed and no disallowed usages, which disallows every use;
    - has a not-before date (126) that covers server authentication: its usages (127)
      name it, or there are none. A relay cannot be told "only what was issued before".
      The date itself is not looked at: Windows keeps one per root and moves it when
      another use is cut off, so it can be later than the announced one;
    - has one of these that cannot be read: an empty value, or, in 122 or 127, a usage
      warden does not know.
    So any root Windows disallows, distrusts or limits for TLS is treated as revoked
    (Jeff, 2026-12-23), its earlier certificates included.
    `DisallowedCertEncodedCtl` names certificates by their signature hash, which Windows
    gives (`CERT_SIGNATURE_HASH_PROP_ID`); no certificate on the machine measured was in
    it, so a test proves the match with one that is, such as DigiNotar's.
    A mark for other uses only (code signing, email, OCSP) changes nothing: DigiCert's, Go
    Daddy's and GlobalSign's main roots carry one and are sent. The rule holds for
    installed roots as for the others: two installed ones there are disallowed.
    One from the full list with no entry is left out too. One from the store with no entry,
    such as a company's own root, is sent, unless its usage property in the store leaves
    out server authentication.
    Of the 445 unexpired on that machine, at least 108 pass, 106 have a past disallowed
    date, and the not-before rule alone leaves out 49.
13. **A root Windows stops trusting is gone from the next build** after Windows updates
    its list, since decision 12 is applied again each time. Only the certificates
    themselves are cached, in `<cache>/windows-roots/`, under the digest of `EncodedCtl`,
    so `certutil` runs only when Microsoft's list has changed.
14. **When Windows' own updating is turned off** (`DisableRootAutoUpdate`), or `certutil`
    fails, the store alone is used, held to the same lists. A failure prints a line on
    each such build; the policy is the host's choice and shows in `doctor` and
    `--verbose`.
15. **On Linux and macOS a withdrawn root goes when the system's update removes it** from
    the bundle or the keychain. Conditions that Apple or a browser applies inside its own
    verifier, such as a date, are not in either and are not seen.
16. **Only roots are filtered.** A claim cannot name a certificate to refuse, so an
    intermediate the host blocks while its root stays trusted, as Windows did with
    eMudhra's in October 2026, is not blocked in the relay.
17. **Each build saves the roots it was given as `upstream-roots.pem` in its output**,
    beside `driver.json` and `relay.log`, and not in the ledger (Jeff). warden writes it
    just before the claim: the certificates exactly as sent, each after comment lines with
    its subject, SHA-256 fingerprint, expiry and where it came from; then, as comments,
    the host's certificates left out, each with the reason. With no roots it says that the
    relay was given none. While the Go relay is in use, a comment says that such a relay
    may also trust its own. It is written by warden for every driver, and is not signed.
18. **When Windows has no list to check its roots against** (`EncodedCtl` or
    `DisallowedCertEncodedCtl` is missing, as it can be with updating turned off), the
    setting `[relay] system_ca_unchecked` decides. `"warn"`, the default, sends the roots
    and prints one warning line on every build that names the missing list. `"stop"`
    refuses the build before anything is created, with a fix that names the setting and
    `upstream_ca_certs`. Any other value is refused. A list that is there and cannot be
    read stops the build whatever the setting. With `system_ca_bundle = false` it has
    nothing to decide.
19. **A malformed CA certificate is looked for before a build** (Jeff, q2). The setting
    `[relay] malformed_ca_certs` decides: `"refuse"`, the default, stops the build before
    anything is created and names every such certificate, where it came from, what is
    wrong with it, and the setting; `"skip"` leaves it out, with one line on every build
    and the reason in `upstream-roots.pem`; `"allow"` sends it as it is. Any other value
    is refused. It covers every certificate that would be sent, the host's and those of
    `upstream_ca_certs`, since the relay refuses the whole claim for one of either.
    - Malformed is what the relay cannot take though it may otherwise look like a root: a
      certificate that is not whole DER, one whose parts leave bytes unaccounted for, a
      version that does not fit its contents (version 1 with extensions, unique IDs), and
      one over the relay's size limit. The kinds are those found by giving each to the
      published relay.
    - A host certificate that is left out for another reason (expired, distrusted, not a
      CA) is left out as before and never stops a build.
    - Well formed is not the same as readable by warden. A certificate that the relay
      would take and Go's parser does not support (a negative serial number, as the public
      root EC-ACC has; a key on a curve Go lacks) is not malformed: it is left out with
      its reason, as before this decision, and stops no build. So the check on the bytes
      comes first and does not depend on Go's parser.
    - `"allow"` cannot send a certificate that warden cannot read, as its trust cannot be
      checked: it is left out, with its reason.

## How it works

```
driver, at M6:
  relaysource.Get(source or default, relay_shapes, compatible, arch, relay_verify, dir)
    manifest := read(source)               # every build; an error stops it
    relay_verify = sha256: check manifest
    entry := first of relay_shapes the manifest carries, else error
    for each file of entry:
      from the cache, else download into it, else (a local source) from its place
      copy to dir, hashing; relay_verify set: compare size and digest, else error
    -> files by role, version, source, manifest digest

warden, every build and driver:
  roots := configured + (system_ca_bundle ? host's : none)
  write <output>/upstream-roots.pem
  claim{upstream_ca_certs: roots or null}
```

## What a user sees

- When files are downloaded, one line: `[warden] Downloading relay 0.1.0-dev.2 from
  <source>`. From the cache, nothing.
- Errors that say how to fix them: a source that cannot be reached, which names the
  source and offers a local directory or a mirror in `relay_source`; a manifest that
  cannot be read; no entry available; a check that failed.
- HTTPS from a build trusts the host's CA certificates too, with today's drivers.
- `system_ca_bundle = false` with no `upstream_ca_certs` now means HTTP only. The Go
  relay cannot do that and keeps its own roots: warden warns on each such build.
- A host with no CA certificates to read stops the build: install the system's CA
  certificates, or list some and set `system_ca_bundle = false`.
- On Windows, when the full list cannot be read: a line that says only the installed
  certificates are sent.
- `warden doctor` and `--verbose` say how many of the host's certificates are sent, from
  where, and how many were left out.
- `[relay] system_ca_unchecked = "warn" | "stop"` (decision 18).
- `[relay] malformed_ca_certs = "refuse" | "skip" | "allow"` (decision 19).
- `upstream-roots.pem` in the output directory (decision 17).
- `configuration.md` describes the settings and `output.md` the file.

## Defaults and fallbacks

- `system_ca_bundle` stays `true`; `relay_verify` stays `none`; `system_ca_unchecked` is
  `"warn"`; `malformed_ca_certs` is `"refuse"`.
- A download is tried three times on a network error or a 5xx answer, from the same
  source. The proxy variables (`HTTPS_PROXY`, `NO_PROXY`) are honoured. A redirect is
  followed only to `https`.
- Windows without the full list uses its store (decision 14).
- The claim is made a second time only for the refusal in decision 10.

## Security

A build's HTTPS now trusts what its host trusts, a company proxy's CA included; before,
only the relay image's roots. Roots the host has withdrawn or limited to other uses are
not sent (decisions 8, 12 to 15). An operator narrows it with `system_ca_bundle = false`. A
repository's own `warden.toml` could already add CA certificates; it gains nothing. No
release, digest or key is built in as trusted. A manifest's file names cannot leave its
base location (FORM-4).

## Tests

- Unit: every kind of source, each refusal, the cache's key and an interrupted download,
  each check against a changed file, a shape with two roles, no second source tried.
- CI, on Linux, macOS and Windows: get the published `v0.1.0-dev.2` from GitHub with
  `relay_verify = "manifest"`.
- CI, on Linux and macOS: claim that relay in host mode with the host's certificates; an
  HTTPS request through it to a server whose CA is the host's succeeds, and to an unknown
  CA fails; with none configured, HTTPS is refused and HTTP works.
- Unit, on Windows: each rule of decision 12 against made-up list entries, and the marks
  measured for DigiCert Global Root CA and G2, Go Daddy Root G2 and GlobalSign Root CA
  (sent), Entrust G2, VeriSign Universal and Symantec Enterprise Mobile (not sent); a list that
  changes between two builds, updating turned off, `certutil` failing. CI also times a
  first `certutil` run on a clean machine, which is not measured yet.
- Unit: `upstream-roots.pem` holds exactly the claim's certificates, with none too, and
  nothing of it is in the ledger.
- CI: the certificates read on macOS and Windows are accepted in a claim.
- No native host.
