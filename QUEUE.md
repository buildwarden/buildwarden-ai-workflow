# Queue

Written by `wf status -o`. Do not edit: the item files are the state.

## Items

| Item | Priority | State | Owed |
|---|---|---|---|
| tier1-rules-home | 1 | pr-ready | merge (jeff) |
| program-land | 2 | held |  |
| relay-cargo-package | 2 | pr-ready | merge (cloud) |
| prebuilt-artifacts | 3 | held |  |
| workdir-in-context | 4 | held |  |
| relay-collector-failure-fails-open | 5 | held |  |
| vm-from-host-path | 6 | held |  |
| configuration-bugfixes | 7 | held |  |
| runtime-former-values-removal | 8 | held |  |
| relay-exit-code-unreadable | 9 | held |  |

0 items have merged (`items/done/`).

## Needs Jeff, 1: only he can finish these

- tier1-rules-home: merge: buildwarden/buildwarden#173 into main

## Needs Jeff, 2: past scoping, and needing a round with him

- relay-collector-failure-fails-open: q2 (blocks design): (a1 in the old loop) The status the relay answers when the collector fails to serve build-script, bootstrap or a cwd path (a non-200, non-404 reply, a failed request, or a 200 body cut short). Design, Decision 1 and Questions a1. Recommended: (a): the relay is the gateway to the collector for these inputs, as it is to the upstream in GUEST-46; 503 invites a retry this item does not add
- relay-collector-failure-fails-open: q3 (blocks design): (a2 in the old loop) What counts as not there on cwd. Today any non-200 from the collector is 404, as GUEST-34 states. Design, Decision 2 and Questions a2. Recommended: (a): one meaning per status; the relay refuses an unsafe path itself (GUEST-33), so a collector 403 is a disagreement, not an absence; (c) leaves a build script's own cwd reads failing open
- relay-collector-failure-fails-open: q4 (blocks design): (a3 in the old loop) alters_relationships: false. FLOW-02 lists a versioned seam among what alters relationships; here the seam's requirements change but no role or interaction does (one reply for one failure). relay-leaf-crl changed the same seam under false. Design, Questions a3. Recommended: (a)
- relay-collector-failure-fails-open: q5 (blocks design): (a4 in the old loop) The release numbers of the two changed specifications in buildwarden-specs. Design, Decision 7 and Questions a4. Recommended: (a): a requirement a v0.1.0 relay meets (BOOTCFG-3) is now failed, an incompatible change; (c) holds a security fix for an unscheduled release. No other specification or the harness is released
- relay-collector-failure-fails-open: q6 (blocks design): (a5 in the old loop) No executor code change: tests only under cmd/warden-io, since BOOTCFG-11 already stops the executor on a 502 and initialize.go and main.go are in the executor-initialize seam's code list. Design, Decision 5 and Questions a5. Recommended: (a)
- relay-collector-failure-fails-open: q7 (blocks design): (a6 in the old loop) The order with driver-contract (K1: undeclared areas, so it collides with this item; its r3 amends TEST-05 and PROFILE-01 to one pin module tools/conformance/go.mod) and workdir-in-context (near: driver-core reaches relay and executor). Design, Questions a6. Recommended: (a): small, ahead of K1 (78 against 72), a security fix; the PR slot keeps related PRs apart, and near is already covered
- relay-collector-failure-fails-open: q8 (blocks design): (a7 in the old loop) tools/tier1/rules.yaml's relay-guest-api code list lacks relay/relay.go, which holds every artifacts and cwd handler, so the seam-contract check does not see this change. Design, Questions a7. Recommended: (a): it is an enforcement change, and would make every later relay.go edit move a pin; this item moves the pin anyway

## As Jeff chooses, 4: saved for scoping

- program-land: q1 (a hold, resumes every program trunk has the program's last phase merged): Held until the program's end (program-north-star Decision 12): program-land lands the componentization program, so it starts only once every program trunk has the program's last phase merged. Resume then, or earlier on Jeff's word for an early landing. Recommended: resume it
- prebuilt-artifacts: q10 (a hold, resumes program-end): (q1 in the old loop) Hold (Jeff, 2026-11-21), replacing the K1 hold: until the componentization program (FLOW-20) completes. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the item returns to Design once for the delta the program's structure brings (K1's and later phases': the lookup beside the driver, relaysource, what a driver binary reports for host-files.json, BOOT-02), and that delta is reviewed (FLOW-06, FLOW-19). Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20); the item goes back to Design for the delta
- workdir-in-context: q1 (a hold, resumes program-end): Hold (Jeff, 2026-11-21), replacing the K1 hold: until the componentization program (FLOW-20) completes. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the item returns to Design once for the delta the program's structure brings (K1's and later phases': newRequest's refusal, the kit's work-directory backstop, the FROM check under the base image, start.base_image), and that delta is reviewed (FLOW-06, FLOW-19). Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20); the item goes back to Design for the delta
- relay-collector-failure-fails-open: q1 (a hold, resumes the relay's separation (M1 onward) has merged): Hold (Jeff, 2026-11-21): a follow-up of the relay's component separation (the componentization program's relay split, M1 onward), not before. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume the design is redone against the separated relay (its repository, its guest API and the collector seam as they stand then) and reviewed again. Recommended: resume: the relay separation has completed (name its item and merge); the item goes back to Design against the separated relay
- vm-from-host-path: q1 (a hold, resumes program-end): Hold (Jeff, 2026-11-21): until the componentization program (FLOW-20) completes, though a security fix. The componentization program (FLOW-20) is the north star until it completes (Jeff, 2026-11-21): work not part of the component split waits; there is no release before the program ends and usage is low, so this item is cheaper done on the post-split structure. On resume, the design is written against the post-split qemu and firecracker drivers. Recommended: resume: the componentization program has completed (name the process item that retired FLOW-20)
- configuration-bugfixes: q1 (a hold, resumes program-end): FLOW-20 freeze: not a program item and not exempt. Resume when Jeff says, or when the freeze ends. Recommended: resume it
- runtime-former-values-removal: q1 (a hold, resumes the change that prepares 1.0): Held until 1.0 (runtime-cli-project-path a4 (d), Jeff, 2026-11-15): resume in the change that prepares 1.0, and not before runtime-cli-project-path's PR has merged. Not a program item and not exempt from the FLOW-20 freeze. Recommended: resume it
- relay-exit-code-unreadable: q1 (a hold, resumes program-end): FLOW-20 freeze: not a program item and not exempt (not a fix for a regression on main under FLOW-09, nor a security fix). Resume when Jeff says, or when the freeze ends. Recommended: resume it

## Notes

- config.yaml names no profile for buildwarden/buildwarden-relay, so no gate runs there and no changed path raises a design review
- config.yaml names no profile for buildwarden/buildwarden-specs, so no gate runs there and no changed path raises a design review
