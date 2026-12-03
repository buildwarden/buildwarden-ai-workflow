# S3: the build-link guarantee in the driver contract, design

## Decisions

1. **The brief's approach, unchanged.** The driver contract
   (`specs/driver-contract/v1.md`) gains DRV requirements: the guarantee; the
   two classes and how a driver declares its class; what a by-configuration
   driver checks before each build; and what each driver's own native
   validation must prove, stated in terms of the guarantee, not of any
   driver's primitives. Its seam 7 row and DRV-46's note point to them. The
   umbrella (`docs/program/componentization.md` in buildwarden-ai-workflow)
   has its seam 7 row, S3 row and Decision 10 amended to match.
2. **One new section of the contract, "The build-link guarantee", after "The
   build", holding five requirements numbered from DRV-79 in the order of
   decisions 4 to 8.** Why: seam 7 is the driver's to keep, so it is the
   driver contract's; one place, numbered like the rest, so the suite's
   coverage test sees each one.
3. **The requirements and their informative text name no driver and no
   primitive of any one system** (no switch, bridge, TAP, socket pair,
   namespace or filter). Words used: the build environment, its paths, the
   host, another build, the relay. Why: the brief; and "the build
   environment" in place of "the build VM" is how the wording covers the
   container driver, which the umbrella left to S3.
