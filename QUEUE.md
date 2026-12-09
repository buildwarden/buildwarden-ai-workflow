# Queue

Written by `wf status -o`. Do not edit: the item files are the state.

## Items

| Item | Priority | State | Owed |
|---|---|---|---|
| m1-relay-foundation | 1 | unknown | see Notes |
| native-merge-poller | 1 | pr-ready | merge (jeff) |
| program-land | 2 | unknown | see Notes |
| build-link-container | 3 | idea |  |
| build-link-firecracker | 3 | idea |  |
| build-link-hyperv | 3 | idea |  |
| build-link-qemu | 3 | idea |  |
| build-link-vz | 3 | idea |  |
| prebuilt-artifacts | 3 | unknown | see Notes |
| m2-relay-core | 4 | idea |  |
| workdir-in-context | 4 | unknown | see Notes |
| collector-failure-fails-open | 5 | idea |  |
| m5-truststore-endpoints | 6 | idea |  |
| vm-from-host-path | 6 | unknown | see Notes |
| configuration-bugfixes | 7 | unknown | see Notes |
| runtime-former-values-removal | 8 | unknown | see Notes |
| relay-exit-code-unreadable | 9 | unknown | see Notes |
| ci-macos-runner-unassigned | 10 | idea |  |
| qemu-build-vm-exit-watch | 11 | idea |  |
| qemu-windows-guests | 12 | idea |  |
| firecracker-firewalld-refused | 13 | idea |  |
| proxy-bypasses-relay | 14 | idea |  |
| relay-no-collector-redirects | 15 | idea |  |
| executor-initialize-conformance | 16 | idea |  |
| disk-collector-lenient-completion | 17 | idea |  |
| disk-collector-refusal-ends-session | 18 | idea |  |
| claim-strict-read | 19 | idea |  |
| ledgerfirst-handler-order | 20 | idea |  |

4 items have merged (`items/done/`).

## Needs Jeff, 1: only he can finish these

- native-merge-poller: merge: buildwarden/buildwarden-ai-workflow#20 into main

## As Jeff chooses, 4: saved for scoping

- build-link-container: an idea to scope: The container driver enforces and proves the build-link guarantee S3 defines, in its own native validation
- build-link-firecracker: an idea to scope: The firecracker driver enforces and proves the build-link guarantee S3 defines, in its own native validation
- build-link-hyperv: an idea to scope: The hyperv driver enforces and proves the build-link guarantee S3 defines, in its own native validation
- build-link-qemu: an idea to scope: The qemu driver enforces and proves the build-link guarantee S3 defines, in its own native validation
- build-link-vz: an idea to scope: The vz driver enforces and proves the build-link guarantee S3 defines, in its own native validation
- m2-relay-core: an idea to scope: M2: relay-core on the Linux appliance and the OCI image, over the kernel path, with UDP and DNS on the build link
- collector-failure-fails-open: an idea to scope: A collector failure on build-script, bootstrap or cwd reaches the build as 404, so a bootstrap config that failed to load reads as no config and exclusive trust silently becomes append (fails open)
- m5-truststore-endpoints: an idea to scope: M5: truststore endpoints, JKS and PKCS12, specified in buildwarden-specs first and served by the Rust relay from relay-core, unrecorded, with keytool integration tests (absorbs S2)
- ci-macos-runner-unassigned: an idea to scope: GitHub-hosted macOS arm64 jobs are intermittently never given a runner and cancelled at 15 minutes (relay#8 run 48365518025; ai-workflow main runs on 2026-12-03 and 2026-12-09), turning ci-ok red with no code at fault
- qemu-build-vm-exit-watch: an idea to scope: The qemu driver does not watch the build VM, so a guest that powers off without completing waits for --timeout instead of failing at once
- qemu-windows-guests: an idea to scope: The qemu driver supports Windows guests
- firecracker-firewalld-refused: an idea to scope: Firecracker setup and doctor refuse on any host running firewalld, even after the upstream TAPs are in the trusted zone the fix names
- proxy-bypasses-relay: an idea to scope: The executor and the reference claimant honour HTTP_PROXY and NO_PROXY, so a build's requests, and the claim with its tokens, can reach a proxy in place of the relay
- relay-no-collector-redirects: an idea to scope: The relay follows no redirect from the collector on inputs, signals or outputs
- executor-initialize-conformance: an idea to scope: At M6's last step, the executor's initialize and bootstrap.Parse meet executor-initialize and bootstrap-config, vz stops passing --ip, and the executor gets its conformance suite
- disk-collector-lenient-completion: an idea to scope: The disk collector reads the completion leniently, and a completion with no exit_code is recorded as success
- disk-collector-refusal-ends-session: an idea to scope: The disk collector refuses a capture before reading its body, so its trailer ends the relay's tunnel and the whole session
- claim-strict-read: an idea to scope: relay-claim's CLAIM-18 and CLAIM-28 let a relay read a claim body leniently: narrow them to a MUST refuse, with suite cases, once the Go relay is retired
- ledgerfirst-handler-order: an idea to scope, which blocks m2-relay-core, itself not in flight: collector-outputs' ledgerFirst reads handler-entry order as send order, so it fails now and then on a relay that meets COLLOUT-26 over the claim tunnel

## Notes

- native-merge-poller: validate/windows-any: buildwarden/buildwarden-ai-workflow lists no native.unaffected.windows-any, so every change of its branch re-runs the host
- the profile of buildwarden/buildwarden-ai-workflow at main lists no triggers.seam, triggers.surface: for these no changed path raises Jeff's design review, only an agent's word
- item m1-relay-foundation: no clone of buildwarden/buildwarden-relay: run git clone https://github.com/buildwarden/buildwarden-relay.git .dev/checkouts/buildwarden/buildwarden-relay
- item program-land: no clone of buildwarden/buildwarden: run git clone https://github.com/buildwarden/buildwarden.git .dev/checkouts/buildwarden/buildwarden
- item prebuilt-artifacts: no clone of buildwarden/buildwarden: run git clone https://github.com/buildwarden/buildwarden.git .dev/checkouts/buildwarden/buildwarden
- item workdir-in-context: no clone of buildwarden/buildwarden: run git clone https://github.com/buildwarden/buildwarden.git .dev/checkouts/buildwarden/buildwarden
- item vm-from-host-path: no clone of buildwarden/buildwarden: run git clone https://github.com/buildwarden/buildwarden.git .dev/checkouts/buildwarden/buildwarden
- item configuration-bugfixes: no clone of buildwarden/buildwarden: run git clone https://github.com/buildwarden/buildwarden.git .dev/checkouts/buildwarden/buildwarden
- item runtime-former-values-removal: no clone of buildwarden/buildwarden: run git clone https://github.com/buildwarden/buildwarden.git .dev/checkouts/buildwarden/buildwarden
- item relay-exit-code-unreadable: no clone of buildwarden/buildwarden: run git clone https://github.com/buildwarden/buildwarden.git .dev/checkouts/buildwarden/buildwarden
