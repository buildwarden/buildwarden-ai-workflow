# program-doc-driver-extraction: design

The item amends one file, `docs/program/componentization.md`, on `main` of
`buildwarden/buildwarden-ai-workflow`, in one PR. Each place amended carries
the mark *Amended 2026-12-14 (`program-doc-driver-extraction`)* or, in a table
cell, *amended 2026-12-14*. The Archive summary, the front matter, the M6 and
K5 rows and every section not named below are left as they are.

## Decisions

1. **The brief's approach, unchanged.** Amend the decisions, the phases table
   (K2 and K4 become extract-<driver>, converting and moving in one step; K3b
   generalized: each in-tree or linked copy is removed in a later step once
   the install design lands), the waves, cross-driver impact and the risks,
   each marked amended 2026-12-14. State: a driver repository pins the kit by
   commit (relaxed pinning); the in-tree copy is frozen and gets no fixes,
   security fixes included, until it is removed; registry publishing is a
   later step per driver; the tier-1 public-packages check is moot for a
   driver that has left.
2. **Decision 4 gains a closing amendment** stating Jeff's decisions of
   2026-12-14, and two sentences of its 2026-12-11 amendment are amended in
   place. Why: Decision 4 is where the pilot's path and "decided after the
   pilot" are stated.
   - The new amendment says: every driver converts to a binary where it is
     not one yet (qemu, firecracker, hyperv) and moves to its own repository
     in one step, as the pilot does, and the five move in parallel; two items
     per driver, `extract-<driver>` then `build-link-<driver>`, not split
     further; a driver repository requires the kit at a commit (a Go
     pseudo-version, no tag: relaxed pinning), moved by an ordinary item, and
     its validation builds `warden`, `driver-conformance` and the Go relay
     from `buildwarden/buildwarden` at that commit, with no minimal collector
     and no Rust relay pre-release, M6 re-proving each link it changes; the
     copy each driver leaves in `buildwarden/buildwarden` is frozen, with no
     fixes, security fixes included, until a later step removes it (K3b);
     publishing each driver to the registry and install is a later step per
     driver, once the driver-management design lands.
   - "the linked driver stays frozen until the standalone binary passes
     native validation" becomes frozen until K3b removes it.
   - "The path for qemu and firecracker, and what becomes of the in-tree vz
     binary, is decided after the pilot." is removed: the new amendment
     decides it.
3. **Decision 2 gains one sentence**: a driver repository pins the kit by
   commit, not by a tagged release (Decision 4). Why: Decision 2 says
   components are coupled "through written seams and tagged releases", which
   relaxed pinning otherwise contradicts.
