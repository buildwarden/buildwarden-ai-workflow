# A driver's describe states what it is for

## What and why

`describe` says which host a driver is built for, which guests it runs, which contract versions it
speaks and what it needs on the host. `warden` can then choose between drivers, and a registry
entry can be made from the driver itself. First part of K5.
Brief: https://claude.ai/artifact/BVSemYn4MFuBVmXnVf2zJA. Registry design: buildwarden's
docs/design/driver-registry.md on `main`, "What a driver states".

## Decided by Jeff

- 2026-12-26 (card): "Yes, file all four", at priority 4, as the briefs describe them.
- 2026-12-26 (card): "Yes, one item per machine's drivers": vz, Firecracker and Hyper-V are
  driver-statement-vz, -firecracker and -hyperv.

## Decided without Jeff

- Messages and `driver.json` keep `contract`: there it is the one version in use, not the list a
  driver speaks. The registry design changes `describe` alone.
- `warden` checks the form of the new fields and does not act on `host` or `external` yet.
- `describe`'s lists and its instructions URL also have the registry entry's size limits (64
  values, 2,048 bytes: REG-43), so that every accepted statement can be an entry.
- `version` stays free text in the contract: a registry takes a semantic version only, and a
  development build says `dev`.
- The new requirements are in DRV-36 and DRV-37, with no new identifier. The suite's check of
  `host` is a new one, "statement".
- The drivers' guides say which `warden` they need: one later than 0.7.0-dev.8.
- The container driver's kit pin was older than qemu's, so its PR also takes the kit's changes
  since 2026-12-24.

## Merge order

1. buildwarden/buildwarden
2. buildwarden/buildwarden-driver-container and buildwarden/buildwarden-driver-qemu, in any order
