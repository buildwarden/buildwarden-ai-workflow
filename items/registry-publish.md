# BuildWarden's registry is published

## What and why

The registry gets an address and a way to add a driver's release. Row 8 of K5's plan, with
driver-auto-install.
Brief: https://claude.ai/artifact/77sExxJZeumjHCQow55is5. Registry design: buildwarden's
docs/design/driver-registry.md, "The registry".

## Decided by Jeff

- 2026-12-26 (card): "Yes to both", at priority 4.
- 2026-12-27 (card, design review): the design is approved.

## Decided without Jeff

- `add` runs on Jeff's machine with his own `gh` login, not as a workflow. GitHub now runs CI on a
  pull request a workflow opened, but only once someone approves the run, and a workflow cannot be
  started by hand until it is on `main`.
- `add` takes a repository and a tag. It copies the entries byte for byte, and a release whole or
  not at all.
- One branch publishes at a time, named in two places that a test holds equal. program-land changes
  both to `main`.
- Only the newest commit of that branch is deployed, so that running an old run again cannot take
  entries away.
- After each deployment the workflow reads the site until it serves the new files, for up to 15
  minutes, and runs the suite over the address.
- `ci.yml` and `flow18.yml` gain `program/**`: today no check runs on a pull request to the program
  branch.
- Withdrawing an entry stays an edit by hand, in a pull request; the README says how.
- The site has no page of its own at its address, which answers 404.
- Built: `add` works on a detached commit, so there is no local branch to remove or to run into.
- Built: an asset named `registry-entry-*.json` whose name is in another form than its content gives is
  refused, not passed over.
- Built: when only the last step fails, the `gh pr create` line comes with the pull request's whole
  text, so it is several lines long.
- Built: the head check is a script inside the workflow, since that job runs no code of the
  repository. A test takes it from there and runs it.
- Built: `queue: max` on the publish runs, so that no waiting run is cancelled. By default an old run
  that is run again could cancel the newest commit's and then deploy nothing (f1). GitHub keeps up to
  100 waiting runs this way.
- Built: the site's artifact has the run attempt in its name and is kept for 30 days. GitHub's
  deploy step refuses a run that has two of one name, which running all of a run again would make.
- Built: `.gitattributes` keeps git from converting an entry's line endings on a Windows clone.
- Built: `make test` runs the suite too, over a registry with no entries and one with several drivers.
- `ci.yml` and `flow18.yml` keep their actions pinned by tag: only the new workflow is pinned by commit.

## Needs Jeff

- Done, 2026-12-27: the two tags of buildwarden-specs that the suite is pinned at.
- Before this item merges, in buildwarden-registry's settings, in this order:
  1. Pages: the source "GitHub Actions".
  2. Environments, `github-pages`: "Selected branches and tags", with `program/componentization`
     added and `main` removed.
  3. Last, Rules: a ruleset for `program/componentization` with what the one for `main` has: a pull
     request needed, the check `ci-ok` required, no force-push and no deletion. This branch has none
     today, unlike the program branches of the relay, the specifications and qemu. Without it anyone
     who can write to the repository can push to the branch and so change what is published, and
     windows-desktop does not merge a trunk that requires no check.
  The repository is public already. If 1 or 2 is missing when it merges, the publish run is red: he
  makes the setting and runs the failed jobs again.
- After the merge: see that the `publish` run is green. It is the first proof of the deployment and of
  the address, which nothing before the merge can test.
- After each driver's release: in a clone of buildwarden-registry on `program/componentization`, `go
  run ./cmd/registry add buildwarden/<repository> <tag>`, then merge the pull request it opens.
- At the landing: let `main` deploy to `github-pages` before the merge, and remove
  `program/componentization` after it.