4. **The phases table, track K.**
   - **K2**, work: every driver but Hyper-V (K3) converts to a binary where
     it is not one (qemu, firecracker) and moves to its own repository in one
     step, onto that repository's `program/componentization`, one item each:
     `extract-container`, `extract-qemu`, `extract-vz`,
     `extract-firecracker`, side by side with each other and with K3. The
     driver specification and suite move to the specs repository (still
     K2's). The tier-1 public-packages check is dropped from the row: it is
     moot for a driver that has left, every driver leaves, and the copy each
     leaves is frozen. Done when: each of the four passes the driver suite
     and its native validation from its own repository, and an unmodified
     `warden` runs each as a separate binary.
   - **K3**, work: `extract-hyperv`, otherwise as it stands, plus: it runs
     side by side with K2's four, and none waits for it. "The driver linked
     into `warden` stays, frozen" points to K3b. Done when: unchanged.
   - **K3b**, generalized. Work: remove each driver's frozen copy from
     `buildwarden/buildwarden`, the linked ones (qemu, firecracker, hyperv)
     and the in-tree binaries (container, vz) alike, one step per driver,
     each scoped once the driver-management design lands (at least a
     documented install step, at most the driver index, K5). Done when:
     `warden` links no driver and `buildwarden/buildwarden` builds none, each
     driver is installed as that design says, and `buildwarden/buildwarden`
     holds the kit, the collector, the executor, `warden`, the book and,
     until M6 retires it, the Go relay.
   - **K4**: "Folded into K2 and K3: each driver moves in its own
     extraction", as S2's row reads "Folded into M5". Its done-when is K2's
     and K3's; what `buildwarden/buildwarden` then holds is K3b's.
5. **The waves.**

   | Wave | Runs together | Gate |
   |---|---|---|
   | 3 | K2 and K3, the five extractions side by side, each driver's `build-link-<driver>` after its own extraction; M3; S4 | Every driver runs as a binary from its own repository and proves the build-link guarantee there; unikernel and host mode pass the suites |
   | 4 | M5 | The Rust relay serves the truststores |
   | 5 | M6 per driver | Go relay retired |

   Waves 0 to 2 and 6 are unchanged. **Order**'s closing paragraph: P1
   comes before K2 and K3; `driver-loop-profiles` lands before any
   extraction, so each is gated by its repository's profile from its first
   build; each driver's items run in its own repository in the order
   `extract-<driver>`, `build-link-<driver>`, its M6 adoption, and a driver
   waits for no other driver; K3b and each driver's registry and install
   publishing have no wave, each a later step per driver once the
   driver-management design lands. The sentences on M6 needing only the
   relay source, on K3 not waiting for K2, and on K3b being scoped when K3 is
   done are replaced by these.
6. **Cross-driver impact.** The paragraph reads: each driver becomes a
   binary that speaks the driver contract and moves to its own repository,
   converting there where it is not a binary yet (K2 for container, qemu, vz
   and firecracker; K3 for hyperv); declares its build-link class and proves
   it there (S3, `build-link-<driver>`); reports its claim endpoint (K1);
   adopts the Rust relay (M6); and leaves a frozen copy in
   `buildwarden/buildwarden` that a later step removes (K3b). The table is
   unchanged but for the hyperv row, which drops "and removed from
   `buildwarden/buildwarden` in a later step (K3b)", now said of every
   driver.
7. **Risks gain three entries.**
   - *Frozen copies until K3b.* A copy left in `buildwarden/buildwarden`
     gets no fixes, security fixes included, until it is removed. Meanwhile
     `install.sh` installs the frozen container binary beside `warden`, and
     `warden` runs a linked copy when no binary of that name is on `PATH` or
     beside it. A fix lands only in the driver's repository and reaches a
     user only through its binary.
   - *A driver is proven only with a `warden` at its kit pin.* Its
     validation builds both at that commit; nothing shows that a `warden` at
     another commit runs it.
   - *The Linux cases wait for a machine.* Linux qemu, a native Linux
     container runtime and a firewalld KVM host go to the dedicated cloud
     Linux machine Jeff is setting up, not WSL2, and are not run until it
     serves them.
8. **a4 anchors on every driver running from its own repository** (Jeff,
   q1). Its "no earlier than the pilot driver's release (wave 4)" becomes "no
   earlier than every driver runs from its own repository (wave 3's gate)",
   marked amended 2026-12-14; the rest of a4 is unchanged. Why: wave 4 no
   longer holds the pilot, and this is the closest match to Decision 14's
   "until the large majority of the program has landed", the program-wide
   freeze a4 qualifies. The Archive summary's "no earlier than wave 4" is
   left, as the Archive summary is.
9. **An Amendments entry**, in the form of the 2026-12-11 one: on decisions
   Jeff took on 2026-12-14; every place amended in place, each with the
   wording it had; it does not amend the Archive summary.

## How it works

One branch, `feat/program-doc-driver-extraction`, off `main`, changing only
`docs/program/componentization.md`; one PR to `main`, merged by Jeff.

## What a user sees

None.

## Defaults and fallbacks

None.

## Security

The PR changes `docs/`, an authority path under this repository's
`triggers.security`, so its build raises `security`; it changes no rule, gate
or check of the loop. The product posture it records, that a frozen copy gets
no security fixes until it is removed, is Jeff's decision, stated as a risk
(decision 7); this item changes no product code.

## Tests

- `make test` and `make lint` pass on the branch (`docs/program/` is outside
  the `docs/` budget).
- Use case 1: the K2 and K3 rows name the five `extract-<driver>` items;
  **Order** gives each driver's order, extract, build-link, M6; the K3b row
  says what stays in `buildwarden/buildwarden`. Outside the Amendments entry
  and the Archive summary, no text says that the path for qemu and
  firecracker or vz's future is decided after the pilot, that vz stays an
  in-tree binary, that K4 extracts the remaining drivers, or that a tier-1
  check limits drivers to the kit's public packages.
- Use case 2: wave 3 holds K2 and K3 together, and no wave holds one
  driver's extraction alone.
- a4 ends the freeze no earlier than wave 3's gate, and outside the Archive
  summary no text ties the freeze's end to wave 4 or the pilot's release.
- Every place amended carries the 2026-12-14 mark, and the Amendments entry
  lists each with the wording it had.

No host.
