# ledger-specs-move: design

Three repositories, one PR each to `program/componentization`: `buildwarden-specs` (receives), `buildwarden`
(gives up) and `buildwarden-relay` (points and pins). "The ten directories" are `build-ledger/`; the seven
`metadata-<name>/`: `artifact`, `environment`, `environment-container`, `http-body`, `http-headers`, `http-open`,
`redacted`; and the two `environment-<type>/`: `oci-image`, `vm-disk-chain`. "The ledger's documents" are the
documents and schemas in them.

## Decisions

1. **The brief's approach.** The ledger's documents move from buildwarden's `specs/` to buildwarden-specs,
   with RELAY-05 and its schema-document check. `warden`, its book and the relay point to and pin the moved
   specification. Schema `$id`s stay as they are. The driver contract and its suite stay in buildwarden.
2. **The nine schema files move byte for byte. In the documents only pointers change**: a link, a path, and
   the sentences that say where a file is. No sentence about the format changes, so a ledger already written
   is read and verified by the same code against the same schemas.
3. **The nine `$id`s keep naming buildwarden/buildwarden.** They are names inside signed ledgers. A schema
   added later takes an `$id` that mirrors its path in buildwarden-specs, as that repository's other schemas do.
4. **RELAY-05 keeps its number and its text, and lives in `build-ledger/README.md`** in buildwarden-specs,
   with the index, the `$id` table and policy, and the working-draft rules that `specs/README.md` holds now.
   Only its paths and the name of its check change. buildwarden's `relay.md` keeps a row that links to it,
   because other documents and tests cite the number. RELAY-05 covers all ten directories from there.
5. **The ledger's documents are the one specification there with no numbered requirements, no suite and no
   command.** They are moved, not rewritten. The repository's README says so beside its conventions. A suite
   is the idea `ledger-format-suite`.
6. **The checks move whole, and nothing under `conformance/` in buildwarden-specs changes.** That folder is
   the test harness: a change to it makes every specification require a new harness tag, which only Jeff
   can create. The new checks are a small Go module of their own, `ledgercheck/`, which is not a specification and
   is never tagged. It is outside the ten so that a change to a check makes no version of the format.
7. **Both pins name a commit, and no tag is needed between the merges.** `warden` and the relay pin one
   commit of the specs PR, which stays on the program trunk because that PR is merged with a merge commit, as
   every one there has been. The relay's pins may do this already (its `INTERIM` list, Jeff's relaxed pinning
   of 2026-12-11); `warden`'s may on a program trunk only, from this item on. Neither may on `main`.
8. **`warden`'s ordinary tests need no schema.** Only the live test of a real relay's ledger reads them, and
   it takes them from the pinned version, as the live test of the release manifest's schema does. No copy of
   a schema stays in buildwarden.
9. **There is no working draft to move or finalize.** Every one of the ten documents is v1. The rule and the
   check that keep a draft off `main` move all the same.
10. **Ten top-level directories, each with its own version** (Jeff, question 1): exactly the reserved names,
    each with its own `CHANGELOG.md`, tags and Go module. Nothing names a version of the whole format.
11. **A document names another by its directory and major version, never by its `vX.Y.Z`**: the relative link
    `../metadata-http-open/v1.md`, as today. A tag is a commit of the whole repository, so a link followed from
    a tag shows the other document as it was at that tag. An incompatible change is a new `v2` file beside
    `v1`, so a link never changes its meaning. The ten modules do not require one another.
12. **Each consumer states its ten pins in one file, and one command writes them.** The file is one `go.mod`
    that lists the ten. A check refuses a file that lacks one of them, or that names two different commits.

## How it works

**buildwarden-specs.** The ten directories. Each has its document, its schema (`build-ledger/` has none), a
`CHANGELOG.md` headed `v0.1.0`, a `go.mod` that requires nothing, and a one-file Go package that embeds them,
as the other specifications do; the package is what lets a pin file hold the module. Links between the
documents stay relative; the rows that name a machine schema on buildwarden's `main` become relative links too.
The links into buildwarden's `specs/` in `relay-claim`, `relay-guest-api`, `collector-outputs` and
`relay-release-forms` become relative; no requirement there changes. The README's index gains seam 4, a row for
each of the ten with its newest release, and its paragraph on reserved names keeps `driver-contract/` alone.
The comments of the harness that name buildwarden's document at a commit stay: that commit is what the harness
was written from, and it stays in the history.

