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

## Needs Jeff

- Before the build: the tags `conformance/v0.3.0-dev.10`, then `driver-registry/v0.1.0-dev.1`, in
  buildwarden-specs. The suite cannot be pinned without them, and driver-install needs them too.
- Before this item's pull request merges, which windows-desktop does by itself: in
  buildwarden-registry's settings, Pages with the source "GitHub Actions", then in the environment
  `github-pages` the branch `program/componentization` as one that may deploy, `main` removed. If it
  merges first, the publish run is red; he makes the settings and runs it again. If the repository
  is private, it has to be public first.
- After each driver's release: `registry add`, then merging the pull request it opens.
- At the landing: let `main` deploy to `github-pages` before the merge, and remove
  `program/componentization` after it.
