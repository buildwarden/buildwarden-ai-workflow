# ci-macos-runner-unassigned

## What and why

GitHub gave no runner to 42 of our 126 macOS jobs since 2026-12-17 and
cancelled them, turning pull requests red with no code at fault. The macOS
jobs leave both repositories' CI, and the same commands run on Jeff's Mac as
`validate/macos-any`.

## Decided by Jeff

- The Mac tests stay out of GitHub's CI and run through the loop until there
  is dedicated hardware for them (2026-12-24).
- No GitHub Mac run remains, not after a merge nor weekly: approved on a card
  with the brief, https://claude.ai/artifact/VEUxhv5E8R4MfH8zLxjgvi.

## Decided without Jeff

- buildwarden-ai-workflow's own Mac job goes with `loop-requires-host`, not
  here: that item changes the same repository and Jeff merges both.
- CONTRIBUTING.md said the keytool job runs on macOS and Windows; it has been
  Linux only, so the sentence is corrected.
