# S3: the build-link guarantee in the driver contract

## What and why

Scoped with Jeff on 2026-12-03. S3 defines the build-link boundary every driver keeps, in the
driver contract, and what each driver must prove about it; each driver's enforcement and
tests are its own scoped item.

## Decided by Jeff

- 2026-12-03: the build-link guarantee (Decision 10: from the build only the relay
  answers; the host, other builds and the internet do not; nothing from an earlier build
  is visible) is a requirement of the driver contract, which each driver enforces and
  proves in its own validation tests, run natively on its hosts. No separate seam 7
  specification and no central suite orchestrating drivers.
- 2026-12-03: no shared probe or test machinery in the kit: each driver writes its own
  isolation tests, since what "the host" and "another build" mean differs with the
  primitives each underlying system exposes.
- 2026-12-03: S3 is the definition only: each driver's isolation tests, and any change to
  how it enforces the boundary, are that driver's own scoped item, worked in parallel
  with its own design choices; a hole one finds is that driver's to fix.
- 2026-12-03: the umbrella's edit is S3's own work entry in buildwarden-ai-workflow.
- 2026-12-03: the brief, as written in the item file; kind scoped.
