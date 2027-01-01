# Queue

Written by `wf status -o`. Do not edit: the item files are the state.

## Items

| Item | Priority | State | Owed |
|---|---|---|---|
| program-land | 2 | working | build (cloud, waits for round-proof) |
| relay-claim-attempt-timeout | 2 | held |  |
| prebuilt-artifacts | 3 | held |  |
| program-end | 3 | queued | build (cloud, waits for program-land) |
| round-container | 3 | needs-host | design-review (jeff); validate/macos-finch (host:macos-finch, leased to host:macos-finch/macbook.attended-20270101T145302Z); validate/container-any (host:container-any, leased to host:container-any/macbook.attended-20270101T145302Z); validate/linux-any (host:linux-any, leased to host:linux-any/linux-amd64-tester1.attended-20261226T223641Z); validate/macos-any (host:macos-any, leased to host:macos-any/macbook.attended-20270101T145302Z) |
| round-firecracker | 3 | needs-host | design-review (jeff); validate/linux-kvm (host:linux-kvm, leased to host:linux-kvm/linux-amd64-tester1.attended-20261226T223641Z) |
| round-hyperv | 3 | needs-host | design-review (jeff); validate/windows-hyperv (host:windows-hyperv, leased to host:windows-hyperv/windows-desktop.attended-20270101T145321Z) |
| round-proof | 3 | queued | build (cloud, waits for round-registry) |
| round-qemu | 3 | needs-host | design-review (jeff); validate/macos-qemu (host:macos-qemu, leased to host:macos-qemu/macbook.attended-20270101T145302Z); validate/linux-kvm (host:linux-kvm, leased to host:linux-kvm/linux-amd64-tester1.attended-20261226T223641Z) |
| round-registry | 3 | queued | build (cloud, waits for round-container) |
| round-vz | 3 | needs-host | design-review (jeff); validate/macos-vz (host:macos-vz, leased to host:macos-vz/macbook.attended-20270101T145302Z) |
| failed-build-never-passes | 4 | queued | design (cloud, waits for program-land) |
| workdir-in-context | 4 | held |  |
| collector-failure-fails-open | 5 | queued | design (cloud, waits for program-land) |
| proxy-bypasses-relay | 6 | queued | design (cloud, waits for program-land) |
| relay-post-quantum-certificates | 6 | held |  |
| vm-from-host-path | 6 | held |  |
| configuration-bugfixes | 7 | held |  |
| runtime-former-values-removal | 8 | held |  |
| relay-parallel-hashing | 9 | held |  |
| vz-throughput-test | 10 | unknown | see Notes |
| qemu-build-vm-exit-watch | 11 | idea |  |
| qemu-windows-guests | 12 | idea |  |
| relay-no-collector-redirects | 15 | idea |  |
| disk-collector-refusal-ends-session | 18 | idea |  |
| claim-strict-read | 19 | idea |  |
| relay-gate-hardening | 21 | idea |  |
| conformance-build-connection-refused-under-load | 23 | idea |  |
| ledger-first-wording-leftovers | 24 | idea |  |
| relay-upstream-scheme-modes | 25 | idea |  |
| driver-forwards-upstream-ca | 26 | idea |  |
| collector-reconnect-resume | 27 | idea |  |
| specs-no-profile-no-seam-review | 28 | idea |  |
| relay-upstream-http2 | 29 | idea |  |
| ledger-key-check | 31 | held |  |
| prepared-image-metadata-file | 32 | idea |  |
| clean-doc-stale-containers | 33 | idea |  |
| relay-collector-roots | 34 | idea |  |
| driver-sighup-skips-teardown | 37 | idea |  |
| vz-reap-other-builds-relay | 38 | idea |  |
| loop-takes-failing-update-prs | 39 | idea |  |
| hyperv-clean-cross-account | 40 | idea |  |
| claim-port-unreachable-from-build | 42 | idea |  |
| loop-attended-host-round | 45 | idea |  |
| hyperv-service-restricted-identity | 46 | idea |  |
| hyperv-service-address-read-refusal | 47 | idea |  |
| relay-release-image-driver-integration | 48 | idea |  |
| driver-repos-bootstrap-check | 52 | idea |  |
| hyperv-service-native-host-calls | 54 | idea |  |
| vz-unused-linux-vm | 56 | idea |  |
| warden-driver-failed-after-claim | 57 | idea |  |
| relay-dns-not-in-ledger | 59 | idea |  |
| containerfile-across-drivers | 60 | idea |  |
| qemu-image-chain-layers | 61 | idea |  |
| shell-hold-deadlock | 62 | idea |  |
| check-purpose-lines | 65 | idea |  |
| allow-tag-through-direct-approval | 66 | idea |  |
| relay-claim-warden-adoption | 67 | idea |  |
| native-tick-removes-leased-worktree | 71 | idea |  |
| relay-vm-bootcfg-second-fetch-unrecorded | 72 | idea |  |
| specs-netstack-reused-port-flake | 73 | idea |  |
| guest-4-first-frame-source | 76 | idea |  |
| specs-memnet-lost-wakeup | 81 | idea |  |
| relay-throughput-tuning | 83 | idea |  |
| http-record-upstream-root | 84 | idea |  |
| appliance-check-capture-missed | 85 | idea |  |
| relay-vm-image-repository | 88 | idea |  |
| relay-vm-kernel-updates | 89 | idea |  |
| firecracker-unpacked-kernel | 91 | idea |  |
| host-mode-specs-removal | 92 | idea |  |
| program-doc-relay-simplify | 93 | idea |  |
| relay-xtask-appliance-ignores-cargo-target-dir | 94 | idea |  |
| driver-kit-shadowed-key-type-unchecked | 95 | idea |  |
| build-link-base-image-option | 96 | idea |  |
| container-pull-failure-called-driver-bug | 97 | idea |  |
| build-link-udp-excluded-port | 100 | idea |  |
| relay-reaches-host-public-address | 103 | idea |  |
| vz-relay-vm-nat-leases | 104 | idea |  |
| relay-parity-ca-comment | 105 | idea |  |
| container-guide-relay-package-image | 106 | idea |  |
| hyperv-prepare-tests-share-host-lock | 108 | idea |  |
| qemu-tcg-cloud-image-heartbeat-lost | 109 | idea |  |
| qemu-agents-doc-slips | 110 | idea |  |
| cloud-golangci-lint-version | 111 | idea |  |
| relay-release-rehearse-publish | 112 | idea |  |
| relay-bind-test-port-race | 113 | idea |  |
| firecracker-many-builds-tuning | 114 | idea |  |
| firecracker-keep-vms-names-ended-vm | 116 | idea |  |
| qemu-windows-seed-mtools-no-partition | 117 | idea |  |
| registry-spec-describe-divergence | 118 | idea |  |
| start-guest-spec | 120 | idea |  |
| driver-repos-guest-flag-wording | 121 | idea |  |
| registry-spec-published-divergence | 122 | idea |  |
| firecracker-stop-case-wording | 123 | idea |  |
| firecracker-keep-vms-says-running | 124 | idea |  |
| build-context-key-unread | 126 | idea |  |
| registry-spec-client-divergence | 127 | idea |  |
| release-source-mirror | 128 | idea |  |
| native-merge-hides-missing-clone | 129 | idea |  |
| native-git-refused-by-path-form | 130 | idea |  |
| guide-for-infrastructure-providers | 131 | idea |  |
| warden-test-driver-folders-left | 132 | idea |  |
| windows-script-extension-lost | 133 | idea |  |
| image-prepare-force-linux-ignored | 134 | idea |  |
| driver-upgrade-windows-rename-denied | 135 | idea |  |
| netns-image-no-source-offer | 136 | idea |  |
| container-base-image-asked-every-build | 137 | idea |  |
| clean-driver-failure-skips-rest | 138 | idea |  |
| registry-entries-auto-merge | 139 | idea |  |
| kit-firecracker-record-before-exec | 140 | idea |  |
| firecracker-wrapper-script-record | 141 | idea |  |
| driver-contract-specs-move | 143 | idea |  |
| implementer-guides | 144 | idea |  |
| user-guides-rework | 145 | idea |  |
| own-minimal-distribution | 148 | idea |  |
| netns-image-own-program | 149 | idea |  |
| hyperv-linux-guests | 150 | idea |  |
| multi-target-builds | 151 | idea |  |
| cross-architecture-linux-guests | 152 | idea |  |
| firecracker-jailer-snapshots | 153 | idea |  |
| firecracker-error-quotes-digest-list | 154 | idea |  |
| old-settings-letter-case | 155 | idea |  |
| specs-keep-alive-case-reset-flake | 156 | idea |  |
| inspect-cut-off-shown-as-failure | 157 | idea |  |
| ledger-format-suite | 158 | idea |  |
| specs-relay-unaffected-paths | 159 | idea |  |
| e2e-build-output-flake | 160 | idea |  |
| missing-build-output-log-named | 161 | idea |  |
| vz-unused-account-code | 162 | idea |  |
| exclusive-own-authority-debian-alpine | 163 | idea |  |
| java-store-epoch-old-red-hat | 164 | idea |  |
| macos-supported-root-trust | 165 | idea |  |
| hyperv-parallel-build-adapter-read | 166 | idea |  |
| vz-trust-line-on-empty-list | 167 | idea |  |
| vz-hdiutil-deprecated | 168 | idea |  |
| driver-release-notes-warden-installs | 169 | idea |  |
| specs-executor-answer-time-flake | 170 | idea |  |
| specs-tests-assume-linux | 171 | idea |  |
| windows-merge-task-stopped-at-midnight | 172 | idea |  |
| hyperv-service-release-cache-off | 173 | idea |  |