The Makefile lists the ten in a new `LEDGER`, not in `SPECS`: what reads `SPECS` expects a suite and the harness.
`go.work` does not change, because the harness's check refuses any module there but its own and `SPECS`; the ten
and `ledgercheck/` are built with `GOWORK=off`.

A new target, `make check-ledger`, is part of `make check`. It builds the ten, runs `ledgercheck/` and its tests,
and holds the ledger's documents to what holds them in buildwarden today, and to what ten versions need:

| Check | Today |
|---|---|
| Each schema has its document of the same version beside it, and the reverse; `build-ledger/` holds no schema; no file is there but those named above and `build-ledger/README.md` | tier 1's `schema-doc` |
| A schema and its document change in the same pull request, measured from the branch it goes to. A commit trailer excuses one, spelled as in buildwarden: `Tier1-Allow: RELAY-05 <path-glob>: <reason>` | the same |
| Each schema is JSON Schema 2020-12 with an `$id`, and no two share one | `specs/specs_test.go` |
| The nine `$id`s are exactly today's, and the index's table names each with its document | New: the move is when one could slip |
| A working draft is listed as unreleased and does not reach `main` | `specs/specs_test.go` |
| Each relative link in the ten resolves | New: the links now cross versioned directories |
| A changed directory's `CHANGELOG.md` is headed as `make check-release` asks of a specification: newer than its newest release, and on a program trunk the next minor | New here; `check-release` refuses a changed directory that requires no harness |
| `LEDGER` is every ledger directory there is, today the ten, and each `go.mod` names its own directory and requires nothing | New |

The release workflow checks a ledger tag with `ledgercheck/` in place of the harness's check, by the same rules:
the version at the head of that directory's `CHANGELOG.md`, a release on `main`, a pre-release on the program
trunk. It publishes the change log's section and attaches no program, as for the harness's tags.

**buildwarden-relay.** The ten pins are `conformance/ledger/go.mod`: ten `tool` lines, which are what keeps each
module there, and the ten versions. It is left out wherever the suites are built or run, and the check of the pins
holds it to all ten. `conformance/README.md` gives the command that moves them together, which reads the ten names
from the file itself (tried on two specifications of that repository, at one commit):

```sh
cd conformance/ledger && export GOWORK=off
go get $(go list tool | sed 's/$/@<commit or version>/') && go mod tidy
```

The parity run takes the schemas from these pins, no longer from the commit the Go relay is built from; the
nine files are the same in both. `AGENTS.md`, `docs/rules.md`, `conformance/README.md`, `parity/README.md` and
the comments in `ledger.rs` and `pins.toml` name the new place. No code of the relay changes.

**buildwarden.** The ledger's documents go, with their book pages. `specs/` then holds the driver contract and
a README that is its index and says where the ledger format is.

- The ten pins are `tools/conformance/ledger/go.mod`, of the same form as the relay's. `make pin-specs` writes it
  and the seams page together, and `check-pins.sh` runs that again and refuses any difference, so a hand edit of
  one does not pass. "What a user sees" has the forms of `SPECS`.
- `check-pins.sh` accepts a commit on a pull request to a program trunk; to `main` it refuses one as now.
- The seams page's row for the ledger links `build-ledger` and shows its pin. A table below it does the same
  for the nine schemas, one row each. The test that holds the other pins holds these ten. The book's ledger
  page and the files under `docs/development/` link to that row, so that one page names the versions. The top
  `README.md` links to buildwarden-specs' `main`.
- Tier 1's `schema-doc` check stays for the driver contract, under GLOBAL-08, which already says that its
  specification and suite change together. GLOBAL-08's paragraph on pins names the ledger with the others,
  and says when a pin may be a commit.
- `specs_test.go` keeps every check that concerns the driver contract, its book page and the pins.

**Merge order**: specs, relay, buildwarden. The builder finishes the specs branch first, since the other two pin
a commit of it. A later commit there that changes one of the ten directories moves both pins; any other does not.

**The tags**, all Jeff's, none of them between the merges:

| When | Tags | Commit |
|---|---|---|
| Before the relay's next release, if that comes before the program lands | ten, `<directory>/v0.1.0-dev.1` | The program trunk of buildwarden-specs |
| When the program lands: after buildwarden-specs is on `main`, before buildwarden is | ten, `<directory>/v0.1.0` | `main` of buildwarden-specs |
| Afterwards | one for each directory that changed, at its own version | As for any specification |

