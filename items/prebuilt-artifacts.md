# warden compiles nothing: it finds its executor, relay and relay VM artifacts on PATH, then in its own directory, at or above a minimum version (security fix, F9)

Converted from the old loop's queue file `queue/prebuilt-artifacts.yaml` by `tools/convert`. The brief holds the old source text as its problem; its other parts are not written yet, so the item's next step is a scope sitting with Jeff.

## Design

The old loop's design is `docs/design/prebuilt-artifacts.md` on `feat/prebuilt-artifacts` of buildwarden/buildwarden: written, and reviewed by Jeff in the old loop on 2026-11-15. No mark carries it over: on resume the design is owed again, as `items/prebuilt-artifacts.design.md`, starting from that text.

Its trigger's kind, seam, is the converter's guess from the old file.

## Decided by Jeff

- q1, 2026-11-15: (A) As stated: the first PATH candidate, then beside warden. As recommended. Answered 2026-11-15.
- q2, 2026-11-15: (A) K1 first: this item's Plan waits for driver-contract's merge, then one return to Design for the delta K1's structure brings. As recommended. Answered 2026-11-15.
- q3, 2026-11-15: (A) At or above warden's own version; BOOT-02 amended. As recommended. Answered 2026-11-15.
- q4, 2026-11-15: (A) The line in the file, with --version on the three programs and -trimpath. As recommended. Answered 2026-11-15.
- q5, 2026-11-15: (A) Content-hash-tagged -dev images recorded beside warden; relay_image = dev means the recorded relay image. As recommended. Answered 2026-11-15.
- q6, 2026-11-15: (A) The same lookup; the stamp as the check where it is today; no release ships them; no Windows release. As recommended. Answered 2026-11-15.
- q7, 2026-11-15: (A) Fixed here: qemu direct boot appends the executor per build. As recommended. Answered 2026-11-15.
- q8, 2026-11-15: (A) New names only, as stated. As recommended. Answered 2026-11-15.
- q9, 2026-11-15: (A) Plan is held; under a9 (A) the merge named is driver-contract's. As recommended. Answered 2026-11-15.

## Validation on macos-finch, as the old plan gave it

Blocking native validation (design Validation plan; FLOW-09), on the branch after consolidation, on macOS with finch. warden compiles nothing: a warden with no image digest compiled in runs the images make images built and recorded beside it. The cases that change PATH run through tools/native/host-files-cases.sh (native/native-run.sh -- .scratch/<name>/tools/native/host-files-cases.sh ...). (1) make build, then make images CTR=finch, both from the branch under test, immediately before the builds; keep dist/warden-dev-images.json as evidence; dist/warden doctor prints a Host files block that lists warden-io-linux-arm64 beside warden at version dev and the three recorded images as present. (2) with a go first on PATH that records being called, a default build succeeds and its ledger verifies; the recording go was never called; host-files.json names the executor with found: beside-warden, its version and digest, and three images whose references are the recorded ones, each with an image ID. (3) dist/warden clean, then a build still runs (the development images are not removed). (4) after finch rmi of the recorded relay image a build is refused before any container, network or work directory exists, and the fix names make images CTR=finch; the same for the holder; with dist/warden-dev-images.json moved away the error names the missing record. (5) a copy of dist/warden-io-linux-arm64 in an absolute PATH directory before warden's is used (found: PATH); one built with VERSION=0.1.0 in that directory is passed over, the stderr line says so, and the copy beside warden runs; with dist first on PATH and the copy in a later entry, the copy is not used; a copy in the working directory with no PATH entry for it is not used; with PATH holding "." and the copy in the working directory, the build is refused with the relative-entry error. (6) relay_image = "dev" in warden.toml uses the recorded relay image and builds nothing; WARDEN_IMAGE=<ref> pulls that image. Evidence under native/macos-finch/<date>/.

## Validation on macos-vz, as the old plan gave it