4. **The guarantee (DRV-79).** For the whole life of a build environment,
   from before its first code runs (the launcher, the executor and the build
   script alike) until the driver has torn it down, in `build` and `shell`
   mode alike:
   - from the build environment only its own build's relay answers: no
     endpoint of the host, of another build, or beyond the relay (the
     internet, the local network, a provider's metadata service) answers it,
     on any path the environment has, network or other (a shared directory, a
     socket, a device, a hypervisor channel);
   - nothing another build wrote or changed is visible in it, whether that
     build runs alongside it, ran before it, or was kept (`keep`).

   Informative, beside it: what the relay carries upstream on the build's
   behalf is the relay answering, and is recorded in the ledger (the relay's
   specifications). Three things are not paths that answer, and are named so
   none is silent: the executor, delivered before the first code runs (BOOT-02,
   seam 5); output the driver only reads (its console, for `diagnostics_dir`);
   and, in `shell` mode, the terminal `attach` gives the user who asked for
   it. Base images and caches the driver prepares outside any build are no
   build's. Why: Decision 10's guarantee, stated as behaviour that holds from
   before execution, as BOOT-01 requires.
5. **The two classes (DRV-80).** Each configuration a driver accepts keeps
   DRV-79 in one class:
   - *by construction*: every part of the build environment's paths is made
     for that build and destroyed at its teardown, and none is attached to
     the host or shared with another build. DRV-79 then holds with no rule,
     filter or check that the host keeps;
   - *by configuration*: every other case. Some part of a path is made by the
     host or the operator, outlives a build or is reused by later builds, or
     holds an endpoint of the host, and DRV-79 holds because of how that part
     is configured.

   The two are exhaustive, and the class is of a configuration, not of a
   driver. Why: Decision 10's "no host endpoint and a fresh link per build";
   a driver whose strategies differ (Hyper-V's per-build switch and its
   durable slots) falls into one class per strategy by the definition alone.
6. **How a driver declares its class (DRV-81).** In its own documentation: its
   class for each configuration it accepts, the settings that select one
   where its class depends on them, and, for a by-configuration
   configuration, each part DRV-79 rests on and what the driver checks of it
   before each build. Nothing in `describe`, in a message or in the ledger.
   Why: Decision 10 and the umbrella's guidance ("documented with the driver,
   never recorded in the ledger"); `describe` is one object for every
   configuration (DRV-36), so it cannot carry a class that depends on one.
7. **The per-build check of a by-configuration configuration (DRV-82).** In
   every build, after it has taken the parts the build will use and before it
   starts the build environment, the driver checks that each part DRV-79 rests
   on is as its documentation states: attached to nothing but this build's
   relay and environment, letting nothing pass to or from the host or another
   build, and holding nothing of another build. A part that is not, *or that
   the driver cannot check at that point with the privileges the build runs
   with*, refuses the build with a `fixable` error that names the part, what
   is wrong and the fix, and the build environment is not started (DRV-54's
   first or fourth row). A check made earlier, by `setup` or by `doctor`
   run as another user, does not stand in for it (asked, q1.1). The probe of
   `run` and `doctor` make the same check as far as they can without taking a
   part (DRV-30, DRV-25). Why: a configuration can drift after setup, and an
   unchecked one would compensate silently for what was not configured.
8. **What each driver's validation proves (DRV-83).** A driver proves DRV-79
   in its own validation, run natively on each host system it supports, from
   inside a build environment it started as it starts one for a build, in
   each configuration whose class it states, with cases that show:
   1. the relay answers, so that a broken link is not taken for isolation;
   2. nothing else answers: for each endpoint of the host, of another build
      running at the same time, and beyond the relay that the environment
      could address on a path it has, nothing answers but the relay, and what
      the relay answers the ledger records;
   3. nothing of another build is visible: a build that follows another in
      the same configuration, on every part reused between them, sees nothing
      the first wrote or changed;
   4. for a by-configuration configuration, each part DRV-79 rests on, broken,
      makes the driver refuse the build before the environment starts.

   The driver states what the host, another build and the paths are for its
   system, and its cases cover each. The cases are the driver's own; the
   contract gives no case, probe or suite for them. Why: Jeff's decision that
   each system's primitives define what the host and another build are.
9. **DRV-79 to DRV-83 are listed under "Requirements that are not
   machine-checked"**, in one row: the suite drives a fake driver against a
   stub relay and starts no build environment, and what isolates a build
   differs with each system, so each driver's own validation holds them
   (DRV-83). DRV-46's row ends "each driver's own validation holds isolation
   (DRV-83)" in place of "the build-link suite holds isolation".
10. **The seam 7 row of "What a driver needs besides this contract"** keeps its
    task and reads, under "Stated by": "Seam 7, stated in this document: The
    build-link guarantee (DRV-79 to DRV-83)". The header table's "Seam" row
    reads "9, the driver contract; and seam 7, the build-link guarantee".
11. **No change to the contract's version, its schema, the suite, the kit,
    `warden` or any driver.** Version 1 is unstable and gains requirements
    without a new version (Versions). Until each driver's own item lands, a
    bundled driver is as it is today; a hole one finds is that item's.
12. **Rule and book edits (asked, q1.2).** Recommended: S3 also makes the edits
    the umbrella assigns it outside the contract, each a sentence:
    BOOT-01 in `docs/development/bootstrap.md` says the isolation it requires
    is the build-link guarantee (DRV-79) and that each driver states its
    class (DRV-81); GLOBAL-08's driver-contract bullet names the guarantee;
    the book's seams page says, in seam 9's row, that seam 7 is stated in the
    driver contract. Each driver's item adds its class to its row of the
    per-driver mapping, which S3 leaves as it is.
13. **The umbrella is amended in place, as its earlier amendments were.**
    Decision 10 gains a closing sentence: the guarantee and its classes are
    requirements of the driver contract (DRV-79 to DRV-83), each driver proves
    them in its own native validation, in its own item (`build-link-<driver>`),
    and there is no build-link suite or shared probe. The seam 7 row's change
    reads "New (Decision 10): requirements of the driver contract (seam 9);
    each driver proves them in its own native validation". The S3 row's work
    is the definition (decision 1's list) and its "Done when" is "The driver
    contract states them". The sentences that follow from these are brought
    in line in the same change: those naming the build-link suite (in
    Security, the TEST-08 paragraph and Validation plan), the risk on
    firecracker's preflight, the Cross-driver container row's note, and the
    future-designs bullet on what S3 settles. Each says
    S3 defines the rule and the driver's own item applies it. The
    Consolidation entries stay as reviewed. A dated entry under "Amendments"
    names what was amended and quotes the wording each had, since the design
    is not kept in the repository.

## How it works

buildwarden/buildwarden, `feat/s3-build-link-contract` to
`program/componentization`: `specs/driver-contract/v1.md` gains the section
and the table rows of decisions 2 to 10; with q1.2's answer, the three sentences
of decision 12. No Go file changes: `TestRequirementsCovered` finds each new
requirement in the not-machine-checked table.

buildwarden/buildwarden-ai-workflow, `feat/s3-build-link-contract` to `main`:
`docs/program/componentization.md` amended as decision 13 says, citing the
requirement numbers the first PR gives.

Merge order: buildwarden/buildwarden first, then buildwarden-ai-workflow, so
the umbrella never cites requirements its trunk does not hold.

## What a user sees

None. The contract is a specification; no flag, key, exit code, message or
output of `warden` or a driver changes in this item.

## Defaults and fallbacks

None added or changed. DRV-82 forbids one: a part a driver cannot check
refuses the build, never passes it (asked, q1.1).

## Security

The item states the boundary between the build environment and the host and
other builds (GLOBAL-06). It weakens nothing: it states Decision 10's
guarantee as requirements, adds a per-build check that today only some
drivers make, and binds each driver to prove the guarantee natively. The three
things decision 4 names as not answering are today's, named so none is silent.
The contract cannot make an integrator's driver keep it; it says what keeping
it means and what proving it takes.

## Tests

- buildwarden: `make test` (`TestRequirementsCovered` passes with DRV-79 to
  DRV-83 in the not-machine-checked table; `specs/specs_test.go` unaffected,
  no JSON example is added) and `make lint`.
- buildwarden-ai-workflow: `make test` and `make lint`.
- Review against the use cases: a driver author finds in the contract the
  guarantee, the classes, how to declare one, the per-build check and the four
  kinds of case to prove (use cases 1 and 3); each `build-link-<driver>` idea
  can cite DRV-79 to DRV-83 alone (use case 2); no requirement names a
  driver's primitive (decision 3).
- No host: the item changes no code. Each driver's native cases are its own
  item's.