After each round the pins move to those tags, with the commands above. Until then the relay's release check, and
`check-pins.sh` to `main`, refuse and name the pin. Each round of ten is one command, in a clone of
buildwarden-specs, which that repository's README gives under "Releases":

```sh
for d in build-ledger metadata-artifact metadata-environment metadata-environment-container metadata-http-body \
  metadata-http-headers metadata-http-open metadata-redacted environment-oci-image environment-vm-disk-chain; do
  git ls-remote --exit-code origin "refs/tags/$d/<version>" && continue
  git tag -f -a -m "$d/<version>" "$d/<version>" <commit> && git push origin "refs/tags/$d/<version>" || break
done
```

It pushes them one at a time, as that repository's rules ask: GitHub starts no release run for a push of more than
three tags. It stops at the first that fails; run it again as it is, with the same version and commit, until it ends
without an error. It passes over a tag the remote already has and never moves one there: `-f` replaces a local tag
only, such as one whose push failed.

## What a user sees

- **The book's ten ledger pages leave buildwarden's site.** Each published address, and the older
  `/design/ledger-spec.html`, forwards to the document in buildwarden-specs on GitHub. The site is built from
  `main` only, so this happens when the program lands. The ten addresses are `/specs/<directory>/v1.html`; each
  forwards to `https://github.com/buildwarden/buildwarden-specs/blob/main/<directory>/v1.md`, and the older one
  to `build-ledger`'s.
- **A later relay release's manifest** lists ten more entries in `specs`, `<directory>/<version>` for each of the
  ten, among the others the relay implements. The field and its form are unchanged.
- **For contributors to buildwarden**, `make pin-specs`:
  - `SPECS` takes the ten names as it takes the others, `<directory>@<version>`, and a commit in place of a
    version.
  - `ledger` stands for all ten: `SPECS="ledger@<commit>"` or `SPECS="ledger@v0.1.0"`. It fails, changing nothing,
    when one of the ten has no such version.
  - A move of other specifications leaves the ten as they are, at a commit too.
  - `REF`, `SPECS=latest` and `SPECS=newest` move the ten with the rest. The last two stop, changing nothing, and
    name each of the ten that has no tag yet.
- **For contributors to buildwarden-specs**: `make check-ledger`.
- **Unchanged**: `warden`, its output, every ledger, and the names inside them.

## Defaults and fallbacks

None is added or changed. `make pin-specs` still has no default, and no pin falls back to another version.

## Security

No boundary changes: no byte that `warden` or the relay writes, reads or checks is different. The branches
touch paths the profiles list under `security`, for this alone: buildwarden's workflow path lists and a comment
in `ledger/`; the relay's `xtask/`, `pins.toml` comment and a comment in `ledger.rs`. `check-pins.sh` is widened
for a program trunk only; a commit is as fixed as a tag, and `go.sum` holds its content. The release workflow of
buildwarden-specs gains no permission.

## Tests

- **Finding the format**: `make check` in buildwarden-specs, with a failing example for each row of the table
  above. `git diff --no-index` of the nine schema files against buildwarden's shows nothing; the PR has it.
- **Pinning**: `warden`'s pin tests gain a commit accepted to a program trunk and refused to `main`; the relay's
  gain the ledger's ten pins, one missing and two commits refused, and that no suite is built from them.
  `pin-specs.sh`'s gain `ledger@`, and `check-pins.sh`'s one of the ten edited by hand and refused.
- **Tags**: `ledgercheck/`'s tests check a tag of each kind, in a repository they make: right, at the wrong
  version, on the wrong branch, and of a directory that is not one of the ten.
- **Old ledgers**: `ledger/`'s tests, unedited but for a comment. `TestLiveLedger` checks a real relay's ledger
  against the pinned schemas, and fails when the pin has none. The relay's parity run passes with
  the schemas from the pin.
- **Links**: the book builds, and each forwarded address names a file of the specs branch.
- **`macos-any`**, the item's one host: in buildwarden, the five commands of `testing.md`, "macOS", the last of
  which runs `TestLiveLedger` against the pinned schemas; and in buildwarden-specs, `make check-ledger`. Each
  exits 0. The relay has no case there: its parity run is Linux's, in CI.