Blocking native validation (design Validation plan; FLOW-09), on the branch after consolidation. The relay vz runs on the host and the executor image prepare installs come from the lookup. The cases that change PATH run through tools/native/host-files-cases.sh. (1) make build; record what sudo env prints for PATH (the design does not assume sudo resets it); sudo dist/warden image prepare --driver vz installs dist/warden-io-darwin-arm64, prints the line naming it, and writes its name, version and digest into the prepared image's directory. (2) with a recording go first on PATH, a vz build succeeds and its ledger verifies; go was never called; the relay process is a copy of dist/warden-relay-darwin-arm64 and host-files.json gives its path, version dev and digest, and carries the prepared image's executor entry (found: prepared-image). (3) with dist/warden-relay-darwin-arm64 moved away the build is refused before any VM boots, with the fix that names make build. (4) dist/warden doctor --driver vz prints the Host files block. Evidence under native/macos-vz/<date>/.

## Validation on windows-hyperv, as the old plan gave it

Blocking native validation (design Validation plan; FLOW-09), on the branch after consolidation. The Windows executor on the seed comes from the lookup; the relay boot VHDX lookup is untouched. The cases that change PATH run through tools/native/host-files-cases.sh under Git Bash. (1) make build under Git Bash produces dist/warden-io-windows-amd64.exe; warden doctor --driver hyperv prints the Host files block and the relay boot VHDX line as on main. (2) a non-elevated durable build and an elevated ephemeral build succeed and verify; the warden-io.exe on the seed has the digest host-files.json records, and host-files.json names the relay boot VHDX with its path and stamp; no go.exe is started (a recording go.exe first on PATH). (3) with dist/warden-io-windows-amd64.exe moved away the build is refused before any VM or switch is created, and the fix names make build. (4) a copy of the executor in a PATH directory before warden's is used (found: PATH); a copy in the working directory, which is not on PATH, is not used. (5) go test ./driver/... ./cmd/warden passes on Windows. (6) tools/relay-vm/hyperv/refresh-cache.sh --check reports as on main. Evidence under native/windows-hyperv/<date>/.

## Validation on qemu-any, as the old plan gave it

Blocking native validation (design Validation plan; FLOW-09), on the branch after consolidation. The relay binary, the relay VM and direct-boot assets come from the lookup, and direct boot delivers the executor per build (design Decision 8). The cases that change PATH run through tools/native/host-files-cases.sh. (1) tools/relay-vm/build-initramfs.sh and tools/build-vm/build-initramfs.sh, then make build: dist holds relay-vm-vmlinuz, relay-vm-initramfs.cpio.gz, build-vm-vmlinuz, build-vm-initramfs.cpio.gz and its .link-channel stamp; warden doctor --driver qemu prints the Host files block. (2) with a recording go first on PATH, a direct-boot build and a cloud-image build succeed and verify; go was never called; host-files.json lists the relay, the executor and each asset file. (3) the direct-boot build runs the executor appended per build: once with a rebuilt initramfs that carries none, and once with an initramfs built by main's script, which still carries a baked one. (4) with the dist assets moved away a build is refused before any VM boots, and the fix names the script and make build. (5) with dist/build-vm-initramfs.cpio.gz.link-channel removed, a direct-boot build is refused with the "predates the configurable build link and must be rebuilt once" message, and a cloud-image build still runs (the stamp is read only by a build that boots the stamped file). (6) run from a working directory that is another buildwarden checkout whose tools/relay-vm/output is filled, with dist assets moved away: still refused, nothing of that checkout is used. Evidence under native/qemu-any/<date>/.

## Not carried over

- status in_progress, round feature, phase 2, kind ""
- areas [], seams [], declared at ""
- alters_relationships true, design_review "required"
- steps: f0-branch-setup done, f1-design done, f6-validate-macos-finch pending, f6-validate-macos-vz pending, f6-validate-windows-hyperv pending, f6-validate-qemu-any pending, f2-design-review done, f2-answer-q1 pending, f2-plan pending

## History in the old loop

