# Queue

Written by `wf status -o`. Do not edit: the item files are the state.

## Items

| Item | Priority | State | Owed |
|---|---|---|---|
| program-land | 2 | held |  |
| relay-claim-attempt-timeout | 2 | held |  |
| prebuilt-artifacts | 3 | held |  |
| container-micro-drivers | 4 | queued | design (cloud, waits for driver-selection) |
| container-one-file | 4 | needs-jeff | design-review (jeff); build (host:container-any, waits for design-review) |
| container-release | 4 | queued | build (cloud, waits for driver-release) |
| driver-auto-install | 4 | queued | design (cloud, waits for driver-install) |
| driver-install | 4 | queued | design (cloud, waits for driver-selection) |
| driver-release | 4 | needs-jeff | design-review (jeff); build (cloud, waits for design-review) |
| driver-selection | 4 | working | build (cloud, waits for q1) |
| explicit-build-input | 4 | queued | design (cloud, waits for driver-selection) |
| explicit-build-input-firecracker | 4 | queued | build (cloud, waits for explicit-build-input) |
| firecracker-one-file | 4 | needs-jeff | design-review (jeff) |
| firecracker-release | 4 | queued | build (cloud, waits for driver-release) |
| hyperv-release | 4 | queued | build (cloud, waits for driver-release) |
| registry-publish | 4 | needs-jeff | design-review (jeff); build (cloud, waits for design-review) |
| vz-one-file | 4 | needs-host | design-review (jeff); validate/macos-vz (host:macos-vz) |
| vz-release | 4 | queued | build (cloud, waits for driver-release) |
| workdir-in-context | 4 | held |  |
| collector-failure-fails-open | 5 | idea |  |
| vm-from-host-path | 6 | held |  |
| configuration-bugfixes | 7 | held |  |
| runtime-former-values-removal | 8 | held |  |
| relay-exit-code-unreadable | 9 | held |  |
| qemu-build-vm-exit-watch | 11 | idea |  |
| qemu-windows-guests | 12 | idea |  |
| proxy-bypasses-relay | 14 | idea |  |
| relay-no-collector-redirects | 15 | idea |  |
| executor-initialize-conformance | 16 | idea |  |
| disk-collector-lenient-completion | 17 | idea |  |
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
| relay-tls-aws-lc-rs | 30 | idea |  |
| ledger-pq-signature | 31 | idea |  |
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
| podman-proxy-env-in-build | 58 | idea |  |
| relay-dns-not-in-ledger | 59 | idea |  |
| containerfile-across-drivers | 60 | idea |  |
| qemu-image-chain-layers | 61 | idea |  |
| shell-hold-deadlock | 62 | idea |  |
| check-purpose-lines | 65 | idea |  |
| allow-tag-through-direct-approval | 66 | idea |  |
| relay-claim-warden-adoption | 67 | idea |  |
| relay-base-image-check-cadence | 70 | idea |  |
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
| containerfile-run-chain-failure-ignored | 90 | idea |  |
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
| go-relay-image-workflow-v1-tags | 107 | idea |  |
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
| hyperv-linked-copy-frozen | 119 | idea |  |
| start-guest-spec | 120 | idea |  |
| driver-repos-guest-flag-wording | 121 | idea |  |
| registry-spec-published-divergence | 122 | idea |  |
| firecracker-stop-case-wording | 123 | idea |  |
| firecracker-keep-vms-says-running | 124 | idea |  |

88 items have merged (`items/done/`).

## Needs Jeff, 2: past scoping, and needing a round with him

