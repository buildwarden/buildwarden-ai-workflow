# BuildWarden's registry is published

## What and why

The registry gets an address and a way to add a driver's release. Row 8 of K5's plan, with
driver-auto-install.
Brief: https://claude.ai/artifact/77sExxJZeumjHCQow55is5. Registry design: buildwarden's
docs/design/driver-registry.md, "The registry".

## Decided by Jeff

- 2026-12-26 (card): "Yes to both", at priority 4.

## Needs Jeff

- GitHub Pages turned on for buildwarden-registry.
- Merging the pull request that adds each driver's first release.

## For the designer

- GitHub starts no CI on a pull request opened with a workflow's own token.
- A pre-release's entry is an ordinary entry; a client leaves it out by its version.
