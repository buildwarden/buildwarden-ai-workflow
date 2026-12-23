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
