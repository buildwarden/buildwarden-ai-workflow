# Queue

Written by `wf status -o`. Do not edit: the item files are the state.

## Items

| Item | Priority | State | Owed |
|---|---|---|---|
| program-land | 2 | held |  |
| relay-claim-attempt-timeout | 2 | needs-jeff | design (cloud, waits for q1) |
| build-link-container | 3 | needs-host | validate/linux-any (host:linux-any, leased to host:linux-any/linux-amd64-tester1.attended-20261218T213922Z) |
| build-link-firecracker | 3 | pr-ready | merge (machine:windows-desktop) |
| build-link-hyperv | 3 | needs-jeff | design (cloud, waits for q1) |
| build-link-vz | 3 | needs-host | validate/macos-vz (host:macos-vz) |
| prebuilt-artifacts | 3 | held |  |
| hyperv-make-disk-refused-keeps-stamps | 4 | queued | build (cloud) |
| workdir-in-context | 4 | held |  |
| collector-failure-fails-open | 5 | idea |  |
| m5-truststore-endpoints | 6 | idea |  |
| vm-from-host-path | 6 | held |  |
| configuration-bugfixes | 7 | held |  |
| runtime-former-values-removal | 8 | held |  |
| relay-exit-code-unreadable | 9 | held |  |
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
| relay-refuses-self-dial | 35 | idea |  |
| driver-sighup-skips-teardown | 37 | idea |  |
| vz-reap-other-builds-relay | 38 | idea |  |
| loop-takes-failing-update-prs | 39 | idea |  |
| hyperv-clean-cross-account | 40 | idea |  |
| claim-port-unreachable-from-build | 42 | idea |  |
| loop-attended-host-round | 45 | idea |  |
| hyperv-service-restricted-identity | 46 | idea |  |
| hyperv-service-address-read-refusal | 47 | idea |  |
| relay-release-image-driver-integration | 48 | idea |  |
| kit-lookups-outside-warden-tree | 51 | idea |  |
| driver-repos-bootstrap-check | 52 | idea |  |
| wf-failed-commit-leaves-state-write | 53 | idea |  |
| hyperv-service-native-host-calls | 54 | idea |  |
| loop-pr-ready-behind-trunk | 55 | idea |  |
| vz-unused-linux-vm | 56 | idea |  |
| warden-driver-failed-after-claim | 57 | idea |  |
| podman-proxy-env-in-build | 58 | idea |  |
| relay-dns-not-in-ledger | 59 | idea |  |
| containerfile-across-drivers | 60 | idea |  |
| qemu-image-chain-layers | 61 | idea |  |
| shell-hold-deadlock | 62 | idea |  |
| check-purpose-lines | 65 | idea |  |
| allow-tag-through-direct-approval | 66 | idea |  |

32 items have merged (`items/done/`).

## Needs Jeff, 2: past scoping, and needing a round with him

- relay-claim-attempt-timeout: q1 (blocks design): The design is written in full (items/relay-claim-attempt-timeout.design.md); four details are marked (asked), each written with the recommendation, and nothing else depends on them. 1. Should warden claim a relay whose GET /healthz answers anything but 200 (a relay that predates the check: a Hyper-V boot disk not yet rebuilt, an older relay release from the operator's relay source, the Rust relay answer 404)? The design (decision 3) goes on to the tunnel and the claim as after a 200, and says so in a --verbose line. 2. Should the health check, the tunnel and the claim dial the relay directly, never through the proxy the environment names? Today the claim follows HTTP_PROXY for a relay address that is not loopback (relay-claim's known divergence N31), so the claim token and the collector token go through the proxy, and a 1 s bound would bound the connect to the proxy, not the relay. The design (decision 5) dials directly and removes N31 from the spec. 3. Will you add after: [buildwarden/buildwarden-specs] to the item's buildwarden work entry? LOOP.md's 'A change to a seam puts its specification first' asks for it, the specs PR must merge (and be tagged) before buildwarden pins it, and the item file is yours to edit. 4. Is it right that warden doctor gains no check (decision 12)? doctor starts no relay, so it has none to ask; use case 2 is met by the health answer itself and relaycfg's health check, which a driver or doctor holding a waiting relay calls.
- build-link-hyperv: q1 (blocks design): Three questions; the design is written up to them (each gap is marked (q1.N)), and 1 changes what follows. 1. What class are the driver's two configurations, the service's NAT and a durable network's NAT? The extracted driver has no slots and no network of its own, so the brief's "ephemeral" and "durable slots" do not exist here; every build gets a Private switch made for it, whose only other adapter is its relay's. By construction (DRV-80) needs every part of the paths made for the build and attached to nothing of the host. Two things the driver cannot make per build: (i) the NAT's Internal switch, which every relay's upstream adapter shares with the host's vNIC and every other build's relay, kept ones running; another build's relay answers nothing only because its relay disk's init drops new upstream flows (GUEST-57), which a relay from an older disk (the linked copy's, sharing a NAT) or any other VM on that switch need not do; (ii) Hyper-V sockets: every VM can connect to a service the host registers (HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Virtualization\GuestCommunicationServices) whenever a host process listens on it, a hypervisor channel outside the relay that no VM setting removes. Hyper-V's management (VMConnect, the synthetic keyboard) is named in the guide as the build user's own control of its VMs whichever you choose. Depends on it: the parts, the per-build check, doctor's rows and privilege, case 4, the guide's class and the mapping row. 2. Should the build VM keep its COM1 pipe? It is wired to \\.\pipe\warden-build-<id>, which the driver never opens: any host process that opens it first reads what the guest writes and can write back, a host endpoint on a path of the build. The guest's COM1 writes are best effort (the kit's winguest), so a build runs the same without it. Depends on it: decision 4, run's stderr line, the VM test and case 2's device lines. 3. Should buildwarden's entry be after the driver repository's, as for build-link-firecracker and build-link-container? Its mapping row links to the guide section the driver's PR adds; the item's entries name no order today.

