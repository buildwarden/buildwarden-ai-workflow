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
   - Windows: OPEN, see below.
9. **The claim always carries `upstream_ca_certs`**: one entry for the host's, one for
   the configured, or `null` when there are none of either.
10. **`upstream_system_ca: false` is still sent when `system_ca_bundle = false`**, for the
    Go relay. The Rust relay refuses it as an unknown field; warden then claims once more
    without it, which asks for the same thing, since that relay has no roots of its own.
    Marked `TRANSITIONAL(go-relay)`: it goes when the Go relay does.
11. **`cmd/collector` does as warden does**, with the host's certificates by default.

## OPEN: Windows

Windows installs many of its trusted roots only when a program first meets them, so a
relay given the store's contents may refuse a site the host would accept. Being measured
on the Windows machine.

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
- `warden doctor` and `--verbose` say how many of the host's certificates are sent, from
  where, and how many were left out.
- `configuration.md` describes all of it.

## Defaults and fallbacks

- `system_ca_bundle` stays `true`; `relay_verify` stays `none`.
- A download is tried three times on a network error or a 5xx answer, from the same
  source. The proxy variables (`HTTPS_PROXY`, `NO_PROXY`) are honoured. A redirect is
  followed only to `https`.
- The claim is made a second time only for the refusal in decision 10.

## Security

A build's HTTPS now trusts what its host trusts, a company proxy's CA included; before,
only the relay image's roots. An operator narrows it with `system_ca_bundle = false`. A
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
- CI: the certificates read on macOS and Windows are accepted in a claim.
- No native host.
