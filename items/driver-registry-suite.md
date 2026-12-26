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
- 2026-12-26 (card, design review): approved the design as written, its seam, surface and
  security changes.

## Decided without Jeff

- A client is checked as a command, "fetch this driver from these registries into this
  directory", judged by its exit status, the files it keeps, its requests and its output: the
  specification gains no test interface, as the brief allows one change only.
- The registry cases read the registry's own files and never fetch what a location names: a
  registry's entries can be many large files elsewhere. REG-25 is checked in form only; REG-22,
  REG-30, REG-31 stay listed as not machine-checked, with REG-21 and REG-37.
- REG-32's new sentence is a MAY, as Jeff's word was "may pick"; a client target declares
  `prerelease` (default false) and the case accepts either outcome for a pre-release client.
- The driver files a client case serves are stand-ins made from the command's own executable,
  each reporting its runs, so a run needs no Go toolchain and REG-26's "before it runs" is seen.
- A client that takes one registry (no `separator`) and one with no `timeout` get the
  two-registry cases and the REG-44 case as n/a: REG-35 is a MAY, and REG-44's bound is the
  client's own.
- No native host: the first darwin and windows run of the client cases is driver-install's
  native validation against `warden`, as its note plans.

## After the merge

- Jeff tags driver-registry (its next version), and the harness too if it changed; driver-install
  pins it.
