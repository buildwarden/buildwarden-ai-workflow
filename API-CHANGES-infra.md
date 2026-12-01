# API changes: infra

What the infra build (`store`, `profile`, `hosts`, `gh`, `gate`, `rounds`) did where `API.md` was silent,
insufficient or read two ways. Every signature `API.md` gives is written as given. Fold these into `API.md`
at integration and delete this file.

## Additions

- **Package paths.** Each package is `internal/<name>`:
  `github.com/buildwarden/buildwarden-ai-workflow/internal/store`, and so on.
- **`internal/rounds` is a new package.** `API.md` has `item.Rounds` and the `wf rounds` command but nothing
  that formats the report. `rounds.Row{item.Rounds; Questions int; Done bool}`,
  `rounds.Of(open, done []*item.Item) []Row` (most repeated first), `rounds.Line(rows []Row) string` (the
  one-line totals over done items) and `rounds.Report(open, done []*item.Item, top int) string` (what
  `wf rounds [-top N]` prints). Questions are counted here because `item.Rounds` has no field for them.
- **`profile.Profile`.** `Native` and `Triggers` are the named types `profile.Native` and
  `profile.Triggers`, with the fields `API.md` gives. A field `Old profile.Old`, inlined, declares the seven
  old keys as `any`; nothing reads it.
- **`gh`.** The constants `gh.Green`, `gh.Red`, `gh.Pending` are `CI`'s three states. `gh.PR` carries JSON
  tags (it is decoded from one `--jq` object).
- **`store.ConfigFile`** is `"config.yaml"`.

## Behaviour chosen

- **`store.Change` pushes or changes nothing.** On a rejected push it takes its own commit back
  (`git reset --keep HEAD^`), fast-forwards to `origin/queue` and runs `fn` again; it never resets hard, so
  uncommitted work that is not the change's (a note being written) survives. A push that fails for another
  reason, and the third rejection, also take the commit back. A checkout that cannot fast-forward (an
  unpushed hand commit, or a dirty file the remote changed) is Code 5. A changed item that fails
  `item.Validate` is refused before anything is written. An item counts as changed when its canonical text
  differs from what `Load` read, so a change never rewrites another item's file.
- **Commit messages** are the message, a blank line and `Worker: <worker>`.
- **`store.Commit`** validates the working tree as it stands before committing, and the replayed state
  before pushing again. With nothing to stage but an unpushed commit in the checkout, it pushes that commit:
  that is how a kept commit is retried. A replay that leaves nothing (only `QUEUE.md` conflicted) says so and
  pushes nothing.
- **`State.File`** returns the path under `State.Dir`; a done item's is in `items/done/`.
- **`State.Close`** only records the move; `Change` moves the three files when it saves.
- **`State.Claim`** checks leases only. Whether the step is owed to the worker is `derive.Next`'s question,
  asked by `wf claim` inside the same `Change`.
- **`State.Release`** accepts the holder's lease live or expired. While the item has an open question the
  release records no heads, so it is never counted towards a stall (the old tool's rule).
- **`State.ReleaseStale`** keeps the old rule that a run named `attended-...` is never released.
- **`Config.Steps`** is `native_steps` for a `host:` worker and `run_steps` for every other, `jeff` included.
- **`State.Validate`** also refuses, in `config.yaml`: no repositories, a name not `<owner>/<name>` or
  repeated, a repository without trunks, a trunk repeated or with `merge` other than `jeff` or `loop`, a
  machine listing a repository `repositories` lacks, a negative limit. `hosts.Validate` also refuses a
  machine with no name, no host, or a host listed twice.
- **`profile.Parse`** also refuses an empty command, a `platform_gate` with only one of `goos` and
  `command`, and a path entry that is empty or starts with `/`.
- **`gate.Platform`** reads the changed files from `dir`; a changed path `dir` lacks was deleted and counts
  for nothing.
- **`gh.Client.Open`** asks for `head=<owner>:<branch>`: the repository's own branch, never a fork's.
  **`gh.Client.Merge`** uses `merge_method=merge`, as the old loop did, and refuses an empty `sha`.

## Not built here

- **`repo`.** `API.md` lists it beside these packages, but it is in no builder's part. `cmd/wf` cannot
  adapt `derive.World` without it.
- **Waiting for GitHub's mergeability.** The old gate re-read a pull request up to five times while
  `mergeable_state` was `unknown`. `gh.Client.PR` reads once; `wf merge` either loops or refuses `unknown`.
- **A shared gh fake.** `gh`'s tests fake the command through `Client.Command` and their own `TestMain`;
  another package's tests set `Client.Command` themselves.
- **The native gate** ("does this machine have work") is `wf gate`, over `derive.Next` and
  `hosts.Takers`; no infra package holds more of it than `hosts`.