121 items have merged (`items/done/`).

## Needs Jeff, 2: past scoping, and needing a round with him

- round-container: design-review: the final design review, for security (the branch changes .github/workflows/release.yml, go.mod, go.sum, internal/container/relay.go), surface (the branch changes docs/guide.md, docs/releasing.md)
- round-firecracker: design-review: the final design review, for security (the branch changes .github/workflows/ci.yml, .github/workflows/release.yml, cmd/warden-driver-firecracker/main_test.go, go.mod, go.sum, internal/firecracker/driver.go, internal/firecracker/relay.go), surface (the branch changes cmd/warden-driver-firecracker/main_test.go, docs/driver.md, docs/installation.md, docs/releasing.md)
- round-hyperv: design-review: the final design review, for security (the branch changes .github/workflows/ci.yml, .github/workflows/release-service.yml, .github/workflows/release.yml, go.mod, go.sum, internal/hyperv/relay.go, internal/hyperv/testdata/describe.json, internal/hyperv/testdata/doctor/cache-not-created.txt, internal/hyperv/testdata/doctor/earlier-service-registered.txt, internal/hyperv/testdata/doctor/executor-stub.txt, internal/hyperv/testdata/doctor/manifest-unreadable.txt, internal/hyperv/testdata/doctor/ready.txt, internal/hyperv/testdata/doctor/relay-size-set.txt, internal/hyperv/testdata/doctor/service-another-protocol.txt, internal/hyperv/testdata/doctor/service-no-answer.txt, internal/hyperv/testdata/doctor/service-not-registered.txt, internal/hyperv/testdata/doctor/service-not-running.txt, internal/hyperv/testdata/doctor/service-not-the-service.txt, internal/hyperv/testdata/doctor/service-state-unreadable.txt), surface (the branch changes docs/driver.md, docs/releasing.md, docs/service.md)
- round-qemu: design-review: the final design review, for security (the branch changes .github/workflows/release.yml, cmd/warden-driver-qemu/main_test.go, go.mod, go.sum, internal/qemu/driver.go, internal/qemu/relay.go), surface (the branch changes cmd/warden-driver-qemu/main_test.go, docs/driver.md, docs/installation.md, docs/releasing.md)
- round-vz: design-review: the final design review, for security (the branch changes .github/workflows/release.yml, cmd/warden-driver-vz/kit_test.go, go.mod, go.sum, internal/vz/command.go, internal/vz/driver.go, internal/vz/relay.go), surface (the branch changes cmd/warden-driver-vz/kit_test.go, docs/guide.md)

