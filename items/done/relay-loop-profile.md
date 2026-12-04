# The relay gets a loop profile with today's gate, so config.yaml can name it before M1

## What and why

buildwarden-relay has no loop profile, so wf runs no gate on relay items and
config.yaml cannot name one. This adds `loop-profile.yaml` at the root of the
relay's `program/componentization`: trunk `program/componentization`, today's
CI as the fast gate, and the security trigger over the code, its build and
toolchain, CI and the profile. After the merge Jeff names it in config.yaml,
with `program/componentization` first in the relay's trunks; M1
(`m1-relay-foundation`) then rewrites it for its workspace.

## Decided without Jeff

- The fast gate's format check is `cargo fmt --check`, as the brief gives it,
  not CI's `cargo fmt --all --check`: the relay is one package, so the two
  check the same files.
