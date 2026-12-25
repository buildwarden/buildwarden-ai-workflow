# Windows curl 8.8.0 fails on ECDSA-signed certificates with --write-out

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

## Choices for Jeff, before the hyperv driver's M6 move

- A newer curl in the Windows image (recommended).
- A note in the docs.
- An RSA CA in the Rust relay.
