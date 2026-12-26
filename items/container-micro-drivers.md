# The container driver is three drivers

## What and why

One driver is one set of prerequisites, so the container driver becomes `finch`, `podman` and
`docker` from one file, and `warden` alone picks between them. Row 4 of K5's plan.
Brief: https://claude.ai/artifact/NCNoiTS6tkGfp1specmUd1. Registry design: buildwarden's
docs/design/driver-registry.md, "Micro-drivers" and "Breaks".

## Decided by Jeff

- 2026-12-26 (card): "Yes, with the recommendation", at priority 4: the name `container` keeps
  running buildwarden's frozen copy until K3b removes it, and is never picked by itself. K3b then
  retires the name, with the error the design's "Breaks" gives.

## For the designer

- The approved selection rests on what is installed, not on what runs: with Podman installed but
  stopped and Docker running, `podman` is picked and stops with an error that says how to start it
  or choose `docker`. The brief told Jeff so. finch still starts its stopped VM.
- The kit derives a multi-call driver's name from its file name (`.exe` on Windows).
- The container driver's CI runs Docker only: add Podman. buildwarden's integration.yml runs on the
  frozen copy, with `--runtime`, and stays as it is.