- container-one-file: design-review: the final design review, for security (the branch changes .github/workflows/ci.yml, Makefile, cmd/warden-driver-container/static_test.go, go.mod, go.sum, internal/container/buildlink_test.go, internal/container/command.go, internal/container/container.go, internal/container/guestfiles/.gitignore, internal/container/guestfiles/embedded.go, internal/container/guestfiles/embedded_test.go, internal/container/guestfiles/guestfiles.go, internal/container/guestfiles/stub.go, internal/container/guestfiles/stub_test.go, internal/container/guestfiles_test.go, internal/container/images.go, internal/container/sourcetree.go, internal/container/sourcetree_test.go, tools/build-link/main.go), surface (the branch changes cmd/warden-driver-container/static_test.go, docs/guide.md, docs/how-it-works.md)
- driver-release: design-review: the final design review, for surface (new releases with named files, the installation page's From a release, make build VERSION, the maintainers' program driver-release, describe's version and instructions link), security (a new workflow whose publish job can write releases and publishes programs that others run)
- driver-selection: q1 (blocks build): Decision 9's table states the linked qemu copy for every host, and the linux-kvm case says that with a PATH lacking firecracker a build uses qemu. linux-kvm found the selection right but the build fails: the linked copy always starts QEMU with -machine virt (driver/qemu/vm.go:38, :110), an Arm machine that qemu-system-x86_64 lacks, so on any linux/amd64 host without firecracker every default build now fails at boot (before, the default there was a container build). The trunk fails the same with --driver qemu; the linked copy is frozen, so fixing its x86 machine belongs to buildwarden-driver-qemu, whose own binary on PATH passes the same build. Changing the table changes a default and that native case, so it is yours. Which should the branch do? (Depends on it: linked.go's linkedNeeds, the drivers guide's table, the design's Decision 9 and linux-kvm case, and their tests.)
- firecracker-one-file: design-review: the final design review, for security (the branch changes .github/workflows/ci.yml, Makefile, cmd/warden-driver-firecracker/main.go, cmd/warden-driver-firecracker/main_test.go, go.mod, go.sum, internal/firecracker/buildlink_test.go, internal/firecracker/command_test.go, internal/firecracker/deliver_linux.go, internal/firecracker/doctor.go, internal/firecracker/driver_linux.go, internal/firecracker/environment.go, internal/firecracker/guestfiles/.gitignore, internal/firecracker/guestfiles/embedded.go, internal/firecracker/guestfiles/embedded_test.go, internal/firecracker/guestfiles/guestfiles.go, internal/firecracker/guestfiles/stub.go, internal/firecracker/guestfiles/stub_test.go, internal/firecracker/guestfiles_linux_test.go, internal/firecracker/guestfiles_test.go, internal/firecracker/preflight.go, internal/firecracker/preflight_test.go, internal/firecracker/relay_test.go, tools/build-link/main.go, tools/firecracker-vm/build-kernel.sh), surface (the branch changes cmd/warden-driver-firecracker/main.go, cmd/warden-driver-firecracker/main_test.go, docs/driver.md, docs/installation.md)
- registry-publish: design-review: the final design review, for security (publishes the list of programs warden will install by default, and adds the one workflow that may change it), surface (a public address, the command registry add with its messages and exit codes, make conformance, README changes)
- vz-one-file: design-review: the final design review, for security (the branch changes .github/workflows/ci.yml, Makefile, cmd/warden-driver-vz/kit_test.go, go.mod, go.sum, internal/vz/command.go, internal/vz/driver.go, internal/vz/guestfiles/.gitignore, internal/vz/guestfiles/embedded.go, internal/vz/guestfiles/embedded_test.go, internal/vz/guestfiles/guestfiles.go, internal/vz/guestfiles/stub.go, internal/vz/guestfiles/stub_test.go, internal/vz/guestfiles_test.go, internal/vz/image.go, internal/vz/relay_test.go), surface (the branch changes cmd/warden-driver-vz/kit_test.go, docs/guide.md, docs/how-it-works.md)

## As Jeff chooses, 4: saved for scoping

