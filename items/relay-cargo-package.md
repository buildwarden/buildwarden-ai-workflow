# relay-cargo-package

## What and why

buildwarden-relay had no Cargo package on any branch, only licence files, a
placeholder README and spike/. This starts one binary package,
buildwarden-relay, at the repository root, pinned to the toolchain hermit-rs
pins, with CI that builds and tests it. spike/ and the README are untouched.

## Decided by Jeff

- A binary, not a library, pinned to hermit-rs's toolchain (check-in, 2026-12-02).

## Decided without Jeff

- rust-toolchain.toml: hermit-rs's channel (nightly-2026-11-04); its `rust-src`
  is left out, since only a hermit target build needs it, and `rustfmt` is
  listed because CI checks the format.
- CI no longer skips when there is no Cargo.toml: it installs the pinned
  toolchain and runs `cargo fmt --check`, `cargo build --locked` and
  `cargo test --locked` on every run. Cargo.lock is committed, as for any binary.
