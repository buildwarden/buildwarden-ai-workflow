# Remove the old drivers and the Go relay from warden, and reorganize its code

## What and why

The program's K3b and M6's last step in one item. Deletes the five old, pre-componentization drivers
and the Go relay from buildwarden/buildwarden, fetches the Java trust store from the relay, and
reorganizes what is left. The separate drivers' repositories do not change.
Brief, with the new layout and the commits: https://claude.ai/artifact/HbdetbXF6UQSqZcQMLNXRD.

## Decided by Jeff

- 2026-12-28 12:03 PT: "we should remove them all as a single item since I'd like for the codebase to
  be simplified and reorganized as part of that ask".
- 2026-12-28 12:17 PT, on the brief: "I do think we should remove the relay as well and replacing the
  logic for creating the trust-store with fetching it from the relay. Otherwise it looks correct".
- 2026-12-28 16:13 PT, on the finished design: "Approve as designed. We should file a follow-up item to add the
  CI job to the firecracker driver's testing which can use a pinned version of warden". So `firecracker.yml` goes
  here, and `vm-build-in-ci` adds it to the Firecracker driver's repository.

## Decided without Jeff

The design's Decisions 2 to 11, and:

- Claude's two readings of his answer, told to him in the brief: no fallback when a relay does not serve
  the trust store; the ledger format and RELAY-05 stay out.
- Merge order specs, relay, buildwarden, with no tag between them.
- `warden` keeps drivers' names in three small tables beside the preference list (Decision 5). This departs
  from the brief's "only the default preference list and the messages about old container settings do".
- `image list` and `image verify` go on past a driver that fails, and exit 1.
- The Firecracker workflow goes as the brief says, though it now tests the separate driver; saved as
  `vm-build-in-ci`.
- The old Hyper-V service is removed with `sc.exe` by whoever upgraded before uninstalling it. No hint is
  built into `warden`; the upgrade note has the lines.
- The Mac's live test stays on relay 0.1.0-dev.2, the last with a Mac program.
- Windows and macOS guests run the new agent only when their drivers move their kit pins.
- The relay's rules go to `docs/rules.md` there, with their numbers.

## Saved ideas checked against the code

| Idea | What this item does to it |
|---|---|
| go-relay-image-workflow-v1-tags | Closed: the workflow goes |
| hyperv-linked-copy-frozen | Closed: the copy goes |
| relay-base-image-check-cadence | Closed: only the old container driver built a relay from source; the separate one does not. Its own images are `container-base-image-asked-every-build` |
| vz-unused-linux-vm | Stays: the code is still in the separate vz driver |
| host-mode-specs-removal | Stays, and can start once this merges: nothing runs host mode then |
| claim-strict-read | Stays, and can start once this merges: the lenient reader was the Go relay's. It narrows a requirement, which is not in the brief |
| executor-initialize-conformance | Stays its own item: a suite and six fixes to the agent. Jeff put it in the program at M6's end, so it needs scoping before program-land |

The three that close are for Jeff to drop when this merges. New ideas from the four deleted plans:
hyperv-linux-guests, multi-target-builds, cross-architecture-linux-guests, firecracker-jailer-snapshots.

## Merge order

1. buildwarden/buildwarden-specs. 2. buildwarden/buildwarden-relay. 3. buildwarden/buildwarden.
All three out of draft first. No tag between them, and none after them for this item.

## Known

- A trial at buildwarden 1216a6c3 (2026-12-28) deleted 296 files, 49,485 lines. `go build ./...` passed after
  the calls were cut. With a `go.work`, all five separate drivers passed `go vet ./...` for each system they run
  on, tests included, and `go test ./...` on Linux but for qemu's `TestGenerateWindowsSeedFAT`, which is
  `qemu-windows-seed-mtools-no-partition`. The separate container driver's `make build` passed too.
  `cmd/warden`'s own tests were not converted, and no build was run.
- The program document still has K3b as one step per driver and says M5 where M6 retires the Go relay. It
  lives in buildwarden-ai-workflow, which this item does not change.
