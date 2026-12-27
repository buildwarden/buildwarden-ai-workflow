# Post-quantum certificates in the relay

## What and why

The relay's key exchange is already post-quantum where the other side offers it, but
its certificates are classical on both sides. This adds an ML-DSA authority beside the
classical one toward the build, and ML-DSA checking upstream, on aws-lc-rs. The
specifications assume one authority today, so they change before 1.0.

The brief with the measurements and client tests behind it:
https://claude.ai/artifact/SgPA8xpriQeNSY1w8YXGiX

## Decided by Jeff

- 2026-12-27: the post-quantum work is the relay's two sides of its HTTPS
  interception. The ledger stays on Ed25519.
- 2026-12-27: the brief, with both authorities side by side.
- 2026-12-27: aws-lc-rs. The C toolchain it needs is acceptable because the relay has
  one operating system to support, Linux.
- 2026-12-27: designed now, built first after the componentization program lands; 1.0
  waits for it.

## Decided without Jeff

- Priority 6: "built first after the program" puts it near the front, behind the
  security fixes at 3 to 5.
- The hold blocks the whole item, not only its build, so that it takes no place in
  `limits.in_progress` while the program runs. The design is drafted meanwhile in
  `items/relay-post-quantum-certificates.design.md`.
- It replaces the idea `relay-tls-aws-lc-rs`, dropped as folded in. That idea also
  wanted a FIPS-validated build; this item only notes what one would need.
- The work entries name `main`, which holds the program's code once it has landed.
  Until then the code to read is on `program/componentization`.
