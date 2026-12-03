# M1: the relay repository's foundation

## What and why

The relay's program trunk is an empty package with no enforced invariants and no loop
profile, so nothing gates relay items. M1 lays the foundation M2's real code needs: a
workspace (a core crate and entry-point crates), the relay's invariants enforced in the
build, hardened CI, a loop profile and real public docs. Image tooling waits for the
first real image. Scoped with Jeff on 2026-12-02. Prior art: the old loop's design,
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
- 2026-12-02: M1 removes `.entire/` and `flow18.yml` from the relay. Jeff removed the
  `sessions-private` required check from every program-trunk ruleset the same day.
- 2026-12-02: the brief, as written in the item file; kind scoped; title brought in line
  with it (no image tooling, going public done).
- 2026-12-02: naming the relay's profile in `config.yaml` is to be a step of this item,
  not left to after the merge.
