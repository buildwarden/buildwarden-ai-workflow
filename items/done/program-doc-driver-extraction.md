# The program doc: every driver converts and moves to its own repository in one step, in parallel, K2 and K4 folded into one extraction per driver

## What and why

docs/program/componentization.md says K2 decides after the pilot how qemu and firecracker leave buildwarden, that vz stays an in-tree binary, and that K4 extracts the rest later. Jeff decided on 2026-12-14 that every driver converts and moves to its own repository in one step, as the Hyper-V pilot does, and that the five move in parallel; items built against the old text would follow stale phases.

Amend the decisions, the phases table (K2 and K4 become extract-<driver>, converting and moving in one step; K3b generalized: each in-tree or linked copy is removed in a later step once the install design lands), the waves, cross-driver impact and the risks, each marked amended 2026-12-14. State: a driver repository pins the kit by commit (relaxed pinning); the in-tree copy is frozen and gets no fixes, security fixes included, until it is removed; registry publishing is a later step per driver; the tier-1 public-packages check is moot for a driver that has left.

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).
- a4 anchors the freeze's end on every driver running from its own repository (wave 3's gate), the closest match to Decision 14's "until the large majority of the program has landed"; the freeze is Decision 14's program-wide feature freeze (q1, 2026-12-14).

## Decided without Jeff

- The note's sections, written three times over at the hand-off, are kept once each; no text changed.
- K3 stays Hyper-V's extraction (`extract-hyperv` names it), the pilot in name only; K4 reads "Folded into K2 and K3", as S2 reads "Folded into M5", so earlier references to it still resolve, and its end state becomes K3b's done-when.
- The tier-1 public-packages check is dropped from K2, not kept for the drivers still in-tree: every driver leaves, and the copy each leaves is frozen.
- Decision 2 gains one sentence on relaxed pinning: it says components couple through tagged releases, which a commit pin otherwise contradicts.
- `build-link-<driver>` goes in wave 3 after its own driver's extraction, wave 4 is M5 alone, and a driver's items wait for no other driver's: the five run in parallel.
- The Archive summary's "ended by Jeff no earlier than wave 4 (14, a4)" is left as written, as the whole Archive summary is; a4 carries the amended anchor.
- Three risks added: the frozen copies (`install.sh` still installs the frozen container binary; `warden` falls back to a linked copy), a driver proven only with a `warden` at its kit pin, and the Linux cases waiting for the cloud Linux machine.
- Build: in **Order**'s closing paragraph, "P1 comes before K2 and K3" moves after the unchanged K1 sentences, so the amended sentences sit together under one 2026-12-14 mark; the wording is the design's.
