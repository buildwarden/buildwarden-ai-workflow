---
feature: componentization
status: archived
drivers: [interface]     # the program's reach: every driver. This item's own PR changes no driver.
seams: [relay-claim, collector, relay-guest-api, executor-initialize, ledger-format, bootstrap-model]
                         # the program's reach, for retrieval. This item's own PR changes none;
                         # each program item declares what it changes.
surfaces: [cli, config]  # the program's reach (`warden` and the driver binaries). This item's PR: none.
security_boundary: env-relay  # declared conservatively for the program: the truststore moves
                         # into the relay and the relay is rewritten. See the Security note.
alters_relationships: true
design_review: required
native_validation: []    # this item's PR is rules and docs only
tier2_gaps: []
rules: [GLOBAL-06, GLOBAL-08, BOOT-01, BOOT-02, BOOT-05, BOOT-07, RELAY-04, RELAY-05, RELAY-07,
        ORCH-01, EXEC-04, TEST-05, FLOW-01, FLOW-03, FLOW-05, FLOW-14, FLOW-15, FLOW-19, FLOW-20]
rule_changes:
  - {rule: FLOW-20, change: add, paths: [docs/development/process.md]}
concepts: [componentization, component-independence, driver-contract, driver-binaries, kit,
           seams, specs-repo, conformance, relay-split, relay-release-forms, host-mode,
           truststore, build-link-contract, collector, loop-contract, feature-freeze, program]
related: [unified-bootstrap.md, tier1-static-checks.md, specs-migration.md,
          build-link-subnet.md, firecracker-driver.md,
          design-approved-rule-changes.md, workflow-streamline.md, native-host-loop.md]
---

# Componentization: the relay, the drivers, the kit, the specs and the loop become separate components

This is an umbrella design. It fixes where the program ends up, the seams
between the components, the order of the work, the rule changes it will need
and the feature freeze that goes with it. It does not design any one phase:
every phase below is its own queue item with its own design, which lists this
document in `related`.

## Problem

Three efforts were planned separately and turn out to be one.

1. **Drivers cannot be added from outside.** `driver.Driver` has four methods,
   but the real contract is much wider. `cmd/warden` names the drivers in
   about fifty places (`newDriver`, doctor, setup, image prepare, list and
   verify, clean, the Hyper-V service), and `driver.BuildRequest` is a union
   of driver-specific fields. An integrator who wants a driver for internal
   infrastructure has to fork the orchestrator. GLOBAL-08 says so on purpose:
   `driver.Driver` is "not covered by this obligation". Jeff wants each driver
   to be its own binary and its own repository on a common library, open to
   drivers the project does not write (2026-11-09, 2026-11-11).
2. **The relay is being rewritten against seams nobody wrote down.** The relay
   fork (decided 2026-11-07) is a Rust rewrite in `buildwarden/buildwarden-relay`
   that implements the existing claim and collector protocols and ships as a
   unikernel, a Linux appliance and native binaries. `tools/tier1/rules.yaml`
   records that those protocols and the executor's `initialize` contract "have
   no contract document yet", so its `seams` list is empty. Today the
   specification is the Go code.
3. **The loop's rules live in one repository.** `docs/development/process.md`,
   the `workflow` branch, `wf` and the skills govern this repository only. A
   second repository worked by the same loop needs a shared contract, and the
   relay repository already needs one.

Each of the three needs the same things: the seams written as specifications
that two languages can be tested against, a loop that spans repositories, and
a change to GLOBAL-08. Done one after another, they would change the same
rules and the same packages three times. Done together, the work is too broad
for the queue's normal limits, so Jeff has decided to freeze other feature
work until most of it has landed (2026-11-12).

## Prior art

- [`unified-bootstrap`](unified-bootstrap.md) signed BOOT-05 as it stands:
  the executor derives the whole baseline, the Java truststore included, from
  the CA. This program departs from that for the truststore (Decision 9), so
  it carries a Bootstrap comparison.
- [`tier1-static-checks`](tier1-static-checks.md) built the `seam-contract`
  check and left its seam list empty for want of contract documents. Phase S1
  fills it.
- [`specs-migration`](specs-migration.md) set the layout of `specs/` and the
  schema-document rule (RELAY-05). The same layout moves to the specs
  repository and is extended to the other seams.
- [`build-link-subnet`](build-link-subnet.md) made the build link a per-build
  value carried in the claim. The build-link contract (Decision 10) states the
  isolation guarantee that design relied on.
- [`firecracker-driver`](firecracker-driver.md), Decision 4: durable network
  slots made by `warden setup`. That is the case the second class of
  build-link conformance exists for.
- [`design-approved-rule-changes`](design-approved-rule-changes.md): a
  feature's design review may approve a rule change by name. Program items
  use that route for the rule changes listed under **Design**.
- [`workflow-streamline`](workflow-streamline.md) and
  [`native-host-loop`](native-host-loop.md): the loop that phase P1 moves.

Outside this repository, and restated here where the design relies on them:

- The relay fork's kickoff and decisions table (2026-11-07) and the Loop
  Contract draft. They are not yet in any repository; P1 and M1 give them
  homes.
- The VZ spike report, `spike/REPORT.md` on `buildwarden-relay` `main`
  (merged 2026-11-11), and the VZ networking report, `spike/vznet/REPORT.md`
  on its branch `spike/vz-net-entitlements`.

## Decisions

Decisions 1 to 17 are Jeff's, taken between 2026-11-07 and 2026-11-12. The
alternatives are the ones weighed in those sessions.

1. **One program under one umbrella design.** Alternatives: finish the relay
   split first, then the drivers; or the reverse. Both lost because the relay
   and the drivers need the same written seams and the same GLOBAL-08 change,
   and the loop change gates both.
2. **Each component gets its own repository and its own queue**, coupled only
   through written seams and tagged releases. The end state is the component
   table under **Design**. *Amended 2026-11-14 (`loop-contract`):* a
   repository each, and one queue for all of them. There is one queue, one
   order and one place of reporting for work in every repository, and an item
   names the repositories it works in. Jeff's reason: separate queues would be
   harder to track. *Amended 2026-12-14 (`program-doc-driver-extraction`):* a
   driver repository pins the kit by commit, not by a tagged release
   (Decision 4).
3. **Seams are specifications with black-box conformance suites, in their own
   repository.** Alternative: Go contract tests in this repository (TEST-05 as
   it stands). It lost because a Rust relay cannot share them. The
   `buildwarden` book and the specs repository link to each other.
