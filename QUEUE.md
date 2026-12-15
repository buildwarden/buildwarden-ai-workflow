# Queue

Written by `wf status -o`. Do not edit: the item files are the state.

## Items

| Item | Priority | State | Owed |
|---|---|---|---|
| driver-loop-profiles | 1 | needs-jeff | design-review (jeff); build (cloud, waits for design-review) |
| program-doc-driver-extraction | 1 | needs-jeff | design-review (jeff); build (cloud, waits for design-review) |
| program-land | 2 | held |  |
| build-link-container | 3 | queued | design (cloud, waits for extract-container) |
| build-link-firecracker | 3 | queued | design (cloud, waits for extract-firecracker) |
| build-link-hyperv | 3 | queued | design (cloud, waits for extract-hyperv) |
| build-link-qemu | 3 | queued | design (cloud, waits for extract-qemu) |
| build-link-vz | 3 | queued | design (cloud, waits for extract-vz) |
| extract-container | 3 | queued | design (cloud, waits for driver-loop-profiles) |
| extract-firecracker | 3 | queued | design (cloud, waits for driver-loop-profiles) |
| extract-hyperv | 3 | queued | design (cloud, waits for driver-loop-profiles) |
| extract-qemu | 3 | queued | design (cloud, waits for driver-loop-profiles) |
| extract-vz | 3 | queued | design (cloud, waits for driver-loop-profiles) |
| prebuilt-artifacts | 3 | held |  |
| relay-control-plane-build-link | 3 | needs-jeff | design-review (jeff); build (cloud, waits for design-review) |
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
| hyperv-service-install-idempotent | 49 | needs-host | design-review (jeff); validate/windows-hyperv (host:windows-hyperv) |

17 items have merged (`items/done/`).

## Needs Jeff, 2: past scoping, and needing a round with him

- driver-loop-profiles: design-review: the final design review, for security (the profiles set triggers.security and native.unaffected for five repositories, deciding which driver changes reach Jeff and which re-run a native host; adds Makefiles; widens hyperv's security paths), departure (decision 10 changes hyperv's loop-profile.yaml triggers and AGENTS.md where the brief said hyperv's profile is kept, as Jeff chose in q1)
- program-doc-driver-extraction: design-review: the final design review, for security (the branch changes docs/program/componentization.md (docs/ is a security authority path) and records that the frozen in-tree driver copies get no security fixes until K3b removes them)
- relay-control-plane-build-link: design-review: the final design review, for seam (GUEST-57 added to relay-guest-api with a conformance case, and a sentence added to DRV-79 in driver-contract v1), security (closes the cross-build path on the shared Hyper-V NAT switch: the vm-mode relay serves only on its build link and the relay VM inits drop every new upstream flow except claim port 8301), surface (from the upstream network a relay VM answers nothing but 8301, and the Go relay's vm-mode start line names its address), departure (Jeff's case wording (build A tunnelling through its own relay to relay B) is read as a one-relay conformance case with the harness standing in for A's relay; the two-relay version is the windows-hyperv native case)
- hyperv-service-install-idempotent: design-review: the final design review, for security (the branch changes internal/service/install/install.go, internal/service/install/install_test.go, internal/service/install/system_windows.go, internal/service/install/system_windows_test.go), surface (the branch changes docs/service.md)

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

## Notes

- config.yaml names no profile for buildwarden/buildwarden-driver-container, so no gate runs there and no changed path raises a design review
- config.yaml names no profile for buildwarden/buildwarden-driver-vz, so no gate runs there and no changed path raises a design review
- config.yaml names no profile for buildwarden/buildwarden-driver-qemu, so no gate runs there and no changed path raises a design review
- config.yaml names no profile for buildwarden/buildwarden-driver-firecracker, so no gate runs there and no changed path raises a design review
- the profile of buildwarden/buildwarden-driver-hyperv at program/componentization lists no triggers.seam: for these no changed path raises Jeff's design review, only an agent's word
- the profile of buildwarden/buildwarden-ai-workflow at main lists no triggers.seam, triggers.surface: for these no changed path raises Jeff's design review, only an agent's word
- build-link-container: validate/macos-finch: buildwarden/buildwarden-driver-container lists no native.unaffected.macos-finch, so every change of its branch re-runs the host
- build-link-container: validate/container-any: buildwarden/buildwarden-driver-container lists no native.unaffected.container-any, so every change of its branch re-runs the host
- build-link-firecracker: validate/linux-kvm: buildwarden/buildwarden-driver-firecracker lists no native.unaffected.linux-kvm, so every change of its branch re-runs the host
- build-link-qemu: validate/macos-qemu: buildwarden/buildwarden-driver-qemu lists no native.unaffected.macos-qemu, so every change of its branch re-runs the host
- build-link-vz: validate/macos-vz: buildwarden/buildwarden-driver-vz lists no native.unaffected.macos-vz, so every change of its branch re-runs the host
- extract-container: validate/macos-finch: buildwarden/buildwarden-driver-container lists no native.unaffected.macos-finch, so every change of its branch re-runs the host
- extract-container: validate/container-any: buildwarden/buildwarden-driver-container lists no native.unaffected.container-any, so every change of its branch re-runs the host
- extract-firecracker: validate/linux-kvm: buildwarden/buildwarden-driver-firecracker lists no native.unaffected.linux-kvm, so every change of its branch re-runs the host
- extract-qemu: validate/macos-qemu: buildwarden/buildwarden-driver-qemu lists no native.unaffected.macos-qemu, so every change of its branch re-runs the host
- extract-vz: validate/macos-vz: buildwarden/buildwarden-driver-vz lists no native.unaffected.macos-vz, so every change of its branch re-runs the host
- relay-control-plane-build-link: validate/windows-hyperv: buildwarden/buildwarden-relay lists no native.unaffected.windows-hyperv, so every change of its branch re-runs the host
- relay-control-plane-build-link: validate/windows-hyperv: buildwarden/buildwarden-specs lists no native.unaffected.windows-hyperv, so every change of its branch re-runs the host
- the profile of buildwarden/buildwarden-relay at program/componentization lists no triggers.surface: for these no changed path raises Jeff's design review, only an agent's word
- config.yaml names no profile for buildwarden/buildwarden-specs, so no gate runs there and no changed path raises a design review
