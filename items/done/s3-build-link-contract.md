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
- 2026-12-09, q1.1 (discussed from 2026-12-03): the per-build check is unprivileged and
  checks what the build can see, refusing on what it sees broken; each part it cannot see
  is documented, and a privileged `doctor` with `build-link`, run by an administrator at
  the owner's discretion before an unprivileged build, checks every part and closes the
  gap. Drivers are not to invent unprivileged workarounds for what only privilege can
  diagnose (fragile, hackery). The build prints nothing about unchecked parts (b). Nothing
  tracks when `doctor` ran. Native validation includes the privileged `doctor` catching
  each part the build cannot see; each `build-link-<driver>` item names the privilege its
  tests need, provisioned once on the machine.
- 2026-12-09, q1.2 (2a): S3 also makes the one-sentence edits to BOOT-01, GLOBAL-08 and the book's
  seams page; the brief's approach now says so.
- 2026-12-09: the `buildwarden-ai-workflow` entry is `after` `buildwarden/buildwarden`: the umbrella
  merges only once the contract has the requirements it cites.

## Decided without Jeff

- The requirements are one new section of the contract, "The build-link guarantee", numbered
  from DRV-79: seam 7 is the driver's to keep, and the suite's coverage test sees each one.
- "The build environment", never "the build VM", in every requirement: that is how the
  wording covers the container driver, which the umbrella left to S3.
- The guarantee covers every path the environment has, not only the network, and names
  the three things that are not answering paths (the executor's delivery, console output
  the driver only reads, `attach` in shell mode): Decision 10 says "only the relay
  answers", and naming today's exceptions keeps none silent.
- A class belongs to a configuration, not a driver, and is declared in the driver's own
  documentation, not in `describe`: Decision 10 says it is documented with the driver, and
  `describe` is one object for every configuration (DRV-36), so it cannot carry Hyper-V's
  two strategies.
- The contract stays version 1 with no schema, suite, kit or driver change: version 1 is
  unstable and gains requirements without a new version.
- The umbrella is amended in place with a dated entry under "Amendments" that quotes the
  wording replaced, and the sentences that name the build-link suite or what S3 settles
  are brought in line too; the Consolidation entries stay as reviewed.
- With q1.1 folded in, a driver with a by-configuration configuration implements
  `doctor` (optional otherwise), and its documentation names the privilege `doctor`
  needs: the privileged `doctor` closes the gap only if it exists and is findable.
- A broken part the privileged `doctor` finds makes its result `blocked`: by DRV-25 a
  build that would break DRV-79 is one that cannot run.
- `doctor` run without the privilege names each part it could not check and never
  reports one as sound, like `reap` (DRV-24): nothing passes silently as checked.
- The not-machine-checked row for DRV-79 to DRV-83 says the suite plays the orchestrator and
  never sees what answers from inside the build environment, where the design said it "starts no
  build environment": the suite runs real drivers, which do start one.
- The contract cites no BuildWarden rule (the design's "BOOT-02, seam 5" is "seam 5,
  `executor-initialize`"): it cites none elsewhere, and it is to move to the specs repository.
- The buildwarden commit carries `Tier1-Allow: RELAY-05 specs/driver-contract/v1.md`: tier 1
  against `program/componentization` requires the schema to change with the document, and
  decision 11 changes no schema; the trailer gives that reason.

## Merge order

1. buildwarden/buildwarden (the driver contract).
2. buildwarden/buildwarden-ai-workflow (the umbrella, which cites the new requirements).