- 2026-11-15T21:57:17Z human/jeff: queued at priority 66 (intake)
- 2026-11-15T21:57:42Z cloud/20261112T230554Z: started (FLOW-05)
- 2026-11-15T21:57:42Z cloud/20261112T230554Z: claimed f0-branch-setup until 2026-11-15T23:57:42Z
- 2026-11-15T21:58:07Z cloud/20261112T230554Z: done f0-branch-setup
- 2026-11-15T21:58:07Z cloud/20261112T230554Z: entered phase 1 (design)
- 2026-11-15T21:58:07Z cloud/20261112T230554Z: claimed f1-design until 2026-11-15T23:58:07Z
- 2026-11-15T23:20:31Z cloud/20261112T230554Z: done f1-design
- 2026-11-15T23:20:31Z cloud/20261112T230554Z: entered phase 2 (plan)
- 2026-11-15T23:21:41Z human/jeff: claimed f2-design-review until 2026-11-16T01:21:41Z
- 2026-11-15T23:22:53Z human/jeff: assumed question a9 confirmed: (A) K1 first: this item's Plan waits for driver-contract's merge, then one return to Design for the delta K1's structure brings. As recommended. Answered 2026-11-15.
- 2026-11-15T23:22:53Z human/jeff: assumed question a1 confirmed: (A) As stated: the first PATH candidate, then beside warden. As recommended. Answered 2026-11-15.
- 2026-11-15T23:22:53Z human/jeff: assumed question a2 confirmed: (A) At or above warden's own version; BOOT-02 amended. As recommended. Answered 2026-11-15.
- 2026-11-15T23:22:53Z human/jeff: priority 66 -> 67 (renumbered by wf new: vz-nocgo-build queued at 64)
- 2026-11-15T23:27:37Z human/jeff: assumed question a3 confirmed: (A) The line in the file, with --version on the three programs and -trimpath. As recommended. Answered 2026-11-15.
- 2026-11-15T23:27:37Z human/jeff: assumed question a4 confirmed: (A) Content-hash-tagged -dev images recorded beside warden; relay_image = dev means the recorded relay image. As recommended. Answered 2026-11-15.
- 2026-11-15T23:27:37Z human/jeff: assumed question a5 confirmed: (A) The same lookup; the stamp as the check where it is today; no release ships them; no Windows release. As recommended. Answered 2026-11-15.
- 2026-11-15T23:27:37Z human/jeff: assumed question a6 confirmed: (A) Fixed here: qemu direct boot appends the executor per build. As recommended. Answered 2026-11-15.
- 2026-11-15T23:28:36Z human/jeff: assumed question a7 confirmed: (A) New names only, as stated. As recommended. Answered 2026-11-15.
- 2026-11-15T23:28:36Z human/jeff: assumed question a8 confirmed: (A) Plan is held; under a9 (A) the merge named is driver-contract's. As recommended. Answered 2026-11-15.
- 2026-11-15T23:30:24Z human/jeff: done f2-design-review
- 2026-11-16T01:16:03Z cloud/20261112T230554Z: priority 67 -> 68 (renumbered by wf new: loop-parallel-rule-wording queued at 62)
- 2026-11-16T05:27:02Z host:windows-hyperv/20261116T051002Z: priority 68 -> 69 (renumbered by wf new: detached-prepare-windows-exe queued at 68)
- 2026-11-17T19:20:47Z human/jeff: priority 69 -> 70 (renumbered by wf new: skill-areas-yaml-lines queued at 63)
- 2026-11-17T20:47:40Z human/jeff: priority 70 -> 7 (renumbered to the item's 1-indexed queue position (Jeff, 2026-11-17; queue-positions))
- 2026-11-21T19:20:00Z human/jeff: hold widened on Jeff's word (2026-11-21): q1 now holds the item until the componentization program completes, not only until K1 merges
- 2026-11-22T23:38:51Z human/jeff: hold q1 resumes: program-end (FLOW-20; program-north-star x4-state, on Jeff's word)

## From the old loop's native gaps (2026-12-09)

- `prebuilt-artifacts-windows` (open): on the Windows desktop with a real container
  runtime, `go test ./driver/... ./cmd/warden`, `make build` and `make images CTR=<runtime>`
  under Git Bash, the relay's exec bit from a Windows context, and a Windows container
  build's `host-files.json`. The item's hosts (macos-finch, macos-vz, windows-hyperv,
  qemu-any) do not include windows-any or container-any, and the new loop owes validation
  only on the hosts named. At re-scope Jeff chooses: add one, which makes the case blocking,
  or fold it into the windows-hyperv validation, or drop it. After K4 the container half
  belongs to buildwarden/buildwarden-driver-container.
- `prebuilt-artifacts-qemu-windows` (deferred): a qemu Windows build staging
  `warden-io-windows-arm64.exe` found by the lookup. macos-qemu stays out (Jeff,
  2026-11-23) unless `qemu-windows-guests` lands and he reopens it.