## As Jeff chooses, 4: saved for scoping

- program-land: q1 (a hold, resumes every program trunk has the program's last phase merged): Held until the program's end (program-north-star Decision 12): program-land lands the componentization program, so it starts only once every program trunk has the program's last phase merged. Resume then, or earlier on Jeff's word for an early landing. Recommended: resume it
- prebuilt-artifacts: q10 (a hold, resumes program-end): (q1 in the old loop) Hold (Jeff, 2026-11-21), replacing the K1 hold: until the componentization program (FLOW-20) completes. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the item returns to Design once for the delta the program's structure brings (K1's and later phases': the lookup beside the driver, relaysource, what a driver binary reports for host-files.json, BOOT-02), and that delta is reviewed (FLOW-06, FLOW-19). Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20); the item goes back to Design for the delta
- workdir-in-context: q1 (a hold, resumes program-end): Hold (Jeff, 2026-11-21), replacing the K1 hold: until the componentization program (FLOW-20) completes. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the item returns to Design once for the delta the program's structure brings (K1's and later phases': newRequest's refusal, the kit's work-directory backstop, the FROM check under the base image, start.base_image), and that delta is reviewed (FLOW-06, FLOW-19). Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20); the item goes back to Design for the delta
- collector-failure-fails-open: an idea to scope: A collector failure on build-script, bootstrap or cwd reaches the build as 404, so a bootstrap config that failed to load reads as no config and exclusive trust silently becomes append (fails open)
- m5-truststore-endpoints: an idea to scope: M5: truststore endpoints, JKS and PKCS12, specified in buildwarden-specs first and served by the Rust relay from relay-core, unrecorded, with keytool integration tests (absorbs S2)
- vm-from-host-path: q1 (a hold, resumes program-end): Hold (Jeff, 2026-11-21): until the componentization program (FLOW-20) completes, though a security fix. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume, the design is written against the post-split qemu and firecracker drivers. Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20)
- configuration-bugfixes: q1 (a hold, resumes program-end): FLOW-20 freeze: not a program item and not exempt. Resume when Jeff says, or when the freeze ends. Recommended: resume it
- runtime-former-values-removal: q1 (a hold, resumes the change that prepares 1.0): Held until 1.0 (runtime-cli-project-path a4 (d), Jeff, 2026-11-15): resume in the change that prepares 1.0, and not before runtime-cli-project-path's PR has merged. Not a program item and not exempt from the FLOW-20 freeze. Recommended: resume it
- relay-exit-code-unreadable: q1 (a hold, resumes program-end): FLOW-20 freeze: not a program item and not exempt (not a fix for a regression on main under FLOW-09, nor a security fix). Resume when Jeff says, or when the freeze ends. Recommended: resume it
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
- relay-refuses-self-dial: an idea to scope: The relay bounds its upstream dials in every mode, amending GUEST-46 - loopback and its own addresses (so http://127.0.0.1/ or the relay's address cannot loop back into its own ports; GUEST-46 refuses nothing in container mode), and private, link-local and metadata destinations (169.254.169.254, 100.100.100.200), which vm-mode relays reach today, with an explicit allow list for an operator's LAN mirrors.
- driver-sighup-skips-teardown: an idea to scope: A driver binary that receives SIGHUP ends without teardown: seen on vz when warden died while the driver was stopped (orphaned process group); nothing was left there, but qemu's VMs are child processes that could outlive it
- vz-reap-other-builds-relay: an idea to scope: vz reap exits 1 for a build that left nothing when another build's relay shares the 16-character command name and its executable cannot be read (f6 of k2-vz-binary, driver/vz/procs_darwin.go)
- loop-takes-failing-update-prs: an idea to scope: The loop takes over a failing automated update PR: wf notices an open PR with the update label whose CI failed and builds on its branch, as a fix for a red trunk
- hyperv-clean-cross-account: an idea to scope: hyperv's clean sweeps warden VMs by name and tells a live build by a lock in the current user's directory, so it cannot see another account's live build and can remove it
- claim-port-unreachable-from-build: an idea to scope: Specification rules and conformance cases for the environment's firewall in vm and container modes, so the appliance's rules are machine-checked: the claim port unreachable from the build side, and the build side's TCP 80 and 443 and DNS on 53, to any address, brought onto the relay
- loop-attended-host-round: an idea to scope: A native host round that needs Jeff at the machine: today an unattended session takes the step, gives it back, and only a second release raises a question
- hyperv-service-restricted-identity: an idea to scope: The Hyper-V service runs under a restricted service identity with reduced privileges, instead of LocalSystem with all of them
- hyperv-service-address-read-refusal: an idea to scope: The Hyper-V service answers host_failed, not nat_unusable, when its read of the host's addresses fails (note f7 of hyperv-service)
- relay-release-image-driver-integration: an idea to scope: Each relay release image is integration-tested on its platform's native host against the latest release of a known driver before the release is published, so a relay-VM startup script shared across drivers is proven per platform, not per item
- kit-lookups-outside-warden-tree: an idea to scope: The kit's lookups of a driver's guest binaries and boot assets (driver.GuestBinary, relayvm.Find) fall back to warden's source tree and name it in their fix, which a driver binary built in its own repository does not have, and under which it silently takes the frozen copy's assets
- driver-repos-bootstrap-check: an idea to scope: A driver moved to its own repository leaves tier 1's bootstrap-surface check (BOOT-07) behind: a change to its holder, image files or bootstrap code is tied to bootstrap.md by no check, only by the security trigger
- wf-failed-commit-leaves-state-write: an idea to scope: A wf command whose state commit fails (here wf apply, on a git index lock held by a concurrent push) says nothing is changed but leaves its write in the state worktree, so the rerun reads it as done and refuses
- hyperv-service-native-host-calls: an idea to scope: The Hyper-V network service calls the host natively (WMI) in place of PowerShell
- loop-pr-ready-behind-trunk: an idea to scope: A PR-ready entry whose PR GitHub reports behind or conflicting with its trunk waits for a machine's merge forever: wf owes no build to merge the trunk in, and refuses a claim of one (extract-container #188 and extract-vz #192 after extract-firecracker merged, 2026-12-18)
- vz-unused-linux-vm: an idea to scope: The vz driver keeps an unused Linux VM constructor (NewLinuxVM, vz_create_linux_vm, with NAT and a shared directory) from when its relay ran in a VM; remove it (internal/vz/vm.go, vz_darwin_arm64.*, vz_stub.go)
- warden-driver-failed-after-claim: an idea to scope: warden at v0.7.0-dev.6 reports 'lost the connection to the relay' when a driver fails after relay-started (DRV-54's fourth row), losing the driver's fixable error, as the container driver's teardown removes the relay before the kit sends failed
- podman-proxy-env-in-build: an idea to scope: Under podman the container driver's build container inherits the host's HTTP_PROXY and HTTPS_PROXY (podman's --http-proxy defaults to true), so a build's HTTP clients aim at a proxy the build namespace cannot reach instead of the relay
- relay-dns-not-in-ledger: an idea to scope: buildwarden's overview.md says the relay records the build's DNS lookups, but the relay writes no ledger record for them and build-ledger v1 has none
- containerfile-across-drivers: an idea to scope: One Containerfile across drivers: a local-development Containerfile whose script release builds reuse, with the image overridden or a driver-specific FROM (today a Containerfile is per driver; Windows' PowerShell rules may differ)
- qemu-image-chain-layers: an idea to scope: A qemu build from an --image or a host-path FROM describes in its environment (vm-disk-chain) only the image's top file, not its backing chain, so the ledger does not cover the backing files' content
- shell-hold-deadlock: an idea to scope: warden shell dies after about 90 s idle: warden-io --hold's holdForShell ends in select {}, which Go's runtime declares a deadlock once no timer is left, killing the build container (kit cmd/warden-io/initialize.go, trunk too; seen on macos-finch in build-link-container's evidence)
- check-purpose-lines: an idea to scope: Every scenario a validation tool checks (the build-link tools' cases and lines, and their guide entries) carries at least a one-sentence reason: what it is necessary for or what it prevents. After the componentization program completes.
- allow-tag-through-direct-approval: an idea to scope: An agent may create a tag under Jeff's explicit approval, given as an attended action during the release

## Notes

- relay-claim-attempt-timeout: validate/windows-hyperv: buildwarden/buildwarden-specs lists no native.unaffected.windows-hyperv, so every change of its branch re-runs the host
- config.yaml names no profile for buildwarden/buildwarden-specs, so no gate runs there and no changed path raises a design review
- build-link-container: validate/linux-any: buildwarden/buildwarden-driver-container lists no native.unaffected.linux-any, so every change of its branch re-runs the host
- build-link-container: validate/linux-any: buildwarden/buildwarden lists no native.unaffected.linux-any, so every change of its branch re-runs the host
- the profile of buildwarden/buildwarden-driver-container at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- the profile of buildwarden/buildwarden-driver-firecracker at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- the profile of buildwarden/buildwarden-driver-hyperv at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- the profile of buildwarden/buildwarden-driver-vz at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
