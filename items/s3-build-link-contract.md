# S3: the build-link guarantee in the driver contract

## What and why

Being scoped (2026-12-03).

## Decided by Jeff

- 2026-12-03: the build-link guarantee (Decision 10: from the build only the relay
  answers; the host, other builds and the internet do not; nothing from an earlier build
  is visible) is a requirement of the driver contract, which each driver enforces and
  proves in its own validation tests, run natively on its hosts. No separate seam 7
  specification and no central suite orchestrating drivers.
- 2026-12-03: no shared probe or test machinery in the kit: each driver writes its own
  isolation tests, since what "the host" and "another build" mean differs with the
  primitives each underlying system exposes.
