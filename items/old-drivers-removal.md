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

## Not decided by Jeff yet, for the design to state

Claude's readings of that answer, in the brief and told to him: no fallback when a relay does not serve
the trust store; the ledger format and RELAY-05 stay out.

## For the designer

- A crude trial at buildwarden 2e0a1ea: with the old drivers and the Go relay deleted, `go build ./...`
  passes, and with the old drivers deleted the five separate drivers pass `go vet ./...` unchanged
  against it. No tests or builds were run. The drivers import only `relaycfg` of the relay's packages.
- `relaycfg/`, `collector/`, `ledger/` and `conformance/driver/stubrelay` stay. `relay/`'s tests are
  today part of the ledger's and collector's coverage. Find what the kit no longer needs with a deadcode
  run over a go.work of this repository and the five drivers.
- Relay v1.0.0-dev.1 serves `/ca.jks` (GUEST-59: alias, creation time and password as INIT-27's).
- `make sign` signs only the old warden-driver-vz, for the virtualization entitlement; warden itself is
  not signed by it. The separate vz driver signs in its own repository.
- buildwarden-relay's parity run builds the Go relay from a pinned buildwarden commit, so it keeps
  working; say whether it stays. Its AGENTS.md and docs/invariants.md point to the rules that move.
- `--driver container` is refused naming finch, podman and docker; the refusals of old container
  settings stay until 1.0. The four old plans in docs/design go, open points saved as ideas first.
- Saved ideas to fold in or close here: executor-initialize-conformance, claim-strict-read,
  go-relay-image-workflow-v1-tags, host-mode-specs-removal, hyperv-linked-copy-frozen,
  relay-base-image-check-cadence, vz-unused-linux-vm. Check each against the code first.
- Native: one build per released driver on its machine, and a Java build that downloads over HTTPS.
- BOOT-05 says `initialize` derives the baseline from the CA; the fetched trust store probably needs a
  declared change to it (program-doc-one-removal's f1). The program document still names M5 for it.
- RELAY-05 and the ledger's specification move after this item, in ledger-specs-move.
- 2026-12-28: driver-auto-install's design, with Jeff for approval when this was written, takes over part
  of this item. If it merges as designed: it already refuses `--driver container` (this item keeps the
  refusal); `make build` puts the old vz and container copies in dist/old/, where `make sign` signs vz's;
  releases and install.sh no longer ship the old container driver or push its two images. Left here: the
  code, the Makefile's dist/old/ lines, the default DRIVER, and tests that name the file by its path.
  Check what merged before designing. The idea driver-repos-old-container-named covers the driver
  repositories' own messages that name `--driver container`.
