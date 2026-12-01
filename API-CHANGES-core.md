# API changes: core (`item`, `derive`)

What the core build added to `API.md`, and how it read the places where `API.md` and `DESIGN.md` were silent. No
signature `API.md` gives was changed. The packages are `internal/item` and `internal/derive`.

## Added (nothing given was removed or renamed)

- `item`: the constants `Fix`, `Scoped`, `Note`, `Pass`, `Fail`, `Fixed`, `Accepted`, `Jeff` for the file's closed
  sets; `(*Question).Open() bool` (no answer yet); `(*Finding).Blocking() bool` (an open `fix` finding).
- `derive`: the `State` constants `Merged`, `Held`, `Queued`, `PRReady`, `Working`, `NeedsHost`, `NeedsJeff`; the
  `PR.CI` values `Green`, `Red`, `Pending`; the `Step.Who` values `Cloud` and `Jeff`.
- `World.Reaches` is declared with unnamed results, `([]string, bool, error)`: the same types, within the line limit.

## What the other builders need to know

1. **`wf mark review fail` cannot require that review is owed when it runs.** The reviewer files its `fix` finding
   first (`wf find`), and from that moment build is owed and review is not. Check the worker's lease on the step, or
   what was owed when the step was claimed. The replays hit this on their first run.
2. **A merged entry is settled.** When an entry's PR is merged, `Derive` takes the PR's head as the entry's head and
   no mark is stale on its account: its branch may be deleted. `gh`'s adapter must fill `PR.Head` for a merged PR.
   When every entry is settled, the one owed step is `merge` for `cloud` (`wf merge` records it and closes the
   item), ahead of every other rule; `Ready` is false and `Missing` empty then.
3. **`View.Heads`** has no key for a repository whose branch is not on the remote. `wf mark` takes its `at` from it.
4. **An answered question that is not applied owes build**, whatever it blocks (rule 2.4 names only one blocking
   build). Otherwise an answered question that blocked review or a host would leave the item with nothing owed and
   never PR ready. While design is owed, design is owed alone and folds it in (`applied: design`).
5. **`design-review`** is in `Owed` (for `jeff`) only when design is not owed. Build then carries
   `Blocked: "design-review"`; publish needs no block, since an unreviewed trigger keeps the item from being PR
   ready. A failed design review of a `fix` item stays owed to Jeff, and its `Why` says to make the item scoped.
6. **`merge`'s `Who`** is `World.MergeBy` of the first entry not merged whose `after` entries all are. Entries
   whose `after` lines form a circle make `Derive` return an error once the item is PR ready.
7. **`Missing`** also says "design is owed" (rule 3 does not list it), so a scoped item is never PR ready with its
   design unmarked.
8. **Stuck.** When no step can start, nothing is asked of Jeff and the item is not PR ready (a hand edit can do
   it: a build pass with no PR), the state is `needs-jeff` and `Jeff` holds one line starting `stuck:`.
9. **`Reaches` is asked with nil paths**, once per host and entry, to learn `mapped` for the note. When `mapped` is
   false the returned paths are ignored and every changed path counts.
10. **`Limits`**: `InProgress` 0 and `Steps` 0 mean no limit. `store` passes its defaults, so 0 only comes from a
    caller that wants none (Jeff has no step cap).
11. **`Next` and Jeff.** A worker is offered the steps whose `Who` equals `item.Kind(worker)`: `jeff` is offered
    `design-review` and his merges only, and is the only worker offered anything while paused. `takes` is called
    only for a `host:` worker. An attended sitting that does cloud steps is a `cloud/<session>` worker, so it is
    stopped by `paused` like any other. Say if that is not what is wanted.
12. **A session's steps taken** are counted over the items `Next` is given (the open ones): marks on items closed
    during the session are not counted. Two `host:` workers with the same `<machine>.<run>` are one session.
13. **`item.Parse` does not validate**: it decodes strictly and brings times to UTC and the second. `Bytes` does the
    same to the item it is called on. `Validate` does not look at leases.
14. **Rules 5 and 6 are not in these packages.** `wf mark` applies rule 5 with `Item.FailsInARow` and `Item.Ask`;
    `store.Release` applies rule 6.