## As Jeff chooses, 4: saved for scoping

- relay-claim-attempt-timeout: q2 (a hold, resumes program-end): Jeff, 2026-12-18: postponed, since the scoped ARP-broadcasting fix (relay-init-announce-address) covers the Windows startup slowness; it can happen after the program
- prebuilt-artifacts: q10 (a hold, resumes program-end): (q1 in the old loop) Hold (Jeff, 2026-11-21), replacing the K1 hold: until the componentization program (FLOW-20) completes. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the item returns to Design once for the delta the program's structure brings (K1's and later phases': the lookup beside the driver, relaysource, what a driver binary reports for host-files.json, BOOT-02), and that delta is reviewed (FLOW-06, FLOW-19). Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20); the item goes back to Design for the delta
- workdir-in-context: q1 (a hold, resumes program-end): Hold (Jeff, 2026-11-21), replacing the K1 hold: until the componentization program (FLOW-20) completes. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the item returns to Design once for the delta the program's structure brings (K1's and later phases': newRequest's refusal, the kit's work-directory backstop, the FROM check under the base image, start.base_image), and that delta is reviewed (FLOW-06, FLOW-19). Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20); the item goes back to Design for the delta
- relay-post-quantum-certificates: q1 (a hold, resumes program-end): Jeff, 2026-12-27: designed now, built after the componentization program lands
- vm-from-host-path: q1 (a hold, resumes program-end): Hold (Jeff, 2026-11-21): until the componentization program (FLOW-20) completes, though a security fix. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume, the design is written against the post-split qemu and firecracker drivers. Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20)
- configuration-bugfixes: q1 (a hold, resumes program-end): FLOW-20 freeze: not a program item and not exempt. Resume when Jeff says, or when the freeze ends. Recommended: resume it
- runtime-former-values-removal: q1 (a hold, resumes the change that prepares 1.0): Held until 1.0 (runtime-cli-project-path a4 (d), Jeff, 2026-11-15): resume in the change that prepares 1.0, and not before runtime-cli-project-path's PR has merged. Not a program item and not exempt from the FLOW-20 freeze. Recommended: resume it
- relay-parallel-hashing: q1 (a hold, resumes program-end): Not program work: built after the componentization program lands, as the other relay items filed on 2026-12-27
- qemu-build-vm-exit-watch: an idea to scope: The qemu driver does not watch the build VM, so a guest that powers off without completing waits for --timeout instead of failing at once
- qemu-windows-guests: an idea to scope: The qemu driver supports Windows guests
- relay-no-collector-redirects: an idea to scope: The relay follows no redirect from the collector on inputs, signals or outputs
- disk-collector-refusal-ends-session: an idea to scope: The disk collector refuses a capture before reading its body, so its trailer ends the relay's tunnel and the whole session
- claim-strict-read: an idea to scope: relay-claim's CLAIM-18 and CLAIM-28 let a relay read a claim body leniently: narrow them to a MUST refuse, with suite cases, once the Go relay is retired
- relay-gate-hardening: an idea to scope: Relay gate hardening: the open notes of M1's reviews (f8, f18, f22, f30 if not done, f31, and what later reviews file as notes)
- conformance-build-connection-refused-under-load: an idea to scope: Under four busy-loop processes the build's first request to the Go relay is now and then refused at port 80 just after the claim (2 of 30 runs of collector-outputs against relay-vm and relay-container; evidence/ledgerfirst-handler-order/load-rerun.md), failing whichever case made it: is it the relay answering its claim before it accepts, or the harness's sandbox?
- ledger-first-wording-leftovers: an idea to scope: After COLLOUT-26 was narrowed (collector-outputs v0.2.0), collector-inputs' Ordering prose ("the ledger request is opened first") and the comment on the harness relay's openLedger ("the session's first request (COLLOUT-26)") still state the old order
- relay-upstream-scheme-modes: an idea to scope: Relay upstream scheme modes: an upstream_tls claim field (as-requested, the configure-less default and today's behaviour; always, upgrading http to https; never, downgrading to http) with the upstream proxy field it needs, and an operator relay log of the received configuration, its interpretation and the scheme used upstream (not the ledger, whose metadata records the build's intent). After M2.
- driver-forwards-upstream-ca: an idea to scope: Drivers send upstream_ca_certs in the claim: explicitly configured, or by default the host's own CA certs forwarded at initialization; null only when HTTP-only is intended. The Rust relay has no built-in roots, so compromised keys can be revoked by the operator, not the relay release. Lands at M6.
- collector-reconnect-resume: an idea to scope: Relay reconnects to the collector after a ledger-stream failure and resumes recording, without affecting the build inside. Until then M2 fails closed: once the stream fails, the relay refuses further proxying and reports the failure at completion.
- specs-no-profile-no-seam-review: an idea to scope: buildwarden-specs has no loop profile, so a change to a seam specification there raises no design review and reaches the program trunk unseen by Jeff (COLLOUT-26 in ledgerfirst-handler-order): give it a profile whose triggers.seam covers its specification documents
- relay-upstream-http2: an idea to scope: Relay upstream over HTTP/2: the recorder renders the decoded HPACK fields into the plain-text, uncompressed HTTP/1.1-form header block that is both captured and hashed (order, names as received, repeated fields and cookie crumbs as separate lines, pseudo-headers onto the start line, the missing reason phrase), with the rendering rule written into the metadata spec. Additive: M2 stays HTTP/1.1 upstream, as Go does.
- ledger-key-check: q1 (a hold, resumes program-end): Jeff, 2026-12-27: designed now, built after the componentization program lands
- prepared-image-metadata-file: an idea to scope: A prepared image may carry an optional metadata file that names the image's hash, so that it is not confused with another image's when found apart from it, and is used as the image's metadata; prepared_by is then that metadata, not signed content of the vm-disk-chain payload (GLOBAL-12), and an image prepared once and shared between hosts (uploaded to S3, say) has a defined provenance
- clean-doc-stale-containers: an idea to scope: The CLI and drivers guides still say warden clean removes leftover containers and checks the runtime setting under qemu and vz, which configuration.md and clean.go say it no longer does
- relay-collector-roots: an idea to scope: Roots for an https collector_url: the Rust relay has no built-in roots, so M2 refuses an https direct collector at start (500); give the claim a way to name the collector's roots, kept apart from upstream_ca_certs (the build's trust).
- driver-sighup-skips-teardown: an idea to scope: A driver binary that receives SIGHUP ends without teardown: seen on vz when warden died while the driver was stopped (orphaned process group); nothing was left there, but qemu's VMs are child processes that could outlive it
- vz-reap-other-builds-relay: an idea to scope: vz reap exits 1 for a build that left nothing when another build's relay shares the 16-character command name and its executable cannot be read (f6 of k2-vz-binary, driver/vz/procs_darwin.go)
- loop-takes-failing-update-prs: an idea to scope: The loop takes over a failing automated update PR: wf notices an open PR with the update label whose CI failed and builds on its branch, as a fix for a red trunk
- hyperv-clean-cross-account: an idea to scope: hyperv's clean sweeps warden VMs by name and tells a live build by a lock in the current user's directory, so it cannot see another account's live build and can remove it
- claim-port-unreachable-from-build: an idea to scope: Specification rules and conformance cases for the environment's firewall in vm and container modes, so the appliance's rules are machine-checked: the claim port unreachable from the build side, and the build side's TCP 80 and 443 and DNS on 53, to any address, brought onto the relay
- loop-attended-host-round: an idea to scope: A native host round that needs Jeff at the machine: today an unattended session takes the step, gives it back, and only a second release raises a question
- hyperv-service-restricted-identity: an idea to scope: The Hyper-V service runs under a restricted service identity with reduced privileges, instead of LocalSystem with all of them
- hyperv-service-address-read-refusal: an idea to scope: The Hyper-V service answers host_failed, not nat_unusable, when its read of the host's addresses fails (note f7 of hyperv-service)
- relay-release-image-driver-integration: an idea to scope: Each relay release image is integration-tested on its platform's native host against the latest release of a known driver before the release is published, so a relay-VM startup script shared across drivers is proven per platform, not per item
- driver-repos-bootstrap-check: an idea to scope: A driver moved to its own repository leaves tier 1's bootstrap-surface check (BOOT-07) behind: a change to its holder, image files or bootstrap code is tied to bootstrap.md by no check, only by the security trigger
- hyperv-service-native-host-calls: an idea to scope: The Hyper-V network service calls the host natively (WMI) in place of PowerShell
- vz-unused-linux-vm: an idea to scope: The vz driver keeps an unused Linux VM constructor (NewLinuxVM, vz_create_linux_vm, with NAT and a shared directory) from when its relay ran in a VM; remove it (internal/vz/vm.go, vz_darwin_arm64.*, vz_stub.go)
- warden-driver-failed-after-claim: an idea to scope: warden at v0.7.0-dev.6 reports 'lost the connection to the relay' when a driver fails after relay-started (DRV-54's fourth row), losing the driver's fixable error, as the container driver's teardown removes the relay before the kit sends failed
- relay-dns-not-in-ledger: an idea to scope: buildwarden's overview.md says the relay records the build's DNS lookups, but the relay writes no ledger record for them and build-ledger v1 has none
- containerfile-across-drivers: an idea to scope: One Containerfile across drivers: a local-development Containerfile whose script release builds reuse, with the image overridden or a driver-specific FROM (today a Containerfile is per driver; Windows' PowerShell rules may differ)
- qemu-image-chain-layers: an idea to scope: A qemu build from an --image or a host-path FROM describes in its environment (vm-disk-chain) only the image's top file, not its backing chain, so the ledger does not cover the backing files' content
- shell-hold-deadlock: an idea to scope: warden shell dies after about 90 s idle: warden-io --hold's holdForShell ends in select {}, which Go's runtime declares a deadlock once no timer is left, killing the build container (kit cmd/warden-io/initialize.go, trunk too; seen on macos-finch in build-link-container's evidence)
- check-purpose-lines: an idea to scope: Every scenario a validation tool checks (the build-link tools' cases and lines, and their guide entries) carries at least a one-sentence reason: what it is necessary for or what it prevents. After the componentization program completes.
- allow-tag-through-direct-approval: an idea to scope: An agent may create a tag under Jeff's explicit approval, given as an attended action during the release
- relay-claim-warden-adoption: an idea to scope: warden adopts relay-claim-attempt-timeout's /healthz and startup times: relaycfg's bounded dials (1 s, retried to ~120 s), the health check gating a single claim (refuse a relay without a 200 answer, never through the proxy env), --verbose startup times, the Go relay's /healthz, then the drivers' relays; after relay-claim-attempt-timeout (Jeff, q1)
- native-tick-removes-leased-worktree: an idea to scope: native-tick.sh's clean_worktrees removes every clean detached worktree under .scratch, whatever its item, so a scheduled tick deletes the worktree an attended native session is validating in (it checks out origin/<branch> detached, as the native skill says) while that session's lease is live: at 2026-12-20T00:10Z the windows-desktop tick removed .scratch/buildwarden/buildwarden-driver-hyperv/build-link-hyperv mid-round, leased to host:windows-hyperv/windows-desktop.attended-20261220T000501Z until 20:05Z; keep a detached worktree whose item is open, or whose item's step a live lease holds
- relay-vm-bootcfg-second-fetch-unrecorded: an idea to scope: relay-vm intermittently records only one of two /bootstrap fetches as a 200 body (BOOTCFG-1/2 conformance, 1 of 6 runs at relay 6eae5136d69a on linux-amd64-tester1, 2026-12-20; evidence/m3-relay-host-mode/linux-kvm-6eae5136d69a.md)
- specs-netstack-reused-port-flake: an idea to scope: buildwarden-specs conformance/netstack TestCaptureTakesAReusedSourcePort failed once in CI (connection 2 from port 40000 refused) at 83525ec, a commit that does not touch netstack, and passes 20 of 20 locally: find why a reconnection from a reused source port is sometimes refused
- guest-4-first-frame-source: an idea to scope: GUEST-4 lets a bridge's own frame pass for the build environment's: the relay takes the first sender's MAC on the build link and then answers nobody else
- specs-memnet-lost-wakeup: an idea to scope: buildwarden-specs' in-memory frame pipe can hang its own tests: memnet's frameEnd Read (and Write) checks closed before it takes the queue's lock, so a Close in between wakes nobody and the call waits forever (CI on the program trunk at 64daf42, relay-guest-api/cases, 10 minute timeout; tests only, no released suite links memnet)
- relay-throughput-tuning: an idea to scope: Measure and tune the relay's throughput under concurrent load, which dominates its share of a build's time
- http-record-upstream-root: an idea to scope: Evaluate whether each HTTP record in the ledger names, as metadata, the root certificate the relay's upstream TLS connection was verified against
- appliance-check-capture-missed: an idea to scope: appliance check: its upstream capture can miss a DHCP DISCOVER (9 of 10) and stop the check
- relay-vm-image-repository: an idea to scope: The relay VM images move to a repository of their own, so that a kernel update is released without a relay release
- relay-vm-kernel-updates: an idea to scope: The relay VM image takes kernel security fixes at least as fast as Alpine ships them: today it moves only with Alpine's point releases, and by hand until the program reaches main
- firecracker-unpacked-kernel: an idea to scope: Give Firecracker an unpacked copy of the relay image's kernel (about 50 MB more), if skipping the unpacking at boot proves a large enough part of the relay's start to be worth it
- host-mode-specs-removal: an idea to scope: Host mode leaves relay-claim, relay-guest-api and the conformance harness, once vz has moved to the Linux VM and nothing runs it (the Go relay goes whole in the migration)
- program-doc-relay-simplify: an idea to scope: The program document stops naming the unikernel and host mode as forms of the relay, once relay-simplify has merged
- relay-xtask-appliance-ignores-cargo-target-dir: an idea to scope: cargo xtask appliance build reads the init and relay from <root>/target whatever CARGO_TARGET_DIR says, so with it set the image silently holds stale binaries
- driver-kit-shadowed-key-type-unchecked: an idea to scope: The driver kit does not refuse a key of the wrong type in the config file when the environment (or a flag) already sets that value: with WARDEN_CTR_CLI=docker, [driver.container] cli = 1 goes unreported, though DRV-C6 has the driver refuse it
- build-link-base-image-option: an idea to scope: make build-link pulls docker.io/library/alpine:3.20 in every case with no way to name another base image, so a native host's round stops at Docker Hub's anonymous pull limit
- container-pull-failure-called-driver-bug: an idea to scope: The container driver reports a base image that cannot be pulled (Docker Hub's rate limit, no network, a name that does not exist) as a bug in the driver, with the address to report it, though the fix is the user's
- build-link-udp-excluded-port: an idea to scope: The hyperv driver's build-link program fails at once when the TCP port it picked lies in a UDP port range Windows excludes: it listens on the same port by UDP and does not try another (evidence/minimal-vm-hyperv/windows-hyperv-3241358abef0.md, round 3)
- relay-reaches-host-public-address: an idea to scope: Through a VM driver's relay, a build reaches the services its host listens on at a public address, from inside the host's firewall: the relay refuses only private addresses, and QEMU's user network dials from the host itself
- vz-relay-vm-nat-leases: an idea to scope: Each vz build's relay VM takes a new DHCP lease from VZ's shared NAT with a random MAC address, which macOS's bootpd keeps for its lease time (a day by default), so a Mac that runs more builds than the NAT's pool holds in that time may find no lease and stop at the relay's boot
- relay-parity-ca-comment: an idea to scope: The parity run's comment (buildwarden-relay parity/driver/compare.go) says the two relays' CA and leaves have algorithms that differ on purpose; since relay-ecdsa-ca-windows-curl they are the same, RSA 2048 and ECDSA P-256, and are not compared only because they are random
- container-guide-relay-package-image: an idea to scope: The container driver's guide says no image of ghcr.io/buildwarden/relay is supported, which is untrue of the Rust relay's, from v1.0.0-dev.1 on
- hyperv-prepare-tests-share-host-lock: an idea to scope: Two buildwarden make test runs at once under one user fail in driver/hyperv's prepare tests, which share the image-prepare lock in the user's cache folder (driver/hostlock.go)
- qemu-tcg-cloud-image-heartbeat-lost: an idea to scope: Under slow emulation (qemu without KVM), a warden build from alpine:3.21 with the qemu driver stopped twice with 'build guest unresponsive (no heartbeat for 30s)' (cloud container, qemu 8.2.2, driver-qemu 3d549ec, 2026-12-25); with HVF on the Mac nine such builds passed, and the cause is not known
- qemu-agents-doc-slips: an idea to scope: driver-qemu's docs name two wrong things: AGENTS.md case 5's 'make assets' at the pin (it is 'make relay-vm', then 'ARCH=aarch64 tools/build-vm/build-initramfs.sh'), and the cache as ~/.cache/warden where macOS has ~/Library/Caches/warden (AGENTS.md case 7, docs/driver.md)
- cloud-golangci-lint-version: an idea to scope: The cloud session's golangci-lint is 2.14.0 while buildwarden's CI pins 2.15.0, and 2.14.0 fails make lint on the trunk (SA4023 in driver/hyperv/setup.go), so every build mark of a buildwarden branch is refused there
- relay-release-rehearse-publish: an idea to scope: A pull request's release dry run runs the publish job's image steps against a local registry, so a fault in them shows before a real tag
- relay-bind-test-port-race: an idea to scope: relay's TestBindSelfIP can fail when another listener takes one of its freed ports
- firecracker-many-builds-tuning: an idea to scope: Tune the firecracker driver for many builds at once: balance the host's CPUs and memory between relay and build VMs, by the slot count
- firecracker-keep-vms-names-ended-vm: an idea to scope: --keep-vms says that the build VM is still running when it has already ended
- qemu-windows-seed-mtools-no-partition: an idea to scope: On Linux with mtools installed, the qemu driver's Windows seed disk has no partition table, which its own comments say Windows needs, and TestGenerateWindowsSeedFAT fails (driver-qemu's code and the kit's frozen copy); CI has no mtools, so it skips the test
- registry-spec-describe-divergence: an idea to scope: The driver-registry specification's Known divergence R2 says a driver's describe does not give the statement, which is no longer so once driver-statement merges
- start-guest-spec: an idea to scope: The driver contract's start message names only the guest's system, so a driver that states two guests of one system (vm: and container:, or two architectures) cannot tell which was asked for; no driver states two today
- driver-repos-guest-flag-wording: an idea to scope: The vz and Firecracker drivers' guide, messages and the qemu driver's win-image-prep README still say --guest-os, which driver-selection replaces with --guest
- registry-spec-published-divergence: an idea to scope: The driver-registry specification's Known divergence R4 says BuildWarden's registry publishes nothing, which is no longer so once registry-publish merges
- firecracker-stop-case-wording: an idea to scope: Firecracker's AGENTS.md: the stopped-driver end case leaves no VMM for clean to kill, so its wording is out of date (seen in evidence/firecracker-one-file, the same at 05db28a)
- firecracker-keep-vms-says-running: an idea to scope: Firecracker's --keep-vms says it left the build VM running when its VMM has already ended (seen in evidence/firecracker-one-file)
- build-context-key-unread: an idea to scope: The configuration guide documents [build] context, and warden reads the key nowhere: a value set there is ignored in silence
- registry-spec-client-divergence: an idea to scope: The driver-registry specification's Known divergence R1 says there is no reference client, which is no longer so once driver-install merges
- release-source-mirror: an idea to scope: A driver's release dry run and publish fail whenever one pinned upstream source host (skarnet.org for utmps and skalibs) is down, as on 2026-12-27 for 3h on PR buildwarden-driver-qemu#7; decide whether fetch-sources.sh should also take a mirror such as Alpine's distfiles, which the design's No fallback rule now refuses
- native-merge-hides-missing-clone: an idea to scope: The native merge task logs 'idle: no merge owed' when the machine lacks a clone of the repository whose merge is owed (Windows, registry PR 2, 2026-12-27); wf native -check does fail on it
- native-git-refused-by-path-form: an idea to scope: A native session's git on the clones is refused unless written git -C .dev/checkouts/... from the root, and rev-parse and status in any form; it stalled vz-one-file on 2026-12-27. Say the relative form in the native skill and allow the two read-only commands
- guide-for-infrastructure-providers: an idea to scope: The guide should tell build infrastructure providers that they author warden.toml (drivers per guest system, provisioning, limits), and that BuildWarden is not a pass-through interface to different CI/CD providers (Jeff, 2026-12-27)
- warden-test-driver-folders-left: an idea to scope: cmd/warden's tests leave their warden-test-driver-* folders in the temporary directory: over 100 on the Mac, 2026-12-27 (testdriver_test.go makes it with os.MkdirTemp)
- windows-script-extension-lost: an idea to scope: A script for a Windows guest is always staged as build.ps1 and run by PowerShell, so --script build.bat fails there, while the conda-forge example says .cmd and .bat run via cmd
- image-prepare-force-linux-ignored: an idea to scope: warden image prepare --force does nothing for a Linux cloud image: the qemu driver declares the flag as re-acquiring a valid cached copy, and returns the cached one in silence
- driver-upgrade-windows-rename-denied: an idea to scope: On Windows, warden driver upgrade can fail with 'Access is denied' when it renames the new driver file over the one it has just run (seen once in CI, TestDriverRegistryWithAnAt)
- netns-image-no-source-offer: an idea to scope: buildwarden's own releases publish ghcr.io/buildwarden/netns, an Alpine image with GPL programs (iptables, BusyBox), with neither a link to their source nor an offer of it; decide whether the releases already out and those still to come before the old container driver goes need one
- container-base-image-asked-every-build: an idea to scope: The separate container drivers ask Docker Hub for a build's base image on every build, even when the machine has it: a validation round made 132 pulls in 38 minutes and hit the limit of 100 an hour (Windows with podman, 2026-12-28; the Mac's finch round hit it too), and while podman retries the user sees only 'Trying to pull…' for over a minute (evidence/container-release/container-any-57d68c2bbcb2.md). See relay-base-image-check-cadence, Jeff's once-an-hour cadence for the old relay image, and container-pull-failure-called-driver-bug, which the helper images' pull shares
- clean-driver-failure-skips-rest: an idea to scope: When a separate driver's clean fails, warden clean returns at once: it skips --cache, does not print how much was removed, and drops the error of a failed reap of a dead build (cmd/warden/clean.go, cleanBinary); the Firecracker driver's clean fails more often since firecracker-slot-record-dropped-silently
- registry-entries-auto-merge: an idea to scope: A pull request that adds a release's entries from an official driver repository merges by itself once structural tests pass (Jeff, 2026-12-28: he might set it up, after the program has landed on main)
- kit-firecracker-record-before-exec: an idea to scope: The frozen firecracker driver linked into warden records a VMM's /proc/<pid>/exe right after its start, when it can still name warden itself, so a kept VMM is later taken for gone (buildwarden driver/firecracker/vm_linux.go, startVMM and processRecord; fixed in the separate driver by its PR 9); the vz drivers' macOS test helper sleeper reads the process table as early (procs_darwin_test.go, there and in buildwarden driver/vz), not shown to fail
- firecracker-wrapper-script-record: an idea to scope: A firecracker on PATH that is a script which execs the real one is recorded in its slot's pid file as the shell, so its VMM, kept or left behind, is later taken for gone and never killed (buildwarden-driver-firecracker internal/firecracker/vm_linux.go, startedRecord)
- driver-contract-specs-move: an idea to scope: The driver contract's specification and its conformance suite move from buildwarden to buildwarden-specs, as the program plans, before the guide for people writing a driver
- implementer-guides: an idea to scope: buildwarden-specs gets human-readable guides for people writing their own driver or other component, beside the specifications (Jeff, 2026-12-28)
- user-guides-rework: an idea to scope: The documentation and quick-start guides are reworked across the repositories, once the old drivers are gone and the specifications have moved (Jeff, 2026-12-28)
- own-minimal-distribution: an idea to scope: Our own minimal distribution, beginning with a kernel we build for the relay's VM images, so that security fixes don't wait for Alpine's releases and unneeded parts go (Jeff, 2026-12-28; for after the program). The images take only the kernel, its modules and Hyper-V's boot stub from Alpine. See relay-vm-kernel-updates and relay-vm-image-repository
- netns-image-own-program: an idea to scope: The separate container drivers' network image as one small program of ours on an empty base, as the holder is, in place of Alpine's iptables, nftables and BusyBox, so that it holds no GPL programs (Claude's suggestion, 2026-12-28; for after the program). To settle: it applies or reads rules in iptables-legacy and nftables both; is legacy still needed?
- hyperv-linux-guests: an idea to scope: Linux guests on Hyper-V: the Hyper-V driver lists Windows guests only, so a Linux build on a Windows host needs a container driver (the open part of buildwarden's docs/design/hyperv-driver-plan.md, which old-drivers-removal deletes)
- multi-target-builds: an idea to scope: Several targets in one warden.toml, each with its guest, driver and inputs, and one command that builds them all (Phase 6 of buildwarden's docs/design/vm-driver-release-plan.md, which old-drivers-removal deletes)
- cross-architecture-linux-guests: an idea to scope: A Linux guest of another architecture than the host's, first linux/amd64 on Apple Silicon: Rosetta in a vz Linux guest, or qemu's emulation (open in buildwarden's docs/design/vm-driver-release-plan.md, which old-drivers-removal deletes)
- firecracker-jailer-snapshots: an idea to scope: Firecracker's jailer around each VMM, and builds started from a snapshot of a prepared VM (two design questions left open in buildwarden's docs/design/vm-driver-release-plan.md, which old-drivers-removal deletes)
- firecracker-error-quotes-digest-list: an idea to scope: When the relay's VM is killed, the Firecracker driver's error quotes the relay's console with its one line of over a hundred certificate digests, some 9 KB, in the message and again in the bug-report link (seen in vm-build-in-ci's CI, 2026-12-29)
- old-settings-letter-case: an idea to scope: warden refuses an old container setting only when its key is written in lower case: [Runtime] CLI in warden.toml is ignored without a word, though the docs say it is refused
- specs-keep-alive-case-reset-flake: an idea to scope: buildwarden-specs' own test of the relay-guest-api suite failed once in CI at 1839dcf, a commit with no Go change: the keep-alive case (GUEST-47) got 502 because the harness's origin reset a reused upstream connection (run 1 of the pull request 35 check)
- inspect-cut-off-shown-as-failure: an idea to scope: warden inspect prints a red cross and '1 unclosed channels' when a request was still open at the build's end, though the relay rule GUEST-61 cuts it off by design: say what it means, and that it can be the guest system's own traffic (seen on Hyper-V: Windows asking displaycatalog.mp.microsoft.com)
- ledger-format-suite: an idea to scope: The ledger format gets numbered requirements and a conformance suite in buildwarden-specs, as every other seam there has: ledger-specs-move moves its documents as they are
- specs-relay-unaffected-paths: an idea to scope: buildwarden-specs has no loop profile and buildwarden-relay's lists no native.unaffected.macos-any, so a README or comment change there sends the whole Mac round again (ledger-specs-move, 2026-12-29): state which paths a host's cases do not touch
- e2e-build-output-flake: an idea to scope: TestE2EBuild in buildwarden's cmd/warden can miss the fake driver's first line under load: it failed once in a full make test beside other work, and passed 3 of 3 alone
- missing-build-output-log-named: an idea to scope: When the build environment exits before anything was printed, warden's error sends the user to a build-output.log that does not exist
- vz-unused-account-code: an idea to scope: The vz driver's code that would create a `warden` account in the macOS guest and log it in (createWardenUser, enableAutoLogin, suppressSetupAssistant in internal/vz/image.go) is called by nothing, so `image prepare` makes no account and no user is logged in: remove it, or call it?
- exclusive-own-authority-debian-alpine: an idea to scope: Under exclusive trust a build on Debian or Alpine can add a certificate authority of its own, as on Red Hat style systems, where today the update-ca-certificates hook drops it
- java-store-epoch-old-red-hat: an idea to scope: On Enterprise Linux 8 and Amazon Linux 2 and 2023, update-ca-trust inside a build leaves the system's Java store with the image's public roots, because the baseline's SOURCE_DATE_EPOCH=0 makes their p11-kit fail on it; on Amazon Linux 2 the command also exits 1
- macos-supported-root-trust: an idea to scope: An officially supported way to trust a new root certificate in a macOS guest from the command line, in place of the trust file the separate vz driver writes before boot (executor-initialize-conformance; Jeff, 2026-12-29): research MDM enrolment, profiles, a logged-in administrator session and Apple's documentation
- hyperv-parallel-build-adapter-read: an idea to scope: A Hyper-V build can fail to start while another build's VM is being deleted on the same PC: segmentScript lists every VM's network adapters (Get-VMNetworkAdapter -All) and stops on any error; seen once on 2026-12-30, cause suspected, not reproduced (evidence: executor-initialize-conformance/windows-hyperv-084d2fbc738a.md)
- vz-trust-line-on-empty-list: an idea to scope: The separate vz driver says at every build that the image has trust settings of its own, though the list macOS itself makes is empty: say it only for a list with entries
- vz-hdiutil-deprecated: an idea to scope: macOS 27.2.1 warns that hdiutil attach and detach, which the separate vz driver uses on each build's disk copy, are deprecated in favour of diskutil: move before a later macOS drops them
- driver-release-notes-warden-installs: an idea to scope: The five drivers' release notes (each release.yml) still tell the user to download and check the file by hand, and vz's to put it in place of an old copy; a newer warden installs a driver itself, and v0.7.0-dev.10 does with warden driver install
- specs-executor-answer-time-flake: an idea to scope: buildwarden-specs' executor suite failed once in CI (INIT-42, 'the exit was reported before the last output had been answered', pull request 38 at b7eb633, a commit that does not touch it): the stand-in relay notes when it answered after the answer is on the wire, so a quick executor's next request can come before that time
- specs-tests-assume-linux: an idea to scope: Two tests of buildwarden-specs fail on a Mac, so `make check` there exits 2: TestClientFetch (conformance/launch) calls /bin/grep, which macOS has at /usr/bin/grep, and TestRunWithoutARuntime (executor-initialize) has a target file for os linux alone: make both run on macOS, or skip the second there?
- windows-merge-task-stopped-at-midnight: an idea to scope: The Windows merge task stopped starting after its midnight run on 2027-01-01 (76 missed runs, no error) and nothing said so: native/install-windows.ps1 repeats it for one day from a daily midnight trigger, where one trigger repeating without an end may avoid it (the cause is inferred, not proven), and the 6-hourly run could report a merge task that has not run for 30 minutes
- hyperv-service-release-cache-off: an idea to scope: buildwarden-driver-hyperv's release-service.yml leaves setup-go's cache on where release.yml turns it off: once the program is on main, main's ci writes a cache under the same key, and a later service/v* tag would build the LocalSystem program from it; set cache: false before the service's next release after v0.1.0

## Notes

- config.yaml names no profile for buildwarden/buildwarden-specs, so no gate runs there and no changed path raises a design review
- config.yaml names no profile for buildwarden/buildwarden-registry, so no gate runs there and no changed path raises a design review
- the profile of buildwarden/buildwarden-relay at program/componentization lists no triggers.surface: for these no changed path raises Jeff's design review, only an agent's word
- validate/macos-finch: the profile of buildwarden/buildwarden at main lists no native.checks.macos-finch, so a round after any change of the branch re-runs the whole suite
- validate/macos-vz: the profile of buildwarden/buildwarden at main lists no native.checks.macos-vz, so a round after any change of the branch re-runs the whole suite
- validate/windows-hyperv: the profile of buildwarden/buildwarden at main lists no native.checks.windows-hyperv, so a round after any change of the branch re-runs the whole suite
- validate/qemu-any: the profile of buildwarden/buildwarden at main lists no native.checks.qemu-any, so a round after any change of the branch re-runs the whole suite
- the profile of buildwarden/buildwarden-ai-workflow at main lists no triggers.seam, triggers.surface: for these no changed path raises Jeff's design review, only an agent's word
- validate/macos-any: the profile of buildwarden/buildwarden-ai-workflow at main lists no native.checks.macos-any, so a round after any change of the branch re-runs the whole suite
- the profile of buildwarden/buildwarden-driver-container at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- validate/macos-finch: the profile of buildwarden/buildwarden-driver-container at program/componentization lists no native.checks.macos-finch, so a round after any change of the branch re-runs the whole suite
- validate/container-any: the profile of buildwarden/buildwarden-driver-container at program/componentization lists no native.checks.container-any, so a round after any change of the branch re-runs the whole suite
- validate/linux-any: the profile of buildwarden/buildwarden-driver-container at program/componentization lists no native.checks.linux-any, so a round after any change of the branch re-runs the whole suite
- validate/macos-any: the profile of buildwarden/buildwarden-driver-container at program/componentization lists no native.checks.macos-any, so a round after any change of the branch re-runs the whole suite
- the profile of buildwarden/buildwarden-driver-firecracker at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- validate/linux-kvm: the profile of buildwarden/buildwarden-driver-firecracker at program/componentization lists no native.checks.linux-kvm, so a round after any change of the branch re-runs the whole suite
- the profile of buildwarden/buildwarden-driver-hyperv at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- validate/windows-hyperv: the profile of buildwarden/buildwarden-driver-hyperv at program/componentization lists no native.checks.windows-hyperv, so a round after any change of the branch re-runs the whole suite
- validate/macos-vz: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.macos-vz, so a round after any change of the branch re-runs the whole suite
- validate/macos-qemu: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.macos-qemu, so a round after any change of the branch re-runs the whole suite
- validate/macos-finch: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.macos-finch, so a round after any change of the branch re-runs the whole suite
- validate/linux-kvm: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.linux-kvm, so a round after any change of the branch re-runs the whole suite
- validate/windows-hyperv: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.windows-hyperv, so a round after any change of the branch re-runs the whole suite
- the profile of buildwarden/buildwarden-driver-qemu at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- validate/macos-qemu: the profile of buildwarden/buildwarden-driver-qemu at program/componentization lists no native.checks.macos-qemu, so a round after any change of the branch re-runs the whole suite
- validate/linux-kvm: the profile of buildwarden/buildwarden-driver-qemu at program/componentization lists no native.checks.linux-kvm, so a round after any change of the branch re-runs the whole suite
- the profile of buildwarden/buildwarden-driver-vz at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- validate/macos-vz: the profile of buildwarden/buildwarden-driver-vz at program/componentization lists no native.checks.macos-vz, so a round after any change of the branch re-runs the whole suite
- item vz-throughput-test: config.yaml names the profile buildwarden/buildwarden-driver-vz:loop-profile.yaml at origin/main: .dev/checkouts/buildwarden/buildwarden-driver-vz has no loop-profile.yaml at refs/remotes/origin/main
