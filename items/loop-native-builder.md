# An attended native session may build, bound by the item's behavioural scopes

## What and why

A native round that fails on something only the machine can see goes back to a cloud builder that guesses without hands-on data, and the host then re-runs the whole round (build-link-hyperv's q3: one link-local line, a full build, review and validation cycle). An attended native session, with Jeff at the machine, may instead act as the builder: edit, test on the host, push, and record build and validate at the new head. It is bound by the item's behavioural scopes, the guarantees its checks protect, and names for each edit the scope it bears on and why it holds; the cloud delta review then judges each edit against those scopes.

## Decided by Jeff

- 2026-12-20, the shape: "Native session fixes it in place", over carrying the host mark by a wf command or re-judging saved evidence.
- 2026-12-20: "I'm okay with the native session being a builder"; "I'd rather there be a secondary review on the edits being made since they were able to be tested locally, but it should have instructions about the 'behavioral' scopes which it shouldn't violate which can then be reviewed"; e.g. "an on-link address does not violate the 'relay-or-fail' network policy", while "other tests ... ensure the expected normal network paths that standard https requests would take still work".
- 2026-12-20: separate from check-purpose-lines: "this rule is specifically for going forwards while check-purpose-lines is meant to be a retroactive fill in on already approved checks".
- 2026-12-20: kind scoped, waits on nothing, "should happen sooner since it should help reduce the number of round-trips on future native work" (priority 2).
