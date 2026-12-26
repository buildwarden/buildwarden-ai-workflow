# A suite for the driver registry

## What and why

`driver-registry/v1.md` has requirements for two roles and a suite for neither. Row 6 of K5's plan,
with driver-install.
Brief: https://claude.ai/artifact/Gaw5d67X68y11JNSPbTdVp.

## Decided by Jeff

- 2026-12-26 (card): "Yes, with the recommendation": both items at priority 4; a registry may be a
  directory or an https address from the start.
- 2026-12-26 (card on K5's plan): a pre-release `warden` may pick pre-release drivers, so REG-32
  changes.

## After the merge

- Jeff tags driver-registry (its next version), and the harness too if it changed; driver-install
  pins it.
