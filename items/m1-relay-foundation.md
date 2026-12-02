# M1: the relay repository adopts the loop and goes public

## What and why

Being scoped (2026-12-02), against the new loop. Prior art: the old loop's design,
`docs/design/m1-foundation.md` on `feat/m1-foundation` of buildwarden/buildwarden-relay
(last touched 2026-11-15, written against the old Loop Contract, never merged).

## Decided by Jeff

- 2026-12-02: going public is done already: Jeff made buildwarden/buildwarden-relay
  public so it can run GitHub Actions for free (confirmed: visibility public). M1 does
  not include it.
- 2026-12-02: approach A, foundation only. A workspace with a core crate holding the
  relay's logic and separate entry-point crates: one for the native CLI binary, one per
  unikernel variant. Reproducible image tooling moves to the milestone that first builds
  a real image (M2's appliance and OCI image), following seam 8; the umbrella's M1 row
  is amended to say so.
- 2026-12-02: toolchains: stable for the native entry point, hermit-rs's pinned nightly
  for the unikernel. The reason for the nightly pin was never to use features too new
  for Hermit to compile, so the core crate must stay compatible with both, and the
  build proves it on both.
