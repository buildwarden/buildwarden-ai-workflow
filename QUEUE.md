# Queue

Written by `wf status -o`. Do not edit: the item files are the state.

## Items

| Item | Priority | State | Owed |
|---|---|---|---|
| m1-relay-foundation | 1 | needs-jeff | design (cloud, waits for q1) |
| program-land | 2 | held |  |
| s2-truststore-endpoints | 2 | idea |  |
| prebuilt-artifacts | 3 | held |  |
| s3-build-link-contract | 3 | idea |  |
| m2-relay-core | 4 | idea |  |
| workdir-in-context | 4 | held |  |
| collector-failure-fails-open | 5 | idea |  |
| vm-from-host-path | 6 | held |  |
| configuration-bugfixes | 7 | held |  |
| runtime-former-values-removal | 8 | held |  |
| relay-exit-code-unreadable | 9 | held |  |

2 items have merged (`items/done/`).

## Needs Jeff, 2: past scoping, and needing a round with him

- m1-relay-foundation: q1 (blocks design): The design is complete apart from three details; each is marked (asked) in it. 1. The umbrella's M1 row is in buildwarden-ai-workflow (docs/program/componentization.md, on main), but the item's work names buildwarden/buildwarden, where I found nothing M1 changes. Will you replace that work entry with buildwarden/buildwarden-ai-workflow (trunk main, branch feat/m1-relay-foundation)? Cost: none beyond the edit; the umbrella PR touches docs/ there, an authority path, so it raises security, which this item raises anyway. 2. wf reads a repository's profile at its first trunk in config.yaml for native sessions and checks the profile's trunk equals it; the relay's main will not have the profile until the program lands, so naming it with main first fails every native session on both machines (both list the relay). After the relay PR merges, will you list program/componentization first for the relay and add profile: loop-profile.yaml, with the profile saying trunk: program/componentization? Cost: new relay items default to the program trunk, where relay work goes anyway; both flip back when the program lands. 3. Which code of conduct should CODE_OF_CONDUCT.md be? Recommended: the Contributor Covenant 2.1, reports to the address SECURITY.md gives (cost: one more document to keep). Other: keep the Amazon Open Source Code of Conduct, in line with NOTICE, which stays Amazon's as in buildwarden (cost: none, but it is the template text the brief calls not real).

## As Jeff chooses, 4: saved for scoping

- program-land: q1 (a hold, resumes every program trunk has the program's last phase merged): Held until the program's end (program-north-star Decision 12): program-land lands the componentization program, so it starts only once every program trunk has the program's last phase merged. Resume then, or earlier on Jeff's word for an early landing. Recommended: resume it
- s2-truststore-endpoints: an idea to scope: S2: truststore endpoints, the specification first, then the Go relay serves JKS and the executor fetches it
- prebuilt-artifacts: q10 (a hold, resumes program-end): (q1 in the old loop) Hold (Jeff, 2026-11-21), replacing the K1 hold: until the componentization program (FLOW-20) completes. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the item returns to Design once for the delta the program's structure brings (K1's and later phases': the lookup beside the driver, relaysource, what a driver binary reports for host-files.json, BOOT-02), and that delta is reviewed (FLOW-06, FLOW-19). Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20); the item goes back to Design for the delta
- s3-build-link-contract: an idea to scope: S3: the build-link contract and its suite, with each driver declaring its class
- m2-relay-core: an idea to scope: M2: relay-core on the Linux appliance and the OCI image, over the kernel path, with UDP and DNS on the build link
- workdir-in-context: q1 (a hold, resumes program-end): Hold (Jeff, 2026-11-21), replacing the K1 hold: until the componentization program (FLOW-20) completes. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the item returns to Design once for the delta the program's structure brings (K1's and later phases': newRequest's refusal, the kit's work-directory backstop, the FROM check under the base image, start.base_image), and that delta is reviewed (FLOW-06, FLOW-19). Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20); the item goes back to Design for the delta
- collector-failure-fails-open: an idea to scope: A collector failure on build-script, bootstrap or cwd reaches the build as 404, so a bootstrap config that failed to load reads as no config and exclusive trust silently becomes append (fails open)
- vm-from-host-path: q1 (a hold, resumes program-end): Hold (Jeff, 2026-11-21): until the componentization program (FLOW-20) completes, though a security fix. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume, the design is written against the post-split qemu and firecracker drivers. Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20)
- configuration-bugfixes: q1 (a hold, resumes program-end): FLOW-20 freeze: not a program item and not exempt. Resume when Jeff says, or when the freeze ends. Recommended: resume it
- runtime-former-values-removal: q1 (a hold, resumes the change that prepares 1.0): Held until 1.0 (runtime-cli-project-path a4 (d), Jeff, 2026-11-15): resume in the change that prepares 1.0, and not before runtime-cli-project-path's PR has merged. Not a program item and not exempt from the FLOW-20 freeze. Recommended: resume it
- relay-exit-code-unreadable: q1 (a hold, resumes program-end): FLOW-20 freeze: not a program item and not exempt (not a fix for a regression on main under FLOW-09, nor a security fix). Resume when Jeff says, or when the freeze ends. Recommended: resume it

## Notes

- config.yaml names no profile for buildwarden/buildwarden-relay, so no gate runs there and no changed path raises a design review
