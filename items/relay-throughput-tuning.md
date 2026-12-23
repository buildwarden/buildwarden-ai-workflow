# Measure and tune the relay's throughput under concurrent load

## What and why

Saved for scoping, to be done later (Jeff, 2026-12-23). What matters to him is
throughput under concurrent load: in most builds it far outweighs the relay's
start-up time and image size.

## Known so far

- Hashing every byte (sha256, sha1, md5, blake2b) is about three quarters of
  the relay's busy time on linux-amd64-tester1, whose CPU has no SHA
  instructions; the ceiling there is about 50 MiB/s per core.
- With SHA instructions the four hashes together ran at about 205 MiB/s per
  core in a cloud container. md5 and blake2b have no such instructions, so
  they set the limit.
- `cargo xtask bench` gives its VM forms one CPU and at most eight
  connections. It shows neither several cores nor heavier concurrency.
- linux-amd64-tester1 has two cores, which the VM, the load and the origins
  share, so it cannot show how the relay scales. The Windows machine's WSL2
  has KVM, SHA instructions and 24 logical CPUs; it lacks qemu and Rust.
- Each form's numbers of 2026-12-23 are in
  `evidence/m3-relay-unikernel/linux-kvm-9859c3d29325.md`.
- Jeff is fine with targeting modern processors, perhaps with a compatibility
  build beside the default one.
