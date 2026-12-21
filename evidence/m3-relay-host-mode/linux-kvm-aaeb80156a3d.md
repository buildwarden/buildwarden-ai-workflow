# m3-relay-host-mode: validate/linux-kvm at buildwarden-relay aaeb80156a3d (not marked)

Attended, as `linux-amd64-tester1.attended-20261221T213458Z`, 2026-12-21. Worktrees were detached and clean, before and after:
buildwarden/buildwarden-relay at `aaeb80156a3d034691907d6fe9ecc02db2ac4ecc` (PR 13), and
buildwarden/buildwarden-specs at `f0fa619ec99c60e5a5a848511e6346cfc37790b3` (PR 19). The
machine, toolchains and commands are as in `linux-kvm-36b92f2e3248.md`. Logs are under
`.scratch/session-m3-relay-host-mode-5/logs/`.

Every case of this host passed:
- `conformance build` staged the relay and refused all 15 malformed launches with exit 2,
  and a closed --fd with exit 1. Its `docker build` for relay-oci was refused, because jeff
  is not in the docker group, as before.
- The full root `conformance run` passed every case against relay-host, relay-vm and
  relay-container. relay-oci failed for want of its image.
- `conformance run -target relay-host` passed every case in all 5 runs.
- `parity run` passed both the vm pair and the host pair.

**Not marked:** while the run was going, specs moved to `c7eeae3` ("launch: room in the
darwin frame pair for bursts of frames", `conformance/launch/frames_unix.go`, a unix file
that Linux builds too). The step was given back so it can run again at the new heads.
