# profile-unaffected-agent-docs

## What and why

buildwarden's loop profile (`docs/development/loop-profile.yaml`) left the
top-level prose files out of every host's `native.unaffected` list, so a
branch that touches AGENTS.md, such as a builder resolving a trunk-merge
conflict there, made every native pass stale (extract-qemu's macos-qemu
pass). This adds AGENTS.md, CLAUDE.md, CONTRIBUTING.md and README.md to every
host's list on `program/componentization`. Nothing in the build reads them.
wf's logic, main's copy of the profile and every other path are unchanged.
