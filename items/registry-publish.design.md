# BuildWarden's registry is published: design

One repository, `buildwarden/buildwarden-registry`, one PR to `program/componentization`.
"The registry design" is buildwarden's `docs/design/driver-registry.md`, approved.

## Decisions

1. **As the brief says.** The registry is the GitHub Pages site
   `https://buildwarden.github.io/buildwarden-registry/`, rebuilt when an entry merges. One command
   copies the entries of a driver's release, runs the checks and opens a pull request, which Jeff
   merges. An entry is never changed, only withdrawn. The compiled files pass the driver-registry
   suite.
2. **One branch publishes at a time**, named in two places: the publish workflow's trigger and the
   command's default `-base`. A test holds the two equal. It is `program/componentization` now and
   becomes `main` in the change that lands the program. Two branches that could both publish could
   replace each other's entries.
3. **A site is deployed by a workflow, from a build artifact.** No branch holds compiled files, so
   none can disagree with the entries.
4. **The command runs on Jeff's machine, with his own `gh` login.** A pull request opened with a
   workflow's token gets no CI until someone approves the run, and a workflow started by hand must
   be on the default branch, which this one is not until the program lands. It also means no stored
   credential.
5. **`add` takes a repository and a tag, not a driver's name.** One release of the container driver
   holds entries of three names, and a tag is what Jeff has just pushed.
6. **An entry is copied byte for byte.** `add` corrects nothing. An entry the registry would refuse
   stops the command, and the fix is a new release of the driver.
7. **`add` takes a release whole or not at all.** One bad entry, or one already in the registry, and
   no pull request is opened.
8. **Only the newest commit of the publishing branch is deployed.** Running an old workflow run
   again would otherwise serve the registry as it was, without the entries added since, which REG-30
   forbids.
9. **The suite runs three times**: on every pull request and before every deployment, over the
   compiled directory; and after a deployment, over the address itself.
10. **CI covers the program branch.** `ci.yml` and `flow18.yml` run for `main` alone today, so a pull
    request that adds an entry would be checked by nothing. Both gain `program/**`, as in the driver
    repositories.

## How it works

**Publishing**, a new workflow, on a push to the publishing branch:

    build:   check; compile; run the suite over the compiled directory; upload it as the site
    deploy:  stop, green and saying so, if this commit is no longer the branch's head;
             deploy to the environment github-pages
    served:  read each compiled file at its address until it is the one compiled, for up to
             15 minutes (Pages lets a copy be kept for 10); then run the suite over the address

- One run at a time, and a run is never cancelled part way.
- It has no manual trigger. A failed run is run again from its page.
- A failure in `served` leaves the site deployed and the run red. Nothing is rolled back: the
  previous files could lack an entry that has been served.
- With no entries it publishes a registry with no names, which is valid. That is what the merge of
  this item puts up.

**Adding a release**, in a clone of this repository:

    registry add <owner>/<repository> <tag>:
        stop unless the tag is v and a version this registry takes, and gh is logged in
        fetch the base branch, and work on it in a temporary worktree
        stop if the branch add/<repository>/<tag> is already on origin
        stop if the release does not exist or is a draft
        download the release's entries; stop if it has none
        for each: it is valid; its version is the tag's; its location is a file of this very
            release; no file of its place is on the base branch
        write them; run check, compile, immutable, and fetch on each new entry
        commit, push the branch, open the pull request
        remove the worktree and the local branch, whether it worked or not

The checkout it is run from is not touched. CI then runs the same checks again, from the base
branch's code and with the suite.

**What it takes from driver-release** (its design, "The files of a release"). A published GitHub
release whose tag is `v` and the entry's version, with each entry as an asset named
`registry-entry-<name>-<os>-<arch>.json`: byte for byte the file this registry keeps, its `location`
being the asset's address in that release and its digest. `add` takes every asset of that name form,
stops if a name and its content disagree, and ignores the other assets. The four drivers that follow
driver-release have the same form.

**Withdrawing an entry** stays an edit by hand: a pull request that adds `yanked` with the reason.
The README says so.

**The suite** is pinned in a module of its own, `conformance/driver-registry/go.mod`, as in the
relay's repository, so the registry's own module keeps no dependency. It needs the tags
`conformance/v0.3.0-dev.10` and `driver-registry/v0.1.0-dev.1` of buildwarden-specs.

