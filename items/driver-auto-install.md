# warden downloads the driver a build needs

## What and why

A fresh machine with only `warden` builds: the driver it picks is downloaded from BuildWarden's
registry. Last step of K5; K3b, which removes the frozen copies, follows it.
Brief: https://claude.ai/artifact/77sExxJZeumjHCQow55is5. Registry design: buildwarden's
docs/design/driver-registry.md, "Install".

## Decided by Jeff

- 2026-12-26 (card): "Yes to both", at priority 4: no config file sets the registries or the driver
  folder (driver-install's note has the reason).
- 2026-12-26 (card on container-micro-drivers): `--driver container` runs its copy until K3b.

## For the designer

- The native checks need entries in the published registry: each driver's first tag, vz's release
  from Jeff's Mac, and the merged pull requests that add them.
- Native check: `warden` alone in an empty folder downloads a driver and builds; a second build runs
  with the registry unreachable.
