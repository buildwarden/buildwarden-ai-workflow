# ledger-specs-move: design

**Not complete.** It stops at the layout of the moved directories, question 1 of the item. What waits for the
answer is listed at the end; nothing here assumes one.

Three repositories, one PR each to `program/componentization`: `buildwarden-specs` (receives), `buildwarden`
(gives up) and `buildwarden-relay` (points and pins). "The ledger's documents" are `build-ledger/`, the seven
`metadata-<name>/` and the two `environment-<type>/` directories of buildwarden's `specs/`.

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
   because other documents and tests cite the number.
5. **The ledger's documents are the one specification there with no numbered requirements, no suite and no
   command.** They are moved, not rewritten. The repository's README says so beside its conventions. A suite
   is the idea `ledger-format-suite`.
6. **The checks move whole, and nothing under `conformance/` in buildwarden-specs changes.** That folder is
   the test harness: a change to it makes every specification require a new harness tag, which only Jeff
   can create. The new checks are tests and a small program beside the ledger's documents, run by `make check`.
7. **Both pins name a commit, and no tag is needed between the merges.** `warden` and the relay pin the head
   commit of the specs PR, which stays on the program trunk because that PR is merged with a merge commit, as
   every one there has been. The relay's pins may do this already (its `INTERIM` list, Jeff's relaxed pinning
   of 2026-12-11); `warden`'s may on a program trunk only, from this item on. Neither may on `main`.
8. **`warden`'s ordinary tests need no schema.** Only the live test of a real relay's ledger reads them, and
   it takes them from the pinned version, as the live test of the release manifest's schema does. No copy of
   a schema stays in buildwarden.
9. **There is no working draft to move or finalize.** Every one of the ten documents is v1. The rule and the
   check that keep a draft off `main` move all the same.

## How it works

**buildwarden-specs.** The documents, with `CHANGELOG.md` headed `v0.1.0`. Links between them stay relative;
the rows that name a machine schema on buildwarden's `main` become relative links too. The links into
buildwarden's `specs/` in `relay-claim`, `relay-guest-api`, `collector-outputs` and `relay-release-forms`
become relative; no requirement there changes. The README's index gains seam 4, and its paragraph on reserved
names keeps `driver-contract/` alone. The comments of the harness that name buildwarden's document at a
commit stay: that commit is what the harness was written from, and it stays in the history.

`make check` gains, for the ledger's documents, the checks that hold them in buildwarden today:

| Check | Today |
|---|---|
| Each schema has its document of the same version beside it, and the reverse; `build-ledger/` holds no schema; no other file is among them | tier 1's `schema-doc` |
| A schema and its document change in the same pull request, measured from the branch it goes to. A commit trailer excuses one, spelled as in buildwarden: `Tier1-Allow: RELAY-05 <path-glob>: <reason>` | the same |
| Each schema is JSON Schema 2020-12 with an `$id`, and no two share one | `specs/specs_test.go` |
| The nine `$id`s are exactly today's, and the index's table names each with its document | New: the move is when one could slip |
| A working draft is listed as unreleased and does not reach `main` | `specs/specs_test.go` |

The release workflow attaches no program to a ledger tag, as for the harness's.

**buildwarden-relay.** The pin is under `conformance/`, beside the others, and is left out wherever the suites
are built or run. The parity run takes the schemas from it, no longer from the commit the Go relay is
built from; the nine files are the same in both. `AGENTS.md`, `docs/rules.md`, `conformance/README.md`,
`parity/README.md` and the comments in `ledger.rs` and `pins.toml` name the new place. No code of the relay
changes.

**buildwarden.** The ledger's documents go, with their book pages. `specs/` then holds the driver contract and
a README that is its index and says where the ledger format is.

- The pin is under `tools/conformance/`. `make pin-specs` moves it, and takes `<directory>@<commit>` as well as
  a version. `check-pins.sh` accepts a commit on a pull request to a program trunk; to `main` it refuses one as
  now.
- The seams page's row for the ledger shows and links the pinned version, held by the test that holds the
  others. The book's ledger page and the files under `docs/development/` link to that row, so that one place
  names the version. The top `README.md` links to buildwarden-specs' `main`.
- Tier 1's `schema-doc` check stays for the driver contract, under GLOBAL-08, which already says that its
  specification and suite change together. GLOBAL-08's paragraph on pins names the ledger with the others,
  and says when a pin may be a commit.
- `specs_test.go` keeps every check that concerns the driver contract, its book page and the pins.

**Merge order**: specs, relay, buildwarden. The builder finishes the specs branch first, since the other two
pin its head: a later commit there moves both pins and sends every host again.

**Afterwards**, not between the merges: before the relay's next release, and before the program lands on
`main`, Jeff tags the ledger specification and both pins move to that tag.

## What a user sees

- **The book's ten ledger pages leave buildwarden's site.** Each published address, and the older
  `/design/ledger-spec.html`, forwards to the document in buildwarden-specs on GitHub. The site is built from
  `main` only, so this happens when the program lands.
- **A later relay release's manifest** lists the ledger specification in `specs`, among the others the relay
  implements. The field and its form are unchanged.
- **For contributors**: `make pin-specs SPECS="<directory>@<commit>"`. `SPECS=latest` and `SPECS=newest` stop and
  name the ledger specification until it has its first tag.
- **Unchanged**: `warden`, its output, every ledger, and the names inside them.

## Defaults and fallbacks

None is added or changed.

## Security

No boundary changes: no byte that `warden` or the relay writes, reads or checks is different. The branches
touch paths the profiles list under `security`, for this alone: buildwarden's workflow path lists and a comment
in `ledger/`; the relay's `xtask/`, `pins.toml` comment and a comment in `ledger.rs`. `check-pins.sh` is widened
for a program trunk only; a commit is as fixed as a tag, and `go.sum` holds its content.

## Tests

- **Finding the format**: `make check` in buildwarden-specs, with a failing example for each row of the table
  above. `git diff --no-index` of the nine schema files against buildwarden's shows nothing; the PR has it.
- **Pinning**: `warden`'s pin tests gain a commit accepted to a program trunk and refused to `main`; the relay's
  gain the ledger's pin, and that no suite is built from it.
- **Old ledgers**: `ledger/`'s tests, unedited but for a comment. `TestLiveLedger` checks a real relay's ledger
  against the pinned schemas, and fails when the pin has none. The relay's parity run passes with
  the schemas from the pin.
- **Links**: the book builds, and each forwarded address names a file of the specs branch.
- **`macos-any`**: the five commands of `testing.md`, "macOS", in buildwarden; and `go test ./...` for the
  ledger's documents in buildwarden-specs. The relay has no case there: its parity run is Linux's, in CI.

## Waiting for question 1

The paths of the `metadata-<name>/` and `environment-<type>/` directories; how many Go modules, change logs,
tags and pins there are; the form of each pin; the exact links and forwarded addresses.