**At the landing**, program-land's change to this repository makes the publishing branch `main` in
the two places of decision 2. Jeff lets `main` deploy before he merges it, and stops
`program/componentization` from deploying after. The README has these three lines until then.

## What a user sees

**The address**: `https://buildwarden.github.io/buildwarden-registry/`, with `drivers.json` and
`drivers/<name>.json` under it. The address itself has no page and answers 404, as does every name
the registry does not have.

**`registry add [-base <branch>] <owner>/<repository> <tag>`**, for example

    go run ./cmd/registry add buildwarden/buildwarden-driver-qemu v1.0.0-dev.1

    drivers/qemu/1.0.0-dev.1/darwin-arm64.json
    drivers/qemu/1.0.0-dev.1/linux-amd64.json
    opened https://github.com/buildwarden/buildwarden-registry/pull/7

It exits 0 when the pull request is open, 1 when anything stopped it, and 2 when it is called
wrongly. The branch is `add/<repository>/<tag>`. The pull request's title is `Add <repository>
<tag>`, and its text links the release and lists each entry's name, version, host and guests.

Its errors, each on a line that starts with `ERROR: `; more than one entry's faults are all given:

- `<tag>: want v and a version, such as v1.0.0-dev.1`
- `gh is not on PATH` or `gh is not logged in: run gh auth login`
- `<owner>/<repository> has no release <tag>`; `... is still a draft: publish it first`
- `the release <tag> of <owner>/<repository> has no registry entry`
- `<file>: ` and what `check` says of an entry today
- `<file>: it is the entry of <name> <os>/<arch>`, when the asset's name says another
- `<file>: its version is <version>, and the release is <tag>`
- `<file>: its location is not a file of this release: <location>`
- `<path> is already in the registry: an entry is immutable. Release a new version`
- `<path>: ` and what `fetch` says today when a file is missing or its digest differs
- `the branch add/<repository>/<tag> is already on origin: open its pull request, or delete the
  branch to start again`
- when only the last step fails, what `gh` said, and the `gh pr create` line that finishes it

**`make conformance`** compiles the registry and runs the suite over `dist/`. The other commands do
not change.

**The README** gives the address, how to add a release and how to withdraw an entry, and no longer
says that publishing is not set up. `AGENTS.md` names the publish workflow, and `make conformance`
among the checks before a push.

## Defaults and fallbacks

- `-base`: the publishing branch (decision 2).
- The 15 minutes `served` waits: a constant of the workflow.
- `add` uses the clone's remote `origin`. It has no option for another.
- No fallback: nothing retries another address, another release or a part of a release.

## Security

`warden` will download programs from the addresses this site lists and run them, by default once
driver-auto-install merges. So who can change the site matters.

- Only a merge to the publishing branch changes it. The environment `github-pages` admits that branch
  alone, a setting of Jeff's, so a workflow on any other branch cannot deploy.
- The deploying job alone holds the two permissions Pages needs (`pages: write`, `id-token: write`).
  It checks out nothing and runs none of the repository's code. Every other job has a read-only
  token. The new workflow pins each action by commit.
- No pull request runs the publish workflow, and CI on one holds no secret and writes nothing.
- `add` runs nothing it downloads. It writes only files whose place comes from a validated entry, so
  a release cannot put a file elsewhere in the repository.
- A digest is required, and checked when an entry is added and again in CI. It shows that a file has
  not changed since its release, not who made it: the trust is in the driver's repository and in
  Jeff's merge. This registry is still no root of trust, and an operator can name another.

## Tests

- **`warden` reads the registry at one address**: the suite over the compiled files of a registry
  with no entries and of one with several drivers; then `served`, on the first real publication.
- **Adding a release**: `go test` runs `add` against a local git remote, a stand-in for `gh` and a
  local server of files. One release of one name and one of three names each give one branch with
  exactly the release's bytes. Each error above leaves no branch on the remote, no worktree and an
  untouched checkout.
- **Nothing old is deployed**: the head check, over a commit that is the head and one that is not.
- **One branch publishes**: the workflow's trigger and the default `-base` name the same one.
- No native host. The first real use of `add` is qemu's first release.
