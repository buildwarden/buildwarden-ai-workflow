# Queue

Written by `wf status -o`. Do not edit: the item files are the state.

## Items

| Item | Priority | State | Owed |
|---|---|---|---|
| m1-relay-foundation | 1 | needs-jeff | design-review (jeff); build (cloud, waits for design-review) |
| program-land | 2 | held |  |
| build-link-container | 3 | idea |  |
| build-link-firecracker | 3 | idea |  |
| build-link-hyperv | 3 | idea |  |
| build-link-qemu | 3 | idea |  |
| build-link-vz | 3 | idea |  |
| prebuilt-artifacts | 3 | held |  |
| s3-build-link-contract | 3 | needs-jeff | design (cloud, waits for q1) |
| m2-relay-core | 4 | idea |  |
| workdir-in-context | 4 | held |  |
| collector-failure-fails-open | 5 | idea |  |
| m5-truststore-endpoints | 6 | idea |  |
| vm-from-host-path | 6 | held |  |
| configuration-bugfixes | 7 | held |  |
| runtime-former-values-removal | 8 | held |  |
| relay-exit-code-unreadable | 9 | held |  |

3 items have merged (`items/done/`).

## Needs Jeff, 2: past scoping, and needing a round with him

- m1-relay-foundation: design-review: the final design review, for security (relay crates, invariant enforcement, CI workflows, SECURITY.md change; umbrella security note and truststore posture amended under docs/), seam (relay gets conformance/ pinning five seam suites at v0.1.0; umbrella moves where the truststore seam is specified (S2 folded into M5)), departure (Decision 17 removes CODE_OF_CONDUCT.md though the brief says made real (per q1 3c); Decision 19 edits umbrella text the brief does not name)
- s3-build-link-contract: q1 (blocks design): Two questions; the rest of the design is written (decisions 7 and 12 hold the recommendations, marked asked). 1. The per-build check (DRV-82, decision 7): must a by-configuration driver check, at every build and with the build's own privileges, every part the guarantee rests on, and refuse the build when it cannot check one? Found: the umbrella leaves 'what firecracker's unprivileged preflight can check' to S3; today its doctor checks the host rules as root only. Depends on it: DRV-82's text, and what build-link-firecracker must build. 2. Outside the contract: does S3 also make the one-sentence edits the umbrella assigns it, namely BOOT-01 (bootstrap.md) points to the guarantee and to each driver's declared class, GLOBAL-08's driver-contract bullet names it, and the book's seams page says seam 7 is in the driver contract? The brief's approach names only the contract and the umbrella. Each driver's mapping row gets its class from that driver's own item either way.

## As Jeff chooses, 4: saved for scoping

- program-land: q1 (a hold, resumes every program trunk has the program's last phase merged): Held until the program's end (program-north-star Decision 12): program-land lands the componentization program, so it starts only once every program trunk has the program's last phase merged. Resume then, or earlier on Jeff's word for an early landing. Recommended: resume it
- build-link-container: an idea to scope: The container driver enforces and proves the build-link guarantee S3 defines, in its own native validation
- build-link-firecracker: an idea to scope: The firecracker driver enforces and proves the build-link guarantee S3 defines, in its own native validation
- build-link-hyperv: an idea to scope: The hyperv driver enforces and proves the build-link guarantee S3 defines, in its own native validation
- build-link-qemu: an idea to scope: The qemu driver enforces and proves the build-link guarantee S3 defines, in its own native validation
- build-link-vz: an idea to scope: The vz driver enforces and proves the build-link guarantee S3 defines, in its own native validation
- prebuilt-artifacts: q10 (a hold, resumes program-end): (q1 in the old loop) Hold (Jeff, 2026-11-21), replacing the K1 hold: until the componentization program (FLOW-20) completes. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the item returns to Design once for the delta the program's structure brings (K1's and later phases': the lookup beside the driver, relaysource, what a driver binary reports for host-files.json, BOOT-02), and that delta is reviewed (FLOW-06, FLOW-19). Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20); the item goes back to Design for the delta
- m2-relay-core: an idea to scope: M2: relay-core on the Linux appliance and the OCI image, over the kernel path, with UDP and DNS on the build link
- workdir-in-context: q1 (a hold, resumes program-end): Hold (Jeff, 2026-11-21), replacing the K1 hold: until the componentization program (FLOW-20) completes. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the item returns to Design once for the delta the program's structure brings (K1's and later phases': newRequest's refusal, the kit's work-directory backstop, the FROM check under the base image, start.base_image), and that delta is reviewed (FLOW-06, FLOW-19). Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20); the item goes back to Design for the delta
- collector-failure-fails-open: an idea to scope: A collector failure on build-script, bootstrap or cwd reaches the build as 404, so a bootstrap config that failed to load reads as no config and exclusive trust silently becomes append (fails open)
- m5-truststore-endpoints: an idea to scope: M5: truststore endpoints, JKS and PKCS12, specified in buildwarden-specs first and served by the Rust relay from relay-core, unrecorded, with keytool integration tests (absorbs S2)
- vm-from-host-path: q1 (a hold, resumes program-end): Hold (Jeff, 2026-11-21): until the componentization program (FLOW-20) completes, though a security fix. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume, the design is written against the post-split qemu and firecracker drivers. Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20)
- configuration-bugfixes: q1 (a hold, resumes program-end): FLOW-20 freeze: not a program item and not exempt. Resume when Jeff says, or when the freeze ends. Recommended: resume it
- runtime-former-values-removal: q1 (a hold, resumes the change that prepares 1.0): Held until 1.0 (runtime-cli-project-path a4 (d), Jeff, 2026-11-15): resume in the change that prepares 1.0, and not before runtime-cli-project-path's PR has merged. Not a program item and not exempt from the FLOW-20 freeze. Recommended: resume it
- relay-exit-code-unreadable: q1 (a hold, resumes program-end): FLOW-20 freeze: not a program item and not exempt (not a fix for a regression on main under FLOW-09, nor a security fix). Resume when Jeff says, or when the freeze ends. Recommended: resume it

## Notes

- config.yaml names no profile for buildwarden/buildwarden-relay, so no gate runs there and no changed path raises a design review
- the profile of buildwarden/buildwarden-ai-workflow at main lists no triggers.seam, triggers.surface: for these no changed path raises Jeff's design review, only an agent's word
