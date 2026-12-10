# Relay TLS on aws-lc-rs

## What and why

Saved for scoping on Jeff's word, 2026-12-10, while scoping `m2-relay-core`.
M2 uses rustls with rustls-graviola, keeping the pure-Rust rule. Jeff finds
aws-lc-rs attractive because a FIPS-validated provider opens government
infrastructure in a way the pure-Rust providers may not match. It also
covers every hybrid group (graviola lacks SecP256r1MLKEM768 and
SecP384r1MLKEM1024) and ML-DSA, including rcgen's ML-DSA issuance.

**Switch early if rustls-graviola blocks the Hermit build of the relay**: the
Hermit unikernel milestone (M3) should read this idea when it is scoped. As
of 2026-12-10, graviola built for both Hermit targets but nothing was run
there; aarch64 Hermit needs `-C target-feature=+aes,+sha2` or graviola's CPU
check stops it at start (low/aarch64/cpu.rs:206-218), and whether its x86_64
AVX check passes under Hermit is unverified.

Costs to weigh when scoped: a named exception to deny.toml's bans (cc 1.13.0,
cmake 0.1.58, pkg-config 0.3.34 for aws-lc-sys 0.47.0 / aws-lc-rs 1.19.0, per
the 2026-12-10 probe); a C toolchain in every relay build; a Hermit
cross-build of aws-lc-sys nobody has tried; aws-lc's licences unchecked; and
which aws-lc build carries the FIPS validation (aws-lc-fips-sys) and on which
targets.
