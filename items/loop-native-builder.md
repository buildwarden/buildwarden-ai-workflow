# A native session may build, bound by the item's behavioural scopes

## What and why

A native round that fails on something only the machine can see goes back to a cloud builder that guesses without hands-on data, and the host then re-runs the whole round (build-link-hyperv's q3: one link-local line, a full build, review and validation cycle). A native session, attended or not, may instead act as the builder: edit, test on the host, push, and record build and validate at the new head. Its edits may not violate the intent of any check nor remove one, and explain themselves in comments and doc strings; a cloud delta review then judges that, and escalates a removed check to Jeff.

## Decided by Jeff

- 2026-12-20, the shape: "Native session fixes it in place", over carrying the host mark by a wf command or re-judging saved evidence.
- 2026-12-20: "I'm okay with the native session being a builder"; "I'd rather there be a secondary review on the edits being made since they were able to be tested locally, but it should have instructions about the 'behavioral' scopes which it shouldn't violate which can then be reviewed"; e.g. "an on-link address does not violate the 'relay-or-fail' network policy", while "other tests ... ensure the expected normal network paths that standard https requests would take still work".
- 2026-12-20: separate from check-purpose-lines: "this rule is specifically for going forwards while check-purpose-lines is meant to be a retroactive fill in on already approved checks".
- 2026-12-20: kind scoped, waits on nothing, "should happen sooner since it should help reduce the number of round-trips on future native work" (priority 2).
- 2026-12-20: "I'm fine with unattended sessions building"; "if changes are made, there's a follow-up review round to validate the diff doesn't appear to violate the intent of the checks nor remove any. Any that are simply removed are reasonable to escalate back to me during the review"; "What I expect is equivalent to comments and doc-strings as the communication method about any non-obvious edits"; "new tests ... should have a comment if it's not obvious in the naming of the functions/variables what the intent is around the test".
- 2026-12-20, design 4 and 5 apply to every builder, cloud ones included: "rules 4 and 5 apply to all builders as it also helps to record the initial intent of the cloud builder in what it put together initially" (every delta review judges that no check's intent is violated and none removed; every builder comments non-obvious edits and new tests whose names do not say their intent).
- 2026-12-20, design part 3: "it is allowed to only re-run the cases affected by its update. If the change is to the test itself, then that's all it needs to run, but if a change was made to the application code, then validation should rerun the suite to ensure it's solid".
- 2026-12-20, design parts 1 and 2: "yes, that sounds reasonable" (the host whose round failed is offered the build first, the cloud when it gives it back; native settings allow pushing feat/* branches only).

## Decided without Jeff

- The push (design 7): `settings.native.json` is unchanged, and still denies every `git push` the session types. The item's branch is pushed through a new form of `native/native-run.sh`, `git -C <wt> push origin feat/<item>` word for word, because a permission rule's `*` spans any text: no allow rule takes `feat/x` without `feat/x:main`, `--force` or `:feat/x` too. A trunk, `queue`, a tag, a forced or deleting refspec and any flag are refused (tested in `native/run_test.go`). The words alone are not the push (f1): git config can map, mirror or redirect it, so the script refuses while `remote.origin.push`, `.pushurl`, `.mirror` or any `url.*.pushInsteadOf` is set, and itself runs `push --no-verify origin refs/heads/feat/<item>:refs/heads/feat/<item>` with `push.followTags` and `push.recurseSubmodules` off.
- When two hosts failed at the heads, the build is offered to the one that failed last (design 1 names one host's fail; the later round saw the newer evidence).
- A host that fails and ends without claiming the build leaves it owed to that host until one of its workers takes and gives it back (design 1 accepts this; the skill gives it back at once). A follow-up if machines go quiet for days.
- Carried cases (design 3) are named by a new flag, `wf mark ITEM validate/<host> -carries CASE` (repeatable); the mark's note gains `carries <cases> from its round at <heads>`. "The same session" is the worker of the step's latest mark; "the changed paths" are each entry's own delta since that mark, as for staleness.
- The host keeps the build it claimed after its push: the push makes build's pass stale, so `wf` then derives the build as the cloud's, but the host's lease stands and `wf mark` checks the lease, as for every builder.
- "No `native.checks.<host>`" is reported in `wf status`'s notes beside the profile's other defaults.
- Budgets: `LOOP.md` raised from 480 to 510 lines for these rules; the native skill is at 160 of its 160.
- Saves: a native fail the host can fix no longer costs a cloud build that guesses, and a full re-run of the host's suite when only the host's checks changed.