4. **Drivers become separate binaries that `warden` runs through a written
   command contract, then move to their own repositories.** A driver is a
   standalone binary, not an importable Go module, built only for the
   operating systems it can run on (the Hyper-V driver: Windows only). A
   public Go kit implements the contract for a driver that wants it; a driver
   may be written without it, in any language. Alternatives: only complete the
   in-tree contract (does not let an integrator ship a driver); a Go API that
   every driver links (an existing `warden` could not run a new driver without
   being rebuilt); drivers as long-lived RPC plugin processes behind a plugin
   framework (commands, JSON and the standard streams are enough). The command
   contract is a second protocol to version, and that cost is accepted. Hyper-V
   is the pilot. *Amended 2026-12-11 (`program-doc-hyperv-pilot`), for the
   pilot:* the Hyper-V driver is converted to a binary in
   `buildwarden/buildwarden-driver-hyperv`, converting and moving in one step.
   Its privileged Windows service is a package and its own binary in that
   repository, versioned and released apart from the driver. Driver behaviour
   changes only in driver repositories; `buildwarden/buildwarden` records at
   most the migration instructions for existing consumption. Removing the
   linked Hyper-V driver from `buildwarden/buildwarden` is a distinct, later
   step (K3b): the linked driver stays frozen until K3b removes it, and its
   removal depends on the driver-management design (at least a documented
   install step, at most the driver index of Decision 17). *Amended
   2026-12-14 (`program-doc-driver-extraction`), for every driver:* every
   driver converts to a binary where it is not one yet (qemu, firecracker,
   hyperv) and moves to its own repository in one step, as the pilot does,
   and the five move in parallel. Each has two items, `extract-<driver>` then
   `build-link-<driver>`, not split further. A driver repository requires the
   kit at a commit, a Go pseudo-version with no tag (relaxed pinning), moved
   by an ordinary item; its validation builds `warden`, `driver-conformance`
   and the Go relay from `buildwarden/buildwarden` at that commit, with no
   minimal collector and no Rust relay pre-release, and M6 re-proves each
   link it changes. The copy each driver leaves in `buildwarden/buildwarden`
   is frozen, with no fixes, security fixes included, until a later step
   removes it (K3b). Publishing each driver to the registry and install is a
   later step per driver, once the driver-management design lands. *Amended
   2026-12-26 (`program-doc-registry-first`):* that design has landed, as
   [Driver registry, selection and install](https://github.com/buildwarden/buildwarden/blob/main/docs/design/driver-registry.md),
   and K5 builds it before any copy is removed. A documented manual install
   step is no longer enough for K3b. *Amended 2026-12-28
   (`program-doc-one-removal`):* K3b removes every copy, and the Go relay with
   them, in one item.
5. **`warden` finds a driver binary the way git finds a subcommand, and stays
   the orchestrator.** It keeps the session, the collector and the reporting,
   and calls the driver's commands for primitives: start the relay, create the
   environment, tear both down. Alternatives: users call driver binaries
   directly (one entry point and one configuration are worth keeping); a
   dispatcher that hands the whole build to the driver (every driver would carry
   the session and a collector, and the collector could not be chosen apart from
   the driver).
6. **The guest families are public, unstable kit packages for now.**
   `driver/linuxguest` (qemu, firecracker) and `driver/winguest` (qemu,
   hyperv) hold what drivers share because they boot the same kind of guest.
   Alternatives: a copy in each driver (the Windows guest contract would be
   defined twice and drift); their own module now (a repository and a release
   before any driver is extracted). They can be split out later with the
   executor.
7. **The executor stays with the kit for now.** The in-environment pieces
   should be split out eventually unless a strong reason against appears.
8. **The collector is specified like every other seam and must stay easy to
   split out.** Alternative collectors (streaming to cloud storage, other
   non-disk stores) are a goal for later, not for this program.
9. **Java truststore generation moves from the executor into the relay.** It
   is generic and it can be tested with the relay. The Rust relay serves JKS
   and PKCS12 from relay-core, unrecorded like `/ca.pem`; the Go relay never
   serves them. The executor writes `certs.jks` until the Go relay is retired
   with K3b, whose item has the executor fetch the file from the relay instead
   (amended 2026-12-28). *Amended 2026-12-03 (`m1-relay-foundation`):* Jeff's
   reason: the keystores are public data derived only from the CA
   certificate the relay already serves unrecorded, so they are ephemeral on
   purpose and need no parity step in the Go relay (Decision 20).
10. **The build-link contract has two classes of conformance over one
    behavioural guarantee.** The guarantee: from the build, only the relay
    answers; the host, other builds and the internet do not; nothing from an
    earlier build is visible. *By construction*: no host endpoint and a fresh
    link per build (vz, qemu after it inherits a socket pair, Hyper-V's
    per-build private switch). *By configuration*: host-owned devices, where
    the driver checks the configuration before each build (firecracker, whose
    slots are a host bridge and TAPs). Alternatives: name firecracker as an
    exception (does not work for an integrator's driver); loosen the wording
    until firecracker passes (the by-construction property is then stated
    nowhere). The class is documented with each driver and is not recorded in
    the ledger: a driver may move from one class to the other as its
    environment's features or its implementation change, and the ledger's
    metadata should not have to change when it does. *Amended 2026-12-09
    (`s3-build-link-contract`):* the guarantee and its classes are
    requirements of the driver contract (DRV-79 to DRV-83); each driver
    proves them in its own native validation, in its own item
    (`build-link-<driver>`), and there is no build-link suite or shared probe;
    each such item names the privilege its native tests need, provisioned
    once on the native machine.
11. **The relay is Linux only. It ships native binaries and minimal Linux VM
    images, each for amd64 and arm64.**
    More release forms, such as cloud images, may follow. Host mode is built
    during M3. *Amended 2026-12-23 (`program-doc-minimal-linux-vm`):* the VM
    images were to be unikernels. A minimal Linux VM holds a distribution's
    kernel, unchanged, one init program and the relay, with no shell. It takes
    the place of the Hermit unikernel and of the Linux appliance.
    Alternatives: the unikernel (smaller and quicker to start, but it needs
    carried kernel fixes for each hypervisor and runs on one core); a kernel
    of our own (smaller, but no longer a distribution's kernel, unchanged,
    which is what makes the image easy to explain and check). *Amended
    2026-12-23 (`program-doc-relay-linux-only`):* the binaries were to be
    usable at host level on every supported operating system. A driver on a
    host that is not Linux runs its relay in the minimal Linux VM, so no
    driver would use a binary for another system. Alternative: keep the Mac
    binary, tested on Jeff's Mac alone; it would be a binary nobody runs.
12. **The minimal Linux VM uses the kernel network path, shared with the OCI
    image.** Host mode uses the relay's own network stack over raw frames.
    Alternative: the relay's own stack in the VM too. It lost because a
    container runtime gives the relay a kernel interface anyway, so one path
    for every form is not available, and the VM is worth more as a form that
    does not depend on the newest code. *Amended 2026-12-23
    (`program-doc-minimal-linux-vm`):* the decision named the Linux appliance,
    which the minimal Linux VM replaces, and the unikernel beside host mode.
13. **The loop gets its own public repository**, `buildwarden-ai-workflow` or
    similar. Alternative: the sessions repository; it is private, so the queue
    and reports would stop being visible beside a public project. Work is
    both spec-first and design-first, depending on what is being implemented.
14. **Feature freeze.** Once this design is approved, all other feature
    development stops until the large majority of the program has landed.
    Queue items now on hold are not carried forward: they are closed now, and
    each goes through intake again afterwards (see **Items closed for
    re-intake**).
15. **BuildWarden carries forks of Hermit** (`hermit-kernel`, `hermit-loader`,
    `hermit-rs`). Nothing is raised with `hermit-os` until BuildWarden is
    verified fully working and performant, so there is a working example to
    point to. That point is the end of M6: every driver has adopted the Rust
    relay and the Go relay is retired. *Withdrawn 2026-12-23
    (`program-doc-minimal-linux-vm`):* the relay no longer ships a unikernel
    (Decision 11). The forks stay until `relay-unikernel-removal` has taken
    the unikernel out of the relay; Jeff then archives them, and nothing is
    raised upstream.
16. **`buildwarden-relay` goes public at M1.**
17. **An index of known drivers** lets a driver be updated on its own schedule.
    It is the program's last phase and needs its own design. *Amended
    2026-12-26 (`program-doc-registry-first`):* the index is the driver
    registry, whose design Jeff approved on 2026-12-14, and it is no longer the
    last phase: the copies' removal (K3b), and the Go relay's with it, follows
    it.

Decisions 18 and 19 are this design's.

18. **A rule changes in the item that makes it true.** This item's PR adds
    one rule, FLOW-20. Every other rule change the program needs is declared
    by the program item whose code makes the new wording true, and approved
    by name in that item's design review (FLOW-14). Alternative: change every
    rule now. It lost because `main` would contradict its own rules until
    each phase landed.
19. **No waiver of the per-item design.** An earlier draft waived it for
    move-only changes. FLOW-19 already lets a review be skipped for an item
    that changes no relationship, seam or boundary and needs no blocking
    native validation, which is what a pure move is. A move that does need
    blocking native validation gets its review.

Decision 20 is Jeff's, taken on 2026-12-03 and added by
`m1-relay-foundation` (**Amendments**).

20. **A change to the component model may ride the refactor** without a
    parity step in the Go code, provided its design shows plainly that it
    does not meaningfully alter a security boundary. The truststore is the
    first (Decision 9): it is public data derived only from the CA
    certificate the relay already serves, and unrecorded like it.

## Questions

### Blocking

None.

### Assumed

All twelve were settled in the design review of 2026-11-12. Each entry says
what was drafted and what was decided.

- **a1.** Confirmed. The collector specification is written in two parts, the
  outputs a collector stores and the inputs and signals it serves, so a
  different collector can take over the outputs later.
- **a2.** Changed. Drafted as a storage boundary inside the collector in K1.
  Decided: the collector gets no storage boundary in this program; it is
  designed with the first alternative collector.
- **a3.** Confirmed. Host mode is built for Linux first, then macOS, and for
  Windows only once a frame transport for it is designed. The Go relay
  refuses host mode on Windows, and nothing on Windows hands frames to a host
  process today. *Amended 2026-12-23 (`program-doc-relay-linux-only`):* host
  mode is on Linux alone, as the relay is (Decision 11).
- **a4.** Confirmed. The freeze exempts a fix for a regression on `main` and a
  fix for a security problem, and Jeff ends it no earlier than every driver
  runs from its own repository (wave 3's gate). *Amended 2026-12-14
  (`program-doc-driver-extraction`):* wave 4 no longer holds the pilot, and
  wave 3's gate is the closest match to Decision 14's "until the large
  majority of the program has landed".
- **a5.** Confirmed. FLOW-05's `alters_relationships` limit is raised from 1
  to 3 in `config.yaml` while the program runs; the limit of 5 features in
  progress is unchanged. *Amended 2026-11-14 (`loop-contract`):* with one
  queue for work in every repository (Decision 2), both limits are that
  queue's. FLOW-05 says which items count against each, and `loop-parallel`
  is the item that may change that.
- **a6.** Confirmed. FLOW-15's overview sweep is deferred, within a phase, to
  the phase's last item.
- **a7.** Changed. Drafted as the signed environment record naming the
  build-link class. Decided: the class is not recorded in the ledger
  (Decision 10 gives the reason).
- **a8.** Changed. Drafted as leaving the held queue items on hold until P1.
  Decided: they are closed now (see **Items closed for re-intake**).
- **a9.** Changed. Drafted as "verified fully working and performant" meaning
  the first driver's adoption of the unikernel relay. Decided: it means the
  end of M6 (Decision 15).
- **a10.** Confirmed. The specs repository is `buildwarden/buildwarden-specs`.
- **a11.** Changed. Drafted as Jeff alone creating repositories and changing
  their visibility. Decided: Jeff does, or an attended session does on his
  word in that session.
- **a12.** Confirmed with the acceptance of the Bootstrap comparison, which
  covers the program's three model changes.

## Design

### Where the program ends

| Component | Repository | Language | Holds |
|---|---|---|---|
| Relay | `buildwarden/buildwarden-relay` | Rust | `relay-core`; the Linux binaries; the minimal Linux VM images; the OCI image (amended 2026-12-23) |
| Hermit forks | `buildwarden/hermit-kernel`, `hermit-loader`, `hermit-rs` | Rust | Nothing the program uses: archived once the unikernel has left the relay (`relay-unikernel-removal`); until then, upstream plus carried commits (amended 2026-12-23) |
| Loop | `buildwarden/buildwarden-ai-workflow` (name provisional) | n/a | The Loop Contract, the queue, run reports, `wf`, skills and agents |
| Specs and conformance | `buildwarden/buildwarden-specs` (a10) | Language-neutral, plus a test harness | One specification and one black-box suite per seam |
| Kit | `buildwarden/buildwarden` | Go | `warden` (the orchestrator: session, claim client, collector hand-off), the kit's Go library for drivers, ledger reader, script translator, the book |
| Collector | With the kit for now | Go | The disk collector, behind its specification |
| Executor and guest-side pieces | With the kit for now | Go | `warden-io`; `linuxguest`, `winguest` |
| Drivers | One repository each: container, qemu, vz, hyperv, firecracker | Go | One driver, as its own binary that speaks the driver contract; the project's own are built on the kit |
| Driver registry | `buildwarden/buildwarden-registry` (K5) | Static files, and a Go tool that checks and compiles them | One entry per released build of a driver (amended 2026-12-26) |

The Go relay (`relay/`, `cmd/relay`, `tools/relay-vm`) stays in this
repository until every driver has adopted the Rust relay and the drivers' frozen
copies, which still use it, are removed (K3b). It is removed with them, in the
same item. *Amended 2026-12-26, 2026-12-28.*

### BuildWarden is a reference implementation

Every component, seam and phase of this program is designed to
GLOBAL-12. A seam standardizes an interface; no component hard-links to
BuildWarden's own releases, artifacts or verification. Where a
component's build comes from (a release, an internal mirror, a local
path, a self-built environment) and how it is verified are the
operator's configuration, and the reference drivers verify nothing by
default, not even a digest the source itself supplies. The ledger records the build's inputs and environment; what is
known about the relay or another component is unsigned metadata at
most, as trustworthy as the system around it
(`specs/build-ledger/v1.md`, **What the record proves**). A relay the
operator rebuilt or patched is as trustworthy as one BuildWarden
released. A release's published digests (seam 8) are information about
that release, never a trust root. The umbrella test's U6 checks each
program design against this.

### The seams

Every boundary between components is one of these. Seams 1 to 9 each get a
specification and a black-box conformance suite in the specs repository; seam
9's start in this repository (K1) and move there in K2. Seam 10 is a document.

| # | Seam | Between | Written today | Change in the program |
|---|---|---|---|---|
| 1 | Claim protocol (`relay-claim`) | Claimant (`warden`'s session) and relay | No | Written down. The claimant opens the connection at an endpoint the driver reports (TCP; any other transport is left out of the program, S4). *Amended 2026-12-21.* |
| 2 | Collector protocol (`collector`) | Relay and collector | A package comment in `collector/collector.go` | Written down, with a suite that runs against any collector as well as any relay (a1). |
| 3 | Relay guest API (`relay-guest-api`) | Relay and executor | No | Written down. Truststore endpoints added. |
| 4 | Ledger format and schemas (`ledger-format`) | Relay and every reader | Yes, `specs/` | Moves to the specs repository, with RELAY-05, in an item of its own (amended 2026-12-28). |
| 5 | `initialize` contract (`executor-initialize`) | Driver and executor | No | Written down. |
| 6 | Bootstrap config | `warden`'s session and executor, through the collector and the relay; the driver reports the guest OS | Code only (`bootstrap/`) | Written down. |
| 7 | Build-link contract | Driver and the isolation guarantee | No | New (Decision 10): requirements of the driver contract (seam 9); each driver proves them in its own native validation. |
| 8 | Relay release forms | Relay releases and drivers | No | New: a descriptive release manifest (files, platforms, roles, and digests as information); the native binary per platform, always released, with its launch interface; and what the relay requires of any environment. Prebuilt shapes (an OCI image, VM images) are each a versioned addition once the relay's release outputs them; a driver may instead build the relay's environment around the relay binary, a binary entry the operator lists like a shape. Where a driver's relay comes from and what is checked are the operator's configuration, nothing by default. The list of shapes is open-ended. *Amended 2026-12-23.* |
| 9 | Driver contract | `warden` and a driver binary | The four-method `driver.Driver` | New command contract: how `warden` finds a driver binary, and the required and optional commands it runs on it (describe, the build, cleanup after a dead driver, doctor, setup, images, clean, shell, a driver's own), with driver-owned configuration and the claim endpoint. A Go kit implements it; the relay source is the kit's. |
| 10 | Loop Contract | The loop and every repository it works in | Draft, outside any repository | Finished against the running loop. |

### The phases

Four tracks. The relay's milestones keep the numbers of its kickoff, which has
no M4.

**Track P, process**

| Phase | Work | Done when |
|---|---|---|
| P0 | This design, as a process item. | Jeff approves it and merges its PR. The merge starts the freeze. |
| P1 | Finish the Loop Contract against the running loop, covering spec-first and design-first work. Split `docs/development/` into project invariants and loop rules. Make the one queue work across repositories: items that run side by side where FLOW-05 lets them, items a native machine leads from their first step, and `wf`'s gates and checks in a second repository. Then move the queue, `wf`, the skills and the agents to the loop repository. The items, in order, are `loop-contract`, `alters-slot`, `loop-parallel`, `loop-native-lead`, `loop-repository` and, last, the move. | One item in this repository and one item in the relay repository each complete from the one queue in the loop repository. |

**Track S, seams**

| Phase | Work | Done when |
|---|---|---|
| S1 | Create the specs repository. Write seams 1, 2, 3, 5 and 6. Build the conformance harness so it runs against any relay binary or image, and against any collector. Link the book and the specs both ways. Fill `seams` in `tools/tier1/rules.yaml`. | The suites pass against the Go relay and the disk collector. |
| S2 | Folded into M5 (Decision 9). | M5's done-when. |
| S3 | The build-link guarantee in the driver contract: the guarantee; the two classes and how a driver declares its class; what a by-configuration driver checks before each build; and what each driver's own native validation must prove. Each driver's own item (`build-link-<driver>`) applies them. | The driver contract states them. |
| S4 | Left out of the program. K1 absorbed most of it: `warden` claims at an endpoint the driver reports. The rest, a claim endpoint that is not TCP, is scoped only when a supported driver needs it or a feature request is filed. *Amended 2026-12-21.* | Nothing: no phase waits for it. *Amended 2026-12-21.* |

**Track K, kit and drivers**

| Phase | Work | Done when |
|---|---|---|
| K1 | The driver command contract, its conformance suite and the kit, including the relay source. `warden` runs a driver binary; the container driver is one, and every driver's build runs through `warden`'s build sequence. | An unmodified `warden` runs a driver it was not built with, and the suite passes against the container driver. |
| K2 | Every driver but Hyper-V (K3) converts to a binary where it is not one (qemu, firecracker) and moves to its own repository in one step, onto that repository's `program/componentization`, one item each: `extract-container`, `extract-qemu`, `extract-vz`, `extract-firecracker`, side by side with each other and with K3. The driver specification and suite move to the specs repository. *Amended 2026-12-14.* | Each of the four passes the driver suite and its native validation from its own repository, and an unmodified `warden` runs each as a separate binary. *Amended 2026-12-14.* |
| K3 | `extract-hyperv`, the pilot: convert the Hyper-V driver to a binary in `buildwarden/buildwarden-driver-hyperv`, converting and moving in one step, with its privileged service a separately versioned binary in that repository. It runs side by side with K2's four, and none waits for it. The driver linked into `warden` stays, frozen, until K3b removes it. *Amended 2026-12-14.* | It passes native validation from its own repository. |
| K3b | Remove every driver's frozen copy from `buildwarden/buildwarden`, the linked ones (qemu, firecracker, hyperv) and the in-tree binaries (container, vz) alike, and the Go relay they run, in one item (`old-drivers-removal`), once K5 has every driver installed from the registry on its native machine, so that what is removed is code nothing runs. The same item has the executor fetch the Java truststore from the relay in place of writing it, and reorganizes the code that is left. *Amended 2026-12-14, 2026-12-26, 2026-12-28.* | `warden` links no driver and `buildwarden/buildwarden` builds none, each driver is installed from the registry, and `buildwarden/buildwarden` holds the kit, the collector, the executor, `warden` and the book. *Amended 2026-12-14, 2026-12-26, 2026-12-28.* |
| K4 | Folded into K2 and K3: each driver moves in its own extraction. *Amended 2026-12-14.* | K2's and K3's done-when; what `buildwarden/buildwarden` then holds is K3b's. *Amended 2026-12-14.* |
| K5 | The driver registry and every driver's adoption of it, as [its design](https://github.com/buildwarden/buildwarden/blob/main/docs/design/driver-registry.md) says, steps 1 to 6: guest specs, the new `describe` fields and selection; the explicit build input; the container driver as `finch`, `podman` and `docker`; the registry's conformance check; `warden driver install`; the published registry, each driver's release workflow that submits its entries to it, and `install = "auto"`. It starts by bringing that design and the registry's specification from `main` onto the program trunks. Three things that design leaves out come with it: each driver becomes one self-contained file; vz's releases are built and signed on Jeff's Mac and uploaded in an attended step; and a frozen copy no longer counts as installed. A `warden` that is itself a pre-release may pick a pre-release driver as the newest, and any other `warden` never does; the registry's specification (REG-32) changes to say so. The relay's own registry, the design's step 7, is not in the program. *Amended 2026-12-26.* | On each driver's native machine, a `warden` with no driver installed selects that driver, fetches it from the published registry and builds with it; and `warden` can report and fetch a newer release of one driver. *Amended 2026-12-26.* |

**Track R, relay** (items in the one queue that name the relay repository, once P1 lets the queue hold them)

| Milestone | Work |
|---|---|
| M0 | VZ spike. Done: Hermit boots under VZ on the forks; the relay has two NICs, with the build link as a socket pair and the host reached over vsock. |
| M1 | Workspace (relay-core, relay-native, relay-hermit, xtask), the relay's invariants enforced, hardened CI, a loop profile and a conformance hook. Reproducible image tooling moves to the milestone that first builds a real image, following seam 8. The repository went public on 2026-12-02. |
| M2 core | `m2-relay-core`: `relay-core` and `relay-native` over the kernel path, in vm and container mode, and the OCI image. UDP and DNS on the build link. |
| M2 appliance | `m2-relay-appliance`: the qemu appliance and the VM-image launcher. |
| M3 | Host mode over the frame path, on Linux alone (a3), and the minimal Linux VM on qemu, amd64 and arm64, in the appliance's place (`relay-minimal-vm`). The Hermit unikernel on qemu, built first with throughput measured, stays until `relay-unikernel-removal` takes it out. Follow-on items, each after `relay-minimal-vm` and none of them in wave 3's gate: `minimal-vm-vz`, `minimal-vm-firecracker-vz` (firecracker alone), `minimal-vm-hyperv` (the same files as a UEFI boot disk), `relay-shape-linux-vm` (the image specified as a release shape and published with each relay release) and `relay-unikernel-removal`. Beside them `relay-linux-only` takes the Mac binary, its release job and the Mac-only code out of the relay. *Amended 2026-12-23.* |
| M5 | Truststore endpoints, JKS and PKCS12: specified first in buildwarden-specs, then served by relay-core, unrecorded, with integration tests against keytool. It absorbs S2. |
| M6 | Reconciliation: one "adopt relay version X" item per driver, each an item in the one queue that names that driver's repository, in which the Rust relay's release becomes the driver's default relay source (a default, not a preferred source: GLOBAL-12). qemu, vz, firecracker and hyperv adopt the released minimal Linux VM image directly, each once a release carries what its hypervisor boots; container uses the relay binary, its binary entry, and can go first. The Go relay is retired by K3b's item, and `cmd/warden-io/jks.go` with it: the executor fetches `certs.jks` from the relay. Any other shape is adopted driver by driver afterwards. With it, `driver-forwards-upstream-ca`: each driver sends `upstream_ca_certs`, and `upstream_dns` for container. *Amended 2026-12-23, 2026-12-26, 2026-12-28.* |

**Order**

| Wave | Runs together | Gate |
|---|---|---|
| 0 | The queue drain, then P0 | P0 merged; the freeze starts |
| 1 | P1, S1, M1 | The one queue works across repositories; suites pass on the Go relay |
| 2 | S3, K1, M2 | `warden` runs a driver binary; the suite passes |
| 3 | K2 and K3, the five extractions side by side, each driver's `build-link-<driver>` after its own extraction; M3 to `relay-minimal-vm` (amended 2026-12-14, 2026-12-21, 2026-12-23) | Every driver runs as a binary from its own repository and proves the build-link guarantee there; the minimal Linux VM on qemu, and host mode, pass the suites (amended 2026-12-14, 2026-12-23) |
| 4 | M5 (amended 2026-12-14) | The Rust relay serves the truststores (amended 2026-12-14) |
| 5 | M6 per driver; beside it, M3's follow-on items (amended 2026-12-14, 2026-12-23) | Every driver runs the Rust relay from its own repository (amended 2026-12-26) |
| 6 | K5 (amended 2026-12-26) | Every driver is installed from the published registry on its native machine (amended 2026-12-26) |
| 7 | K3b, one item for every driver and the Go relay (added 2026-12-26, amended 2026-12-28) | `warden` links no driver, `buildwarden/buildwarden` builds none, and the Go relay is retired |

What sets the order: S1 comes before M1's real work, because the relay has no
written target until then. K1 does not depend on the relay and can start as
soon as P0 merges. Its specification and suite start in this repository and
move to the specs repository in K2. *Amended 2026-12-14
(`program-doc-driver-extraction`):* P1 comes before K2 and K3, because a
second repository needs a loop that spans repositories. `driver-loop-profiles`
lands before any extraction, so each is gated by its repository's profile
from its first build. Each driver's items run in its own repository in the
order `extract-<driver>`, `build-link-<driver>`, its M6 adoption, and a
driver waits for no other driver. K3b and each driver's registry and install
publishing have no wave: each is a later step per driver, once the
driver-management design lands. *Amended 2026-12-23
(`program-doc-minimal-linux-vm`):* wave 3 ends when `relay-minimal-vm` has
merged. The M6 adoptions of qemu, vz, firecracker and hyperv wait for
`relay-shape-linux-vm`, and those of vz, firecracker and hyperv for their
hypervisor's item too (`minimal-vm-vz`, `minimal-vm-firecracker-vz`,
`minimal-vm-hyperv`); container's waits for none of these. *Amended
2026-12-23 (`program-doc-relay-linux-only`):* vz's, `vz-relay-vm`, waits for
`relay-refuses-self-dial` too, so that a build cannot reach the Mac's
services or its LAN through the relay, and for `kit-relay-release`, which
fetches the image from a release. *Amended 2026-12-26
(`program-doc-registry-first`):* K5 comes before K3b. K5's
items need not wait for wave 5 as a whole: only the ones that change the
Firecracker or the Hyper-V driver wait for that driver's M6 adoption. K3b and
registry and install publishing therefore have a wave now. *Amended 2026-12-28
(`program-doc-one-removal`):* K3b is one item, which waits for K5's done-when
for every driver and retires the Go relay in the same change, because only the
frozen copies still run it.

**Later, not scheduled.** The program's job is to leave each of these easy:
alternative collectors and a collector repository (seam 2; the collector's
storage boundary is designed with the first of them), among them a shared local
or remote collector with a session token per build and a client-facing side for
opening a session, supplying inputs, watching console and status, and fetching
outputs; the executor
and guest families in their own repository (seams 3, 5 and 6); more relay
shapes such as cloud images, and the drivers' adoption of each shape beyond
M6's (seam 8). *Amended 2026-12-23.*

### How program items run

Each phase is one or more queue items, filed through intake after this item
merges. Every one has its own design, written from the template, with this
document in `related`; that is what makes it a *program item* (FLOW-20). A
phase that touches a seam changes the seam's specification first, then the
code (Decision 13). FLOW-19 decides, as for any item, whether its review can
be skipped.

Program items run in the one queue, which is on this repository's `workflow`
branch until P1's last item moves it to the loop repository. Until P1 lands
they run under the rules as they are, plus FLOW-20. Until P1 makes the queue
work across repositories, the queue's tools work in this repository only: an
item that works in another repository says so in its design, and the relay's
milestones are worked outside the queue.

New repositories (the loop, the specs, one per driver) are created, and
`buildwarden-relay` is made public, by Jeff, or by an attended session on his
word in that session (a11).

### Items closed for re-intake

Six queue items were on hold when this design was reviewed. They are removed
from the queue now and go through intake again after the freeze (Decision
14). Their queue files, with each item's source text, questions and history,
are on the `workflow` branch at `1a2252f` (`git show 1a2252f:queue/<item>.yaml`).
No remote branch is deleted.

| Item | Phase when closed | Branch on the remote | Design |
|---|---|---|---|
| `baked-asset-staleness` | 2, Plan | `feat/baked-asset-staleness` (`f68a8b1`) | On the branch, with assumptions a1 to a7 unreviewed |
| `relay-host-subnet-claim-only` | 0, not started | none | none |
| `relay-init-dhcp-mask-default` | 0, not started | none | none |
| `vz-ipsw-latest-reuse` | 0, not started | none | none |
| `cross-driver-image-update` | 0, not started | none | none |
| `security-suite` | 2, Plan | `feat/security-suite` (`e05df23`) | On the branch, narrowed, awaiting its design review |

`security-suite` is still named by `docs/development/README.md` (deep-dive
#1), by the SEC-02, SEC-06 and SEC-08 owners in `tools/tier1/rules.yaml`,
and by two entries in the native-gap backlog. Those pointers are stale until
it is re-intaken; they are left as they are.

### Rule changes the program will make

Listed for direction. None is approved by name here; each is declared and
approved in the design of the item shown (Decision 18).

| Rule | Change | Item |
|---|---|---|
| GLOBAL-08 | The driver contract (the commands `warden` runs on a driver binary) becomes a supported seam, unstable before 1.0. The seam list gains the truststore endpoints and the build-link contract. | K1; M5, S3 for their seams |
| BOOT-02, BOOT-05, the `bootstrap.md` mapping | As in the Bootstrap comparison; BOOT-02 as in K1's own comparison. | K1; M5; S3 |
| RELAY-04 | Three-mode parity is restated for the Rust relay's native binary in each mode, its shapes, and its two network paths. | M6 |
| RELAY-01 to RELAY-08 | Move to the relay repository, restated where they describe Go internals. RELAY-05 moves to the specs repository with the ledger format (seam 4), later. *Amended 2026-12-28.* | K3b; seam 4's item |
| TEST-05 | Contract tests for the seams become the specs repository's suites. | S1; K1 for the driver suite |
| ORCH-01 | Driver parity is held by the driver contract and its suite. | K1 |
| ORCH-02 | `warden` stages and records inputs; a driver alters none. | K1 |
| ORCH-04 | A driver tears down when its input ends; `reap` reaches what a killed driver left. | K1 |
| UX-01, UX-03 | Enforcement only: tier 1 also reads the flags and keys the bundled drivers declare. | K1 |
| ORCH-03 | The same enforcement change; and one paragraph and a clause: a driver reads its own flags and keys, with the same precedence. | K1 |
| PROFILE-01 | The profile names the driver contract's specification, its suite and its CI job, the surface the drivers declare, and what `interface` stands for. | K1 |
| FLOW-*, LINT-* | Become the Loop Contract's detail, in place, and move with it to the loop repository in P1's last item. The FLOW rules that one queue changes are amended by P1's later items, each declaring its own. | P1 |
| FLOW-20 | Retired. | A process item, when Jeff ends the program |

### Risks

- **Two relays until K3b**, which removes the Go relay (amended 2026-12-28).
  Every seam change lands twice. The freeze keeps other seam changes out.
- **Three Hermit forks with deliberate deviations**, such as fail-closed
  entropy, that will not go upstream. The risk ends when
  `relay-unikernel-removal` merges. *Amended 2026-12-23.*
- **Unproven in the Rust relay:** UDP and DNS on the build link, and
  throughput on the frame path. *Amended 2026-12-23.*
- **The minimal Linux VM is proven on linux-kvm alone**, as a prototype under
  qemu. arm64, firecracker, vz and Hyper-V are each for the item that adds
  them to prove. *Added 2026-12-23.*
- **What firecracker's unprivileged per-build preflight can check** of its
  slot configuration is settled by DRV-82: the preflight checks what the
  build can see, and `doctor` as root checks the rest. S3 defines the rule;
  `build-link-firecracker` applies it.
- **P1 pauses the loop** while the queue moves.
- **One person merges in every repository.**
- **A command contract** has to be kept usable for integrators, and is a second
  protocol to version beside the kit's Go API.

*Amended 2026-12-14 (`program-doc-driver-extraction`):* three risks added.

- **Frozen copies until K3b**, which since 2026-12-26 waits for K5. A copy
  left in `buildwarden/buildwarden` gets no fixes, security fixes included,
  until it is removed. Until K5 stops counting a copy as installed,
  `install.sh` installs the frozen container binary beside `warden`, and
  `warden` runs a linked copy when no binary of that name is on `PATH` or
  beside it; from then until K3b the copies are code that nothing runs. A fix
  lands only in the driver's repository and reaches a user only through its
  binary.
- **A driver is proven only with a `warden` at its kit pin.** Its validation
  builds both at that commit; nothing shows that a `warden` at another commit
  runs it.
- **The Linux cases wait for a machine.** Linux qemu, a native Linux
  container runtime and a firewalld KVM host go to the dedicated cloud Linux
  machine Jeff is setting up, not WSL2, and are not run until it serves them.

## Defaults and overrides

None. This item changes no behaviour. The defaults the program will add are
settled in the designs of the items that add them: which driver `warden` picks
when none is named and how it finds a driver binary (K1),
which relay shapes and binary entries each driver prefers, in order and with no
implicit fallback (an environment built around a binary is an entry listed like
a shape), where its relay comes from, and what is checked (nothing by default),
and how each is set (seam 8's item, M6),
and where a driver's own configuration lives (K1).

## Cross-driver impact

This item's PR changes no driver. *Amended 2026-12-14
(`program-doc-driver-extraction`):* across the program every driver is
touched the same way: its build runs through `warden`'s build sequence (K1); it becomes a binary that
speaks the driver contract and moves to its own repository, converting there
where it is not a binary yet (K2 for container, qemu, vz and firecracker; K3
for hyperv); it declares its build-link class and proves it there (S3,
`build-link-<driver>`); it reports its claim endpoint (K1); it adopts the
Rust relay (M6); and it leaves a frozen copy in `buildwarden/buildwarden`
that a later step removes (K3b). No driver becomes an importable Go module
(Decision 4). What differs by driver:

| Driver | Build-link class | Relay form (amended 2026-12-23) | Other |
|---|---|---|---|
| container | By configuration (a host-owned bridge; the driver contract's requirements say "the build environment", which covers it) | The relay binary at M6; the OCI image may follow | |
| qemu | By construction, once it inherits a socket pair in place of the named `vlan.sock` | The minimal Linux VM, at M6 | Uses `linuxguest` and `winguest` |
| vz | By construction (socket pair) | The minimal Linux VM, in a second VM, at M6 | The relay moves from a host process to a VM (amended 2026-12-23) |
| hyperv | By construction (a private switch per build) | The minimal Linux VM, as a boot disk, at M6 | The pilot: converted to a binary in its own repository (K3), built for Windows only; uses `winguest` (amended 2026-12-14) |
| firecracker | By configuration (durable bridge and TAP slots) | The minimal Linux VM, at M6 | Uses `linuxguest` |

At M6 qemu, vz, firecracker and hyperv adopt the released minimal Linux VM
image directly, and container uses the relay binary, its binary entry. Which
other shapes a driver adopts later, and in what order of preference, is its own
decision; for those the column is what the relay's milestones are built to
allow. *Amended 2026-12-23.*

## Bootstrap comparison

Required because the program changes the model in three places (BOOT-07).
The review must accept this section explicitly (a12). The edits to
`bootstrap.md` are made later, by the items named, each declaring its
`rule_changes` with the wording agreed here.

### Current model

The diagram in [`bootstrap.md`](../development/bootstrap.md), unchanged on
`main`. The lines that matter here:

```
  (2) deliver the executor ----------------->  warden-io + a launcher
      per build, version-matched

                                                 |-- GET  /ca.pem         trust
                                                 |-- GET  /bootstrap      trust policy
                                                 |-- baseline, derived from the CA
                                                 |     by initialize itself
```

### Proposed model

```
  (2) deliver the executor ----------------->  warden-io + a launcher
      per build, the driver's version

                                                 |-- GET  /ca.pem         trust
                                                 |-- GET  /bootstrap      trust policy
                                                 |-- GET  the Java truststores (JKS, PKCS12),
                                                 |     generated by the relay from its CA
                                                 |-- baseline: installs the CA and the
                                                 |     truststores, sets the build-system
                                                 |     integrations
```

Everything else in the diagram stands. The per-driver mapping gains, in
column (1), the build-link class of each row.

### Per invariant

| Invariant | Current | Proposed | Per-driver effect | Item |
|---|---|---|---|---|
| BOOT-01 isolation precedes execution | "Topological isolation satisfies this by construction." Firecracker's row already describes isolation that rests on host configuration. | The requirement is unchanged. The rule refers to the build-link contract, and each mapping row names its class. | firecracker and container are named by-configuration; the others by-construction. qemu changes its link to an inherited socket pair. | S3 |
| BOOT-02 the executor is the only out-of-band input | "It is delivered per build and matches the orchestrator's version." | It is delivered per build by the driver and matches the version of the driver that delivers it. The relay is versioned separately; the executor and the relay agree through the relay guest API's version. | None in what is delivered. Each driver binary carries its own executor version. D2 (vz) is unchanged. | K1 (its own comparison) |
| BOOT-03 one start, then hands off | As written | Unchanged | None | |
| BOOT-04 build inputs come from the relay | CA, script and context fetched by the executor | Unchanged | None | |
| BOOT-05 setup is the executor's domain | The baseline, the Java truststore included, is "derived from the CA" by `initialize`. "The orchestrator generates no setup material." "The guest runs no setup code it did not ship with." | `initialize` still applies the baseline. The Java truststores are fetched from the relay, which generates them from its CA. The orchestrator still generates no setup material, and the guest still runs no setup code it did not ship with: a truststore is data. | Every driver alike; the change is in the relay and the executor. | M5 |
| BOOT-06 images carry hooks, not content | As written | Unchanged | None | |

The vz row's wording does not change when its relay moves into a VM at M6:
"one socketpair NIC to the relay" describes both.
*Amended 2026-12-23.*

### Gains

- One implementation of truststore generation, tested with the relay, where
  Java keystore formats are easy to get subtly wrong.
- The relay can be released on its own schedule without the executor having
  to match it build for build.
- Isolation that rests on configuration is named as such, per driver, where a
  reviewer can see it.

### Costs

- The relay gains code that builds keystores from its CA. It is new code on
  the environment-relay boundary (Security note).
- The executor depends on one more relay endpoint, so a relay that lacks it
  fails the build. The relay guest API's version has to say so.
- Version skew between a driver's executor and the relay becomes possible,
  where today they are built together. The conformance suites are what keeps
  them honest.

## Rule changes

### FLOW-20 (add), `docs/development/process.md`

**Why:** the freeze, the one raised limit and the two relaxations are
decisions that bind every worker and every intake for months. They belong in
the rulebook, where the loop reads them, and in one rule that can be retired
whole when the program ends.

**Current wording:** none; `process.md` ends at FLOW-19.

**Proposed wording:**

> ### FLOW-20 — The componentization program has the queue to itself
>
> **Severity:** MUST
> **Check:** agent-judgment
>
> The componentization program is the work set out in
> [`componentization`](../design/componentization.md): the relay, the
> drivers, the kit, the specs and the loop become separate components coupled
> through written seams. A *program item* is a queue item whose design lists
> that design in `related`. While this rule stands:
>
> - **Freeze.** Intake files a new item that is not a program item on hold,
>   with a blocking question only the human answers, so the loop takes none
>   of its steps. Two kinds of item are exempt: a fix for a regression on
>   `main` (FLOW-09) and a fix for a security problem.
> - **Limit.** FLOW-05's limit on features past Design that declare
>   `alters_relationships: true` is the value the human sets in the workflow
>   branch's `config.yaml`, which may be above 1. The limit of 5 features in
>   progress stands.
> - **Moves.** A program item whose change only moves code between packages,
>   modules or repositories, with no change in behaviour, says so in its
>   design. Where the move trips a path-coupling check, it carries a
>   `Tier1-Allow` trailer whose reason names this rule (LINT-05). Review
>   judges that the change is only a move.
> - **Overview.** A program item may leave FLOW-15's overview sweep to the
>   last item of its phase, which the phase's designs name.
>
> Nothing else is relaxed. GLOBAL-06, the BOOT rules, the relay's ledger and
> key rules (RELAY-01 to RELAY-03), FLOW-08, FLOW-14, FLOW-18 and FLOW-19
> apply to program items as written.
>
> The human ends the program with a process item that retires this rule.
>
> The agent part: intake and the design review judge whether an item is a
> program item or exempt.

**Severity and check:** new; MUST and agent-judgment. No enforcement change:
the freeze works through the existing blocking-question hold, the limit
through the existing `config.yaml` value, and suppression through the
existing trailer.

## Security note

**Boundary:** environment to relay, declared for the program as a whole. This
item's own PR changes rules and documentation only.

**How the posture changes across the program:**

- **Truststore generation moves into the relay** (M5). The Rust relay builds
  JKS and PKCS12 keystores from the CA certificate it already serves at
  `ca.pem`, and serves them unrecorded like it; the Go relay never serves
  them. They hold a public certificate and no key. The route is
  unauthenticated, as `ca.pem` is, and the keystore password stays the fixed
  public value Java tooling expects.
- **The relay is rewritten in Rust and gains release forms** (M1 to M6). Every
  change to the relay is high-severity under GLOBAL-06. The conformance suites
  from S1 are the check that the new relay behaves as the old one at its
  seams; RELAY-01 to RELAY-03 are not relaxed.
- **The minimal Linux VM runs on a distribution's kernel, unchanged**
  (Decision 11): Alpine's, of a pinned release. Beside it the image holds the
  kernel modules it loads, the relay and one init program, in Rust with no
  unsafe code, and no shell or other program. The init sets the appliance's
  firewall rules over netlink. A manifest names the kernel's version and every
  file with its size, checksum and origin. *Amended 2026-12-23.*
- **The unikernel runs on carried forks of Hermit** (Decision 15), including
  an entropy source that refuses to boot without a hardware random device,
  until `relay-unikernel-removal` takes it out of the relay. No driver adopts
  it. *Amended 2026-12-23.*
- **The build-link contract** (S3) touches the host-to-environment boundary
  too. It weakens nothing: S3 states today's guarantee as requirements of the
  driver contract (DRV-79 to DRV-83), and each driver's own item proves it in
  native validation and states which of its configurations rest on host
  configuration.
- **`warden` fetches a missing driver by default** (K5), says so first, and
  runs it with the host user's privileges. The registry it reads is a default
  the operator can replace or turn off, and a digest its entry gives is
  enforced. *Added 2026-12-26.*
- **Drivers from outside the project** (K1 onward) run with the host user's
  privileges like any driver. `warden` runs whichever binary of that name it
  finds, and records it; it cannot make an integrator's driver safe. The
  driver suite, and the driver's own validation of the build-link guarantee
  (DRV-83), are what an integrator runs to show theirs is.

**What the TEST-08 suite should exercise:** for M5, that the served keystores
contain exactly the relay's CA and that the ledger does not record them; for
S3, the cases the driver contract defines (DRV-83), which each driver's own
item runs from inside the build (the relay answers; the host, another build
and the internet do not; nothing persists between builds); for M6, the
existing relay cases against each release form.

## Validation plan

This item: `make lint` (tier 1's rule index and design front-matter checks)
and `make test` on the branch. It changes no code, so there is no native
validation and no tier-2 gap.

The program: each seam's conformance suite is the validation of that seam,
run against the Go relay first and against each Rust release form as it
appears. The driver suite, and each driver's own native validation of the
build-link guarantee (DRV-83), validate each driver. Every
program item's design states its own tiers and native hosts (FLOW-09); the
gates in the order table are the points at which a wave's validation must be
complete.

## Implementation plan

For this item's PR (process phase 2):

1. Add FLOW-20 to `docs/development/process.md` with the approved wording
   (FLOW-14, LINT-01).
2. `.claude/skills/workflow-intake/SKILL.md`: step 3 cites FLOW-20 for an
   item that is not a program item (FLOW-14: skills cite, not restate).
3. `AGENTS.md`: a row in "Where things are" pointing to this design.
4. Archive this design on the branch with its summary (FLOW-12), and open the
   PR.

After the merge, in an attended session and outside the PR: set
`limits.alters_relationships` to 3 in the workflow branch's `config.yaml`
(a5),
and file P1, S1 and K1 through intake.

## Design review

- **r1, 2026-11-12: approved at `530beda`** (Jeff; read at `612b837`, page
  https://claude.ai/artifact/DPiTkfmfoMxKmsggAGeJSd). The Bootstrap
  comparison accepted for all three model changes (BOOT-07), and the Security
  note acknowledged (GLOBAL-06). Assumptions a1, a3, a4, a5, a6 and a10
  confirmed as drafted; a12 confirmed with the comparison. Folded in at
  `530beda`, by Jeff's word in the sitting: a2, no storage boundary for the
  collector in this program; a7, the build-link class is not recorded in the
  ledger, because a driver may change class as its environment or
  implementation changes; a8, the held queue items are closed now, with
  `security-suite` included on a separate question that named its stale
  pointers; a9, contact with `hermit-os` waits for the end of M6; a11, an
  attended session may create repositories or change visibility on Jeff's
  word in that session.
- **rule change FLOW-20 approved at `530beda`**, as worded under **Rule
  changes**.

## Amendments

**2026-11-14, by `loop-contract`**, approved in its design review. Jeff chose
one queue for work in every repository in place of a queue per component. The
loop repository of Decision 13 stands, and the move to it is P1's last item.
Amended in place: Problem point 3; Decision 2; a5; seam 10; the P1 row; the
heading of Track R; the M6 row; the wave-1 gate; the second paragraph of
**How program items run**; the FLOW and LINT row of **Rule changes the program
will make**; three sentences of the **Archive summary**. The wording each had
is in [`loop-contract`](loop-contract.md), under **Amendments to the umbrella
design**. FLOW-20 as quoted under **Rule changes** is the record of what was
approved on 2026-11-12 and is not amended.

**2026-11-15, by `seam-specs`**, approved in its design review. Jeff placed the
ledger format's move to the specs repository at M6, with RELAY-01 to RELAY-08
(its a1). Amended in place: seam 4's row of **The seams**; the RELAY-01 to
RELAY-08 row and the RELAY-05 and TEST-05 row of **Rule changes the program
will make**. The wording each had is in [`seam-specs`](seam-specs.md), under
**Amendments to the umbrella design**.

**2026-11-15, by `driver-contract` (K1)**, approved in its design review.
Decisions 4 and 5, seams 1, 6 and 9 and the K1, K2 and S4 rows were reworded,
and the sentences that follow from them. The wording each had is in
[`driver-contract`](driver-contract.md), under **Amendments to the umbrella
design**.

**2026-11-28, by `reference-implementation`**, approved in its design review.
Added the subsection **BuildWarden is a reference implementation** under
Design. Nothing amended in place.

**2026-11-30, by `relay-release-forms-spec`**, approved in its design review.
Seam 8's row, the M6 row, the Cross-driver table's relay column, and the
sentences that follow from them were reworded. The wording each had is in
[`relay-release-forms-spec`](relay-release-forms-spec.md), under **Amendments
to the umbrella design**.

**2026-12-03, by `m1-relay-foundation`**, approved in its design review.
Jeff folded S2 into M5: the truststore is specified first, then served by the
Rust relay from relay-core, unrecorded; the Go relay never serves it, and the
executor's `jks.go` goes with the Go relay at the end of M6. He also made a
program-wide principle of it, Decision 20. M1 itself was narrowed to the
relay repository's foundation, image tooling moving to the first real image.
Added: Decision 20. Amended in place: Decision 9; the S2, M1, M5 and M6 rows;
wave 2 of **Order**; the GLOBAL-08 and BOOT-02/BOOT-05 rows of **Rule changes
the program will make**; the BOOT-05 row of the Bootstrap comparison; the
first bullet of **Gains** and the last of **Costs**, removed; the truststore
bullet and the TEST-08 paragraph of the **Security note**. The wording each
had is in git history. This entry does not amend the **Archive summary**.

**2026-12-09, by `s3-build-link-contract` (S3)**, approved in its design
review. The build-link guarantee became requirements of the driver contract
(DRV-79 to DRV-83), which each driver proves in its own item, with no
build-link suite or shared probe. Decision 10 gained a closing sentence and
lost nothing. Amended in place, with the wording each had:

- Seam 7's row of **The seams**, its change: "New (Decision 10). One shared
  suite proves the guarantee on every driver."
- The S3 row: "The build-link contract and its suite. Each driver declares
  its class.", done when "The suite passes on every driver."
- The risk on firecracker's preflight: "... of its slot configuration is not
  yet known; `doctor` checks the rules as root. S3 has to settle it for the
  by-configuration class."
- The Cross-driver container row's class: "By configuration (a host-owned
  bridge; S3 decides how the contract's "build VM" wording covers it)".
- The **Security note**'s build-link bullet: "It weakens nothing: it states
  today's guarantee as behaviour, tests it on every driver, and names which
  drivers rest on host configuration."; its last sentence on drivers from
  outside the project: "The build-link suite and the driver suite are what an
  integrator runs to show theirs is."; and the TEST-08 paragraph's S3 part:
  "for S3, the contract's cases from inside the build on every driver".
- **Validation plan**: "The driver suite and the build-link suite validate
  each driver."
- The **Archive summary**'s bullet on the build-link class: "S3 settles the
  classes, including Hyper-V's durable slots (**Consolidation**), how the
  contract's wording covers the container driver, and what firecracker's
  unprivileged preflight can check."

The **Consolidation** entries stay as reviewed.

**2026-12-11, by `program-doc-hyperv-pilot`**, on decisions Jeff took that
day. Drivers are standalone binaries, not importable Go modules, built only
for the systems they can run on. The Hyper-V driver is the pilot: it is
converted in `buildwarden/buildwarden-driver-hyperv`, converting and moving in
one step, and its removal from `buildwarden/buildwarden` is a distinct, later
step. The document is reworded for Hyper-V only; the path for qemu and
firecracker, and vz's future, is decided after the pilot. Added: the K3b row.
Decision 4 gained its second sentence and its closing amendment. Amended in
place, with the wording each had:

- Decision 4's heading: "... through a written command contract, then
  separate modules, then separate repositories."; and its last sentence:
  "Hyper-V is extracted first as the pilot."
- The K2 row: "Each VM driver becomes a binary and adopts the relay source;
  then every driver becomes its own Go module in-tree. `warden` links no
  driver. The driver specification and suite move to the specs repository. A
  tier-1 check limits each driver to the kit's public packages.", done when
  "The check and the suite pass for all five, and `warden` runs each driver as
  a separate binary."
- The K3 row: "Extract the Hyper-V driver as the pilot.", done when "It
  releases from its own repository and passes native validation there."
- Wave 3's gate: "Modules isolated; unikernel and host mode pass the suites".
- The last sentence of **Order**'s closing paragraph: "... K1's for the
  container driver, and K2's adoption of it for the four VM drivers."
- **Cross-driver impact**: "(K1 for container, K2 for the rest) and a module
  (K2)"; and the hyperv row's last column: "The pilot extraction; uses
  `winguest`".

This entry does not amend the **Archive summary**, which records Decision 4
as it was approved.

**2026-12-14, by `program-doc-driver-extraction`**, on decisions Jeff took
that day. Every driver converts to a binary where it is not one yet and moves
to its own repository in one step, as the Hyper-V pilot does, and the five
move in parallel: K2 and K4 fold into one `extract-<driver>` item per driver,
followed by its `build-link-<driver>`. A driver repository pins the kit by
commit (relaxed pinning); the copy each driver leaves in
`buildwarden/buildwarden` is frozen, with no fixes, security fixes included,
until K3b, generalized to every driver, removes it; registry and install
publishing is a later step per driver; the tier-1 public-packages check is
dropped, moot for a driver that has left. a4's freeze anchors on every driver
running from its own repository (q1). Added: a closing amendment to Decision
4, one sentence to Decision 2, and three **Risks**. Amended in place, with
the wording each had:

- Decision 4's 2026-12-11 amendment: "the linked driver stays frozen until
  the standalone binary passes native validation"; and its last sentence:
  "The path for qemu and firecracker, and what becomes of the in-tree vz
  binary, is decided after the pilot."
- a4: "... and Jeff ends it no earlier than the pilot driver's release (wave
  4)."
- The K2 row: "The VM drivers other than Hyper-V (K3) run as binaries on the
  relay source. vz stays the in-tree binary it now is. For qemu and
  firecracker the path, a binary in `buildwarden/buildwarden` first or
  converted and moved in one step as Hyper-V is, is decided after the pilot,
  and so is vz's future. The driver specification and suite move to the specs
  repository. A tier-1 check limits each driver to the kit's public packages;
  it cannot apply in-tree to a driver that has left.", done when "The suite
  passes for vz, qemu and firecracker, the check passes for each driver still
  in-tree, and `warden` runs each of the three as a separate binary."
- The K3 row: "The pilot: convert the Hyper-V driver ... in that repository.
  The driver linked into `warden` stays, frozen."
- The K3b row: "Remove the linked Hyper-V driver from
  `buildwarden/buildwarden`. A distinct step, scoped once K3 is done, with the
  driver-management design it depends on: at least a documented install step,
  at most the driver index (K5).", done when "`warden` links no Hyper-V
  driver, and the standalone one is installed as that design says."
- The K4 row: "Extract the remaining drivers.", done when "This repository
  holds the kit, the collector, the executor, `warden` and the book."
- **Order**, waves 3 to 5: "3 | K2, M3, S4 | VM drivers run as binaries;
  unikernel and host mode pass the suites"; "4 | K3, M5 | Pilot driver
  released"; "5 | M6 per driver, K4 | Go relay retired".
- **Order**'s closing paragraph: "P1 comes before K3, because a second
  repository needs a loop that spans repositories." and "M6 needs the relay
  source, not repository extraction: K1's for the container driver, and its
  adoption by each VM driver as it becomes a binary (K2; K3 for Hyper-V). K3
  does not wait for K2: the Hyper-V driver is converted in its own
  repository, and what K2 does for qemu and firecracker is decided after it.
  K3b has no wave: it is scoped when K3 is done."
- **Cross-driver impact**: "it becomes a binary that speaks the driver
  contract (K1 for container; K3 for hyperv, in its own repository; K2 for
  the rest, by a path decided after the pilot), declares its build-link class
  (S3), reports its claim endpoint (K1), moves to its own repository (K3, K4)
  and adopts the Rust relay (M6)"; and the hyperv row's last column: "...
  built for Windows only, and removed from `buildwarden/buildwarden` in a
  later step (K3b); uses `winguest`".

This entry does not amend the **Archive summary**, whose "ended by Jeff no
earlier than wave 4 (14, a4)" records a4 as it was approved.

**2026-12-21, by `program-doc-s4-left-out`**, on a decision Jeff took on
2026-12-19. S4, a claim endpoint that is not TCP, is left out of the program:
it is scoped only when a supported driver needs it or a feature request is
filed. No supported driver needs it today: each one reports a TCP claim
endpoint, qemu by forwarding its relay VM's port to host loopback. The claim
specification needs nothing for it either: it already defines the claim over
a byte stream the claimant opens, with TCP as its one binding (CLAIM-1,
CLAIM-2). Amended in place, with the wording each had:

- Seam 1's row of **The seams**, its change: "... at an endpoint the driver
  reports (TCP in K1; other transports are what remains of S4)."
- The S4 row: "Mostly absorbed into K1, which settles that `warden` claims at
  an endpoint the driver reports. What remains: the claim specification's
  transport section, and a claim endpoint that is not TCP.", done when "A
  relay reachable only over a non-TCP endpoint is claimed without a
  driver-side forward."
- **Order**, wave 3: "...; M3; S4 (amended 2026-12-14)".

This entry does not amend the **Archive summary**, which lists S4 among the
phases as it was approved.

**2026-12-23, by `program-doc-minimal-linux-vm`**, on decisions Jeff took that
day. A minimal Linux VM takes the place of the Hermit unikernel and of the
Linux appliance as the relay's ready-made VM image. The unikernel needs
carried kernel fixes for each hypervisor and runs on one core. The appliance
holds 544 files, a shell and a package manager among them, so it is hard to
explain and check. A prototype of the minimal VM does the appliance's job with
18 files on the same kernel; on linux-kvm it passed every relay suite at the
appliance's speed. The unikernel is retired once `relay-minimal-vm` has
merged, and its forks are archived after that. At M6 qemu, firecracker and
hyperv go straight to the released image, so none of them builds a relay VM
around the binary first. Added: closing amendments to Decisions 11, 12 and 15
and to the closing paragraph of **Order**; the minimal Linux VM's bullets
under **Risks** and in the **Security note**. Amended in place, with the
wording each had:

- Decision 11's heading: "... as well as unikernel images."
- Decision 12: "The Linux appliance uses the kernel network path, shared with
  the OCI image. The unikernel and host mode use the relay's own network stack
  over raw frames. Alternative: the relay's own stack on the appliance too.
  ... and the appliance is worth more as a form that does not depend on the
  newest code."
- The Relay row of **Where the program ends**: "... the Hermit unikernel
  images; the Linux appliance; the OCI image"; and the Hermit forks row:
  "Upstream plus carried commits".
- Seam 8's row of **The seams**: "Prebuilt shapes (an OCI image, VM images, a
  unikernel) ...".
- The M3 row: "The Hermit unikernel on firecracker, qemu and vz, over the
  frame path, with throughput measured. Host mode on Linux first (a3). Read
  `relay-tls-aws-lc-rs` first, and switch early if graviola blocks Hermit."
- The M6 row: "... and the driver builds its relay's environment from the
  relay binary, its binary entry." and "Shapes are adopted driver by driver
  afterwards."
- **Order**, wave 3: "...; M3 (amended 2026-12-14, 2026-12-21)", with the gate
  "...; unikernel and host mode pass the suites"; and wave 5: "M6 per driver".
- **Later, not scheduled**: "... and the drivers' adoption of each shape (seam
  8); upstreaming to `hermit-os` (Decision 15)."
- **Risks**: "... that may never go upstream."; and "... throughput on the
  frame path, and the async runtime on Hermit."
- The Cross-driver table's third column, headed "Relay shape a driver may
  adopt after M6": container "OCI image"; qemu and firecracker "Unikernel or
  appliance"; vz "Unikernel, in a second VM; host mode stays available";
  hyperv "Appliance". The vz row's last column: "The relay moves from a host
  process to a VM". The paragraph under the table: "At M6 every driver builds
  its relay's environment from the relay binary, its binary entry. Which
  shapes it adopts later, and in what order of preference, is each driver's
  own decision; the column is what the relay's milestones are built to allow."
- The sentence on vz under the Bootstrap comparison's **Per invariant** table:
  "The vz row's wording does not change when its relay moves into a VM at M6:
  "one socketpair NIC to the relay" describes both."
- The **Security note**'s unikernel bullet, which ended at "... without a
  hardware random device."

This entry does not amend what records earlier work or decisions: the
**Problem**, a9, the M0 to M2 rows, the **Design review**, the
**Consolidation** and the **Archive summary**.

**2026-12-23, by `program-doc-relay-linux-only`**, on decisions Jeff took that
day. The relay is Linux only, and vz goes straight to the minimal Linux VM at
M6. GitHub's Mac runners are short, and every pull request and release of the
relay waited for one, for a binary that no driver would use once vz's relay
runs in a VM. No driver breaks: until its M6 item vz runs the Go relay. Host
mode stays on Linux for now; removing it is a later item's. Added: closing
amendments to Decision 11, a3 and the closing paragraph of **Order**, and
`relay-linux-only` in the M3 row. Amended in place, with the wording each had:

- Decision 11's heading: "The relay ships native binaries usable at host level
  on every supported operating system and architecture, as well as minimal
  Linux VM images."
- The Relay row of **Where the program ends**: "`relay-core`; host-mode
  binaries; ...".
- The M3 row: "Host mode over the frame path, on Linux first (a3)"; and its
  follow-on items: "`minimal-vm-firecracker-vz`,
  `minimal-vm-hyperv` ...", with vz in the first of them.
- The M6 row: "qemu, firecracker and hyperv adopt the released minimal Linux
  VM image directly, each once a release carries its hypervisor's format;
  container and vz use the relay binary, their binary entry, and can go
  first."
- **Order**'s closing paragraph: "The M6 adoptions of qemu, firecracker and
  hyperv wait for `relay-shape-linux-vm`, and those of firecracker and hyperv
  for their format's item too ...; container's and vz's wait for none of
  these."
- **Risks**, removed: "**Host mode on Windows** has no precedent and no driver
  that would use it (a3)."
- The Cross-driver table's vz row: "Host mode, from the relay binary, at M6;
  the minimal Linux VM, in a second VM, is an option" and "The relay stays a
  host process"; and the paragraph under the table: "At M6 qemu, firecracker
  and hyperv adopt the released minimal Linux VM image directly, and container
  and vz use the relay binary, their binary entry."
- The sentence on vz under the Bootstrap comparison's **Per invariant** table:
  "The vz row's wording does not change: its relay stays a host process at M6,
  and "one socketpair NIC to the relay" would describe a relay in a VM as
  well."

This entry does not amend the **Archive summary**, which records the design as
it was approved.

**2026-12-26, by `program-doc-registry-first`**, on a decision Jeff took that
day. The driver registry and its adoption come before the copies' removal, so
that no phase asks a user to install a driver by hand and each removal deletes
code that nothing runs. The Go relay is retired after the removals, not before,
because the copies still use it: the copied container driver compiles
`cmd/relay`, and the VM drivers' copies run it too, in a relay VM or, for vz,
as a host process. The costs: the copies and the Go relay stay longer; the
command line and the defaults change before the program lands, as the
registry's design lists under Breaks; all five drivers need another native
round; and Jeff pushes at least one release tag per driver. That a downloaded
vz binary with today's ad hoc signature runs on another Mac is still to be
tested. Jeff took two more decisions with it: a pre-release `warden` may pick
pre-release drivers, since everything released before the program lands is a
pre-release; and vz's releases are built and signed on his Mac, not on a GitHub
runner. Added: closing amendments to Decisions 4 and 17 and to the closing
paragraph of **Order**; waves 7 and 8; and a bullet of the **Security note**.
Amended in place, with the wording each had:

- The Driver index row of **Where the program ends**: "Driver index | To be
  designed (K5) | n/a | Known drivers and their current releases"; and the
  paragraph under the table: "... until every driver has adopted the Rust
  relay, and is then retired."
- The K3b row: "... each scoped once the driver-management design lands: at
  least a documented install step, at most the driver index (K5).", done when
  "... each driver is installed as that design says, and ... until M6 retires
  it, the Go relay."
- The K5 row: "The driver index.", done when "`warden` can report and fetch a
  newer release of one driver binary."
- The M6 row: "Then the Go relay is retired, and `cmd/warden-io/jks.go` with
  it ...".
- **Order**, wave 5's gate: "Go relay retired"; and wave 6: "K5 | Driver index
  live".
- **Risks**: "**Two relays until M6.**"; and "**Frozen copies until K3b.** ...
  until it is removed. Meanwhile `install.sh` installs ...".

This entry does not amend the **Archive summary**, which records the design as
it was approved.

**2026-12-28, by `program-doc-one-removal`**, on a decision Jeff took that day:
the old drivers are removed in one item, not one step per driver, so that the
codebase is simplified and reorganized in the same change; and the Go relay is
removed in it too, with the executor fetching the Java truststore from the
relay. The code that runs a driver inside `warden` can go only with the last
linked copy, and nothing but the copies runs the Go relay, so separate steps
would rework the same releases, tests and guides more than once. The cost is one
large pull request, read commit by commit, that waits for every driver's
install to be proven. The ledger format's move to the specs repository, which
was to come with the Go relay's retirement, becomes an item of its own.
Added: closing amendments to Decision 4 and to the closing paragraph of
**Order**. Amended in place, with the wording each had:

- Decision 9: "until the Go relay is retired at the end of M6."
- Decision 17: "the copies' removal (K3b) and the Go relay's retirement follow
  it."
- The paragraph under **Where the program ends**: "It is then retired."
- Seam 4's row: "Moves to the specs repository at M6, with RELAY-01 to
  RELAY-08."
- The K3b row: "Remove each driver's frozen copy ..., one step per driver, each
  once K5 has that driver installed ...", done when "... the book and, until
  M6's last step retires it, the Go relay."
- The M6 row: "Its last step, after K3b, retires the Go relay, and
  `cmd/warden-io/jks.go` with it: the executor stops writing `certs.jks`."
- **Order**: wave 7, "K3b per driver", and wave 8, "M6's last step | Go relay
  retired"; and in its closing paragraph, "..., and the Go relay's retirement
  after both, because the frozen copies still use the Go relay." and "A
  driver's K3b step waits for K5's done-when for that driver alone."
- The RELAY-01 to RELAY-08 row of **Rule changes the program will make**:
  "Move to the relay or specs repository, ... RELAY-05 moves with the ledger
  format (seam 4).", item M6.
- **Risks**: "**Two relays until the end of M6**, which since 2026-12-26 is
  after K3b."

This entry does not amend the **Archive summary**, which records the design as
it was approved.

## Consolidation

Reviewed on 2026-11-12 against `main` at `8d07f27`. The branch forked from
`1173c5f`, and six changes have landed since (#111 to #116). `main` is not
merged into the branch: a process item's Implement phase does not ask for it
(FLOW-03), none of the six touches a file this branch changes, and a trial
merge is clean.

### Across features (FLOW-10)

- **Terminology.** FLOW-20 uses the terms the rules already have (process
  item, hold, blocking question, follow-up, the `Tier1-Allow` trailer) and
  renames nothing. `hyperv-relay-per-build-channel` (#115) brought the *relay
  seed*, the *boot channel*, *pre-claim values* and Hyper-V's *slots* into
  `main`. This design says "slots" only of firecracker's. Nothing here
  conflicts with those terms, and program items use them as `main` does.
- **Shared abstractions.** This PR adds no code. #115 added `driver/resolvers`
  (one resolver selection for every VM driver) and a `DNS` field on
  `driver.BuildRequest`. K1's driver contract starts from both.
- **Versioned seams (GLOBAL-08).** This PR changes none. #115 changed two
  that the program reaches:
  - `relay-claim`: the claim gained `upstream_dns`, and Hyper-V now sends a
    claim token. The seam is still unwritten (`seams: []` in
    `tools/tier1/rules.yaml`), so S1 writes the claim protocol as it stands on
    `main` when S1 runs, with both.
  - `bootstrap-model`: BOOT-06 gained an invariant (no boot asset or image,
    the relay VM's included, carries a network value chosen per build; the
    relay's pre-claim values come on its boot channel and the rest in the
    claim, RELAY-08), and BOOT-07's surface list grew. The relay release
    forms (seam 8) and the Rust relay's images (M2, M3) are bound by the new
    invariant. The Bootstrap comparison's BOOT-06 row stands: the program
    does not change BOOT-06. The lines the comparison quotes from the diagram
    and from BOOT-01, BOOT-02 and BOOT-05 are word for word on `main` at
    `8d07f27`. #115 changed steps (1) and (3) of the diagram, which the
    comparison does not quote.
- **Hyper-V's build-link class.** Decision 10 and the Cross-driver table give
  Hyper-V "a private switch per build", by construction. That describes the
  default strategy. On the durable strategy a build takes a slot switch that
  `warden setup --driver hyperv` made once and later builds reuse, and the
  driver refuses a slot that holds any adapter but the relay's and the
  build's own (#115; at the fork, durable builds shared one switch). That is
  a host-made device checked before each build, which is how Decision 10
  describes the by-configuration class. Decision 10's guarantee and its two
  classes do not change, and the text above is left as it was reviewed. S3,
  where each driver declares its class, settles the durable strategy's.
- **Conventions.** FLOW-20 is the only one, and it lands as the rule change
  approved at `530beda`. Consolidation proposes no other.
- **Pointers to the closed items.** #115's archive summary names
  `relay-host-subnet-claim-only` and `relay-init-dhcp-mask-default` as queued
  follow-ups and hands its TEST-08 cases to `security-suite`. All three are
  in **Items closed for re-intake**, so those pointers are stale until
  re-intake too. The native-gap backlog holds three `security-suite` entries
  (macos-vz, qemu-any, windows-hyperv), where that section says two.

### Inside the codebase (FLOW-15)

- **Dead code.** `make deadcode` on the branch reports 13 functions
  unreachable on Linux, macOS and Windows alike. All are kept for the
  reasons FLOW-15 names: exported API of `relay/` (`Relay.CAFingerprint`,
  `Relay.Ledger`) and `collector/` (`Collector.BytesWritten`), and ten
  cgo-only functions in `driver/vz`. The branch changes no Go file, so the
  result is the fork point's.
- **Duplication.** FLOW-20 is stated once, in `process.md`. The intake skill
  cites it and does not restate it (FLOW-14), and the `AGENTS.md` row points
  here. The wording under **Rule changes** above is the record of what the
  review approved; the rule is the one in `process.md`, and the two match.
- **The overview.** No component's flow changes, so
  `docs/book/src/concepts/overview.md` is unchanged.

Nothing found here goes back to Design, and no follow-up item is filed.

## Rollback notes

None.

## Archive summary

Drafted and approved on 2026-11-12 (design review r1 at `530beda`, with rule
change FLOW-20), from decisions Jeff took between 2026-11-07 and 2026-11-12.
Implemented and published the same day as a process item (FLOW-03).

- **Built by this PR.** Rules and documentation only. FLOW-20 is added to
  `docs/development/process.md`, word for word as approved: the freeze, the
  `alters_relationships` limit read from `config.yaml`, the declared
  move-only change, and the overview sweep left to a phase's last item.
  `.claude/skills/workflow-intake/SKILL.md` step 3 cites it, and `AGENTS.md`
  points to this design. No code, driver, seam or user-facing surface
  changes. None of the program itself is built here: each phase (P1, S1 to
  S4, K1 to K5, and M1 to M6) is its own queue item with its own design.
- **What the merge does.** Merging this PR is P0's gate and starts the
  feature freeze. Afterwards, in an attended session and outside the PR:
  `limits.alters_relationships` goes to 3 in the workflow branch's
  `config.yaml`, and P1, S1 and K1 are filed through intake. The six held
  items are already out of the queue (**Items closed for re-intake**).
- **Decisions taken.** One program under one umbrella design (1). A repository
  per component, coupled through written seams and tagged releases, and one
  queue for work in all of them (2, as amended on 2026-11-14). Seams as
  specifications with black-box conformance suites in
  `buildwarden/buildwarden-specs` (3, a10). Drivers as separate binaries that
  `warden` runs through a written command contract, then modules, then
  repositories, with Hyper-V as the pilot (4); `warden` finds them as git finds
  a subcommand and stays the orchestrator (5); both reworded by the design
  review of `driver-contract`, approved 2026-11-15. The guest families and the
  executor stay with the kit for now (6, 7). The collector is specified in two
  parts and gets no storage boundary in this program (8, a1, a2). Truststore
  generation moves into the relay, JKS and PKCS12 (9). The build-link contract
  has one guarantee and two classes, and the class is not recorded in the
  ledger (10, a7). The relay ships native binaries usable at host level as well
  as unikernel images, with host mode built for Linux first, then macOS (11,
  a3), and its Linux appliance uses the kernel network path (12). The loop gets
  its own public repository (13). A feature freeze, with regression and
  security fixes exempt, ended by Jeff no earlier than wave 4 (14, a4). Carried
  Hermit forks, with nothing raised upstream before the end of M6 (15, a9).
  `buildwarden-relay` public at M1 (16). A driver index last (17). A rule
  changes in the item that makes it true (18). No waiver of the per-item design
  (19). The Bootstrap comparison is accepted for two model changes, BOOT-01
  (S3) and BOOT-05 (S2), each made later by the item named (a12); BOOT-02's
  change is made in K1 under K1's own comparison.
- **Rejected.** The relay split first and the drivers after, or the reverse. Go
  contract tests in this repository as the seams' check. Completing only the
  in-tree driver contract; a Go API every driver links; drivers behind an RPC
  plugin framework; users calling driver binaries directly; a dispatcher that
  hands the whole build to the driver. A copy of the guest families in each
  driver, or their own module now. Naming firecracker an exception to the
  build-link contract, or loosening its wording until firecracker passes. The
  relay's own network stack on the appliance. The loop in the private sessions
  repository. Changing every rule now. A waiver of the design for move-only
  changes. In the review: a storage boundary for the collector in K1 (a2), the
  build-link class in the signed environment record (a7), leaving the held
  items on hold until P1 (a8), contact with `hermit-os` after the first
  driver's adoption (a9), and repositories created by Jeff alone (a11).
- **For future designs touching `componentization`,
  `component-independence`, `driver-contract`, `driver-binaries`, `kit`,
  `seams`, `specs-repo`, `conformance`, `relay-split`,
  `relay-release-forms`, `host-mode`, `truststore`, `build-link-contract`,
  `collector`, `loop-contract`, `feature-freeze` or `program`:**
  - A design is a program item only when it lists this document in
    `related`. While FLOW-20 stands, intake files anything else on hold,
    unless it fixes a regression on `main` or a security problem.
  - This design approves one rule change, FLOW-20. The table **Rule changes the
    program will make** is direction only: each change is declared in
    `rule_changes` and approved by name in the design of the item that makes it
    true (Decision 18, FLOW-14). That includes the BOOT-01 and BOOT-05 edits to
    `bootstrap.md`, whose comparison is accepted here (BOOT-07); BOOT-02's is
    accepted in K1's design.
  - FLOW-20 relaxes four things and nothing else. FLOW-19 still decides, for
    each item, whether its review can be skipped.
  - A phase that touches a seam changes the seam's specification first, then
    the code. Until S1 lands the seams are unwritten and the Go code on
    `main` is the specification; S1 writes them as `main` has them at that
    point (see **Consolidation** for what #115 added to the claim).
  - A driver's build-link class is documented with the driver and never
    recorded in the ledger. S3 defines the classes and the checks in the
    driver contract (DRV-79 to DRV-83), whose wording, "the build
    environment", covers the container driver; firecracker's unprivileged
    preflight checks what the build can see, and `doctor` as root checks the
    rest (DRV-82). Each driver's own item (`build-link-<driver>`) applies
    them and states its class, Hyper-V's durable slots included
    (**Consolidation**).
  - There is one queue for work in every repository, on this repository's
    `workflow` branch until P1's last item moves it to the loop repository,
    and an item names the repositories it works in (the Loop Contract,
    LOOP-04). Until P1 lands, program items run under the rules as they are,
    plus FLOW-20. The relay's milestones are worked outside the queue until P1
    makes it work across repositories.
  - New repositories are created, and `buildwarden-relay` is made public, by
    Jeff, or by an attended session on his word in that session (a11).
  - The six closed items' queue files are on the `workflow` branch at
    `1a2252f`. Pointers to `security-suite` and to #115's two follow-ups are
    stale until those items are re-intaken.
  - Jeff ends the program with a process item that retires FLOW-20 whole.