- program-land: q1 (a hold, resumes every program trunk has the program's last phase merged): Held until the program's end (program-north-star Decision 12): program-land lands the componentization program, so it starts only once every program trunk has the program's last phase merged. Resume then, or earlier on Jeff's word for an early landing. Recommended: resume it
- relay-claim-attempt-timeout: q2 (a hold, resumes program-end): Jeff, 2026-12-18: postponed, since the scoped ARP-broadcasting fix (relay-init-announce-address) covers the Windows startup slowness; it can happen after the program
- prebuilt-artifacts: q10 (a hold, resumes program-end): (q1 in the old loop) Hold (Jeff, 2026-11-21), replacing the K1 hold: until the componentization program (FLOW-20) completes. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the item returns to Design once for the delta the program's structure brings (K1's and later phases': the lookup beside the driver, relaysource, what a driver binary reports for host-files.json, BOOT-02), and that delta is reviewed (FLOW-06, FLOW-19). Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20); the item goes back to Design for the delta
- workdir-in-context: q1 (a hold, resumes program-end): Hold (Jeff, 2026-11-21), replacing the K1 hold: until the componentization program (FLOW-20) completes. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the item returns to Design once for the delta the program's structure brings (K1's and later phases': newRequest's refusal, the kit's work-directory backstop, the FROM check under the base image, start.base_image), and that delta is reviewed (FLOW-06, FLOW-19). Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20); the item goes back to Design for the delta
- collector-failure-fails-open: an idea to scope: A collector failure on build-script, bootstrap or cwd reaches the build as 404, so a bootstrap config that failed to load reads as no config and exclusive trust silently becomes append (fails open)
- vm-from-host-path: q1 (a hold, resumes program-end): Hold (Jeff, 2026-11-21): until the componentization program (FLOW-20) completes, though a security fix. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume, the design is written against the post-split qemu and firecracker drivers. Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20)
- configuration-bugfixes: q1 (a hold, resumes program-end): FLOW-20 freeze: not a program item and not exempt. Resume when Jeff says, or when the freeze ends. Recommended: resume it
- runtime-former-values-removal: q1 (a hold, resumes the change that prepares 1.0): Held until 1.0 (runtime-cli-project-path a4 (d), Jeff, 2026-11-15): resume in the change that prepares 1.0, and not before runtime-cli-project-path's PR has merged. Not a program item and not exempt from the FLOW-20 freeze. Recommended: resume it
- relay-exit-code-unreadable: q1 (a hold, resumes program-end): FLOW-20 freeze: not a program item and not exempt (not a fix for a regression on main under FLOW-09, nor a security fix). Resume when Jeff says, or when the freeze ends. Recommended: resume it
- qemu-build-vm-exit-watch: an idea to scope: The qemu driver does not watch the build VM, so a guest that powers off without completing waits for --timeout instead of failing at once
- qemu-windows-guests: an idea to scope: The qemu driver supports Windows guests
- proxy-bypasses-relay: an idea to scope: The executor and the reference claimant honour HTTP_PROXY and NO_PROXY, so a build's requests, and the claim with its tokens, can reach a proxy in place of the relay
- relay-no-collector-redirects: an idea to scope: The relay follows no redirect from the collector on inputs, signals or outputs
- executor-initialize-conformance: an idea to scope: At M6's last step, the executor's initialize and bootstrap.Parse meet executor-initialize and bootstrap-config, vz stops passing --ip, and the executor gets its conformance suite
- disk-collector-lenient-completion: an idea to scope: The disk collector reads the completion leniently, and a completion with no exit_code is recorded as success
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
- relay-tls-aws-lc-rs: an idea to scope: Relay TLS on aws-lc-rs: a FIPS-validated provider that opens government infrastructure, with every hybrid group and ML-DSA, as a named exception to the pure-Rust rule (cc, cmake). Switch early if rustls-graviola blocks the Hermit build of the relay (M3).
- ledger-pq-signature: an idea to scope: Post-quantum ledger signing: a new ledger v1 scheme (composite ML-DSA-65 + Ed25519 per record, or periodic ML-DSA seal records), the claim member for the PQ key, scheme dispatch in every reader (Go kit, warden inspect, both suites), and out-of-band pinning of the PQ key. Runs alongside M2, which signs ed25519-sha512 through a scheme-generic signer.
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
- podman-proxy-env-in-build: an idea to scope: Under podman the container driver's build container inherits the host's HTTP_PROXY and HTTPS_PROXY (podman's --http-proxy defaults to true), so a build's HTTP clients aim at a proxy the build namespace cannot reach instead of the relay
- relay-dns-not-in-ledger: an idea to scope: buildwarden's overview.md says the relay records the build's DNS lookups, but the relay writes no ledger record for them and build-ledger v1 has none
- containerfile-across-drivers: an idea to scope: One Containerfile across drivers: a local-development Containerfile whose script release builds reuse, with the image overridden or a driver-specific FROM (today a Containerfile is per driver; Windows' PowerShell rules may differ)
- qemu-image-chain-layers: an idea to scope: A qemu build from an --image or a host-path FROM describes in its environment (vm-disk-chain) only the image's top file, not its backing chain, so the ledger does not cover the backing files' content
- shell-hold-deadlock: an idea to scope: warden shell dies after about 90 s idle: warden-io --hold's holdForShell ends in select {}, which Go's runtime declares a deadlock once no timer is left, killing the build container (kit cmd/warden-io/initialize.go, trunk too; seen on macos-finch in build-link-container's evidence)
- check-purpose-lines: an idea to scope: Every scenario a validation tool checks (the build-link tools' cases and lines, and their guide entries) carries at least a one-sentence reason: what it is necessary for or what it prevents. After the componentization program completes.
- allow-tag-through-direct-approval: an idea to scope: An agent may create a tag under Jeff's explicit approval, given as an attended action during the release
- relay-claim-warden-adoption: an idea to scope: warden adopts relay-claim-attempt-timeout's /healthz and startup times: relaycfg's bounded dials (1 s, retried to ~120 s), the health check gating a single claim (refuse a relay without a 200 answer, keep following the proxy env), --verbose startup times, the Go relay's /healthz, then the drivers' relays; after relay-claim-attempt-timeout (Jeff, q1)
- relay-base-image-check-cadence: an idea to scope: The container driver's relay-from-source build (container.go, FROM alpine:latest) checks the base image against Docker Hub on every build, so a build-link run makes about twenty checks and hits the anonymous pull limit (429s on linux-amd64-tester1, 2026-12-18: docker rootful cases 3 and 4, docker rootless case 4): check it at a cadence, at most once an hour (Jeff)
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
- containerfile-run-chain-failure-ignored: an idea to scope: A Containerfile RUN whose && chain fails before its last command does not fail the build when another RUN follows: warden runs every RUN in one set -e script, where `RUN false && echo x` is passed over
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
- go-relay-image-workflow-v1-tags: an idea to scope: buildwarden's relay-image workflow pushes ghcr.io/buildwarden/relay at any v* tag, so a buildwarden v1 tag before the Go relay is retired could overwrite a Rust relay release's image tag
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
- hyperv-linked-copy-frozen: an idea to scope: buildwarden's AGENTS.md declares every driver's copy frozen but the hyperv driver's
- start-guest-spec: an idea to scope: The driver contract's start message names only the guest's system, so a driver that states two guests of one system (vm: and container:, or two architectures) cannot tell which was asked for; no driver states two today
- driver-repos-guest-flag-wording: an idea to scope: The vz and Firecracker drivers' guide, messages and the qemu driver's win-image-prep README still say --guest-os, which driver-selection replaces with --guest
- registry-spec-published-divergence: an idea to scope: The driver-registry specification's Known divergence R4 says BuildWarden's registry publishes nothing, which is no longer so once registry-publish merges
- firecracker-stop-case-wording: an idea to scope: Firecracker's AGENTS.md: the stopped-driver end case leaves no VMM for clean to kill, so its wording is out of date (seen in evidence/firecracker-one-file, the same at 05db28a)
- firecracker-keep-vms-says-running: an idea to scope: Firecracker's --keep-vms says it left the build VM running when its VMM has already ended (seen in evidence/firecracker-one-file)

## Notes

- config.yaml names no profile for buildwarden/buildwarden-specs, so no gate runs there and no changed path raises a design review
- the profile of buildwarden/buildwarden-relay at program/componentization lists no triggers.surface: for these no changed path raises Jeff's design review, only an agent's word
- validate/macos-finch: the profile of buildwarden/buildwarden at main lists no native.checks.macos-finch, so a round after any change of the branch re-runs the whole suite
- validate/macos-vz: the profile of buildwarden/buildwarden at main lists no native.checks.macos-vz, so a round after any change of the branch re-runs the whole suite
- validate/windows-hyperv: the profile of buildwarden/buildwarden at main lists no native.checks.windows-hyperv, so a round after any change of the branch re-runs the whole suite
- validate/qemu-any: the profile of buildwarden/buildwarden at main lists no native.checks.qemu-any, so a round after any change of the branch re-runs the whole suite
- validate/macos-finch: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.macos-finch, so a round after any change of the branch re-runs the whole suite
- validate/container-any: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.container-any, so a round after any change of the branch re-runs the whole suite
- the profile of buildwarden/buildwarden-driver-container at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- validate/macos-finch: the profile of buildwarden/buildwarden-driver-container at program/componentization lists no native.checks.macos-finch, so a round after any change of the branch re-runs the whole suite
- validate/container-any: the profile of buildwarden/buildwarden-driver-container at program/componentization lists no native.checks.container-any, so a round after any change of the branch re-runs the whole suite
- validate/macos-any: the profile of buildwarden/buildwarden-driver-container at program/componentization lists no native.checks.macos-any, so a round after any change of the branch re-runs the whole suite
- validate/macos-vz: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.macos-vz, so a round after any change of the branch re-runs the whole suite
- validate/linux-kvm: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.linux-kvm, so a round after any change of the branch re-runs the whole suite
- validate/windows-hyperv: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.windows-hyperv, so a round after any change of the branch re-runs the whole suite
- driver-install: validate/linux-any: buildwarden/buildwarden lists no native.unaffected.linux-any, so every change of its branch re-runs the host
- driver-install: validate/windows-any: buildwarden/buildwarden lists no native.unaffected.windows-any, so every change of its branch re-runs the host
- validate/macos-any: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.macos-any, so a round after any change of the branch re-runs the whole suite
- validate/linux-any: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.linux-any, so a round after any change of the branch re-runs the whole suite
- validate/windows-any: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.windows-any, so a round after any change of the branch re-runs the whole suite
- validate/macos-qemu: the profile of buildwarden/buildwarden at program/componentization lists no native.checks.macos-qemu, so a round after any change of the branch re-runs the whole suite
- the profile of buildwarden/buildwarden-driver-qemu at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- validate/macos-qemu: the profile of buildwarden/buildwarden-driver-qemu at program/componentization lists no native.checks.macos-qemu, so a round after any change of the branch re-runs the whole suite
- validate/linux-kvm: the profile of buildwarden/buildwarden-driver-qemu at program/componentization lists no native.checks.linux-kvm, so a round after any change of the branch re-runs the whole suite
- explicit-build-input: validate/macos-vz: buildwarden/buildwarden-driver-container lists no native.unaffected.macos-vz, so every change of its branch re-runs the host
- explicit-build-input: validate/macos-qemu: buildwarden/buildwarden-driver-container lists no native.unaffected.macos-qemu, so every change of its branch re-runs the host
- explicit-build-input: validate/linux-kvm: buildwarden/buildwarden-driver-container lists no native.unaffected.linux-kvm, so every change of its branch re-runs the host
- explicit-build-input: validate/macos-vz: buildwarden/buildwarden-driver-qemu lists no native.unaffected.macos-vz, so every change of its branch re-runs the host
- explicit-build-input: validate/container-any: buildwarden/buildwarden-driver-qemu lists no native.unaffected.container-any, so every change of its branch re-runs the host
- validate/macos-vz: the profile of buildwarden/buildwarden-driver-container at program/componentization lists no native.checks.macos-vz, so a round after any change of the branch re-runs the whole suite
- validate/macos-qemu: the profile of buildwarden/buildwarden-driver-container at program/componentization lists no native.checks.macos-qemu, so a round after any change of the branch re-runs the whole suite
- validate/linux-kvm: the profile of buildwarden/buildwarden-driver-container at program/componentization lists no native.checks.linux-kvm, so a round after any change of the branch re-runs the whole suite
- validate/macos-vz: the profile of buildwarden/buildwarden-driver-qemu at program/componentization lists no native.checks.macos-vz, so a round after any change of the branch re-runs the whole suite
- validate/container-any: the profile of buildwarden/buildwarden-driver-qemu at program/componentization lists no native.checks.container-any, so a round after any change of the branch re-runs the whole suite
- the profile of buildwarden/buildwarden-driver-firecracker at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- validate/linux-kvm: the profile of buildwarden/buildwarden-driver-firecracker at program/componentization lists no native.checks.linux-kvm, so a round after any change of the branch re-runs the whole suite
- the profile of buildwarden/buildwarden-driver-hyperv at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- validate/windows-hyperv: the profile of buildwarden/buildwarden-driver-hyperv at program/componentization lists no native.checks.windows-hyperv, so a round after any change of the branch re-runs the whole suite
- config.yaml names no profile for buildwarden/buildwarden-registry, so no gate runs there and no changed path raises a design review
- the profile of buildwarden/buildwarden-driver-vz at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- validate/macos-vz: the profile of buildwarden/buildwarden-driver-vz at program/componentization lists no native.checks.macos-vz, so a round after any change of the branch re-runs the whole suite
