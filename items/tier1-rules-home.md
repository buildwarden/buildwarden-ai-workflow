# tier1-rules-home

## What and why

Tier 1's own findings cite LINT-01, LINT-02 and LINT-05, which lived in
`docs/development/behavioral-linter.md`, a document about the old loop's
review agent that the cut-over deletes. This moves those three rules, with
their IDs, into a new short product document, `docs/development/tier1.md`,
so the final cut-over PR can delete `behavioral-linter.md` whole.

## Decided without Jeff

- The three rules move word for word, their references to `wf-review.md`
  and their tier-2 sentences included: changing a rule's text is outside
  this fix, and the cut-over that deletes `wf-review.md` updates them.
- The ID table in `README.md` has two `LINT-` rows: `tier1.md`, owned by
  `buildwarden/buildwarden` as a product document, and `behavioral-linter.md`,
  the loop's, for the rest.
- `loop-contract.md` names `tier1.md` beside `behavioral-linter.md` where it
  lists the LINT rules as its detail, and `behavioral-linter.md` points
  readers to `tier1.md`: references only, so a link does not go stale.
