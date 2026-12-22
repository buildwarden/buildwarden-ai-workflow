# m3-relay-unikernel: validate/linux-kvm at buildwarden-relay 692977bb1f09

## Session

Attended, as `linux-amd64-tester1.attended-20261222T190942Z`, 2026-12-22, 19:10 to 22:00 UTC.
Machine linux-amd64-tester1: DigitalOcean droplet, DO-Premium-Intel, 2 vCPUs, Linux
6.8.0-155-generic x86_64, /dev/kvm, qemu 8.2.2. Worktrees, detached and clean before and after,
at the pushed heads:

- buildwarden/buildwarden-relay `feat/m3-relay-unikernel` at `692977bb1f0915c32ebbaacccabc15c5cc2889b5` (PR 15)
- buildwarden/buildwarden-specs `feat/m3-relay-unikernel` at `ba5e6cda2ce0dec1d14fe47bdeea3c28504be187` (PR 21)

Run as root (sudo, Jeff's standing allowance for BuildWarden test runs on this machine):
`xtask conformance run`, `xtask bench run`, and the single-case suite runs below. The rest ran as jeff.
Logs: `.scratch/session-m3-relay-unikernel/logs/` on the machine. Postern work on this
machine was kept idle for the whole session.

## Result: fail, CLAIM-19 against relay-unikernel-x86_64 in 2 of 4 rounds

Everything else on the design's linux-kvm list passed.

| Command | Exit | Result |
|---|---|---|
| `cargo xtask unikernel build` | 0 | `target/unikernel/x86_64/{loader,relay}` |
| `cargo xtask appliance build` | 0 | from Alpine 3.25.0 |
| `cargo xtask conformance build` | 1 | suites and relay built; only the last step, `docker build` of the relay-oci image, refused (jeff not in the docker group). Feeds relay-oci only. |
| `cargo xtask bench build` | 0 | |
| `cargo test` (relay-hermit, relay-core, xtask) | 0 | relay-hermit 14 passed |
| `cargo xtask check-pins` | 0 | |
| `cargo xtask check-pins --online` | 1 | only "tag v0.13.2-bw.3 ... names nothing", the tag that does not exist yet on purpose |
| specs `make test` | 0 | |
| `sudo ... xtask conformance run` (default targets) | 1 | relay-host, relay-vm, relay-container 0 failed; relay-oci every case failed (no image, above) |
| `sudo ... xtask conformance run -target relay-unikernel-x86_64 -target relay-unikernel-x86_64-frames -target relay-appliance-x86_64`, 4 rounds | 0, 1, 1, 0 | each round about 20 min; rounds 2 and 3: CLAIM-19 on relay-unikernel-x86_64, every other case on every target passed |

Per round, each target's suites (bootstrap-config, collector-inputs, collector-outputs,
relay-claim, relay-guest-api): relay-unikernel-x86_64 7, 11, 8, 48+7 n/a, 64+6 n/a;
relay-unikernel-x86_64-frames 7, 11, 8, 48+7 n/a, 68+2 n/a; relay-appliance-x86_64 7, 11, 8,
48+7 n/a, 64+6 n/a. In rounds 2 and 3 relay-claim on relay-unikernel-x86_64 was 47 passed,
1 failed.

The failing case, relay-claim v0.2.0 "the refusal of an unknown member names it" (CLAIM-19),
both times right after CLAIM-22, with:

    the harness's upstream: upstream: the resolver on 192.0.2.53:53: listen udp 192.0.2.53:53: bind: address already in use

The harness could not bind its own resolver, so the case never reached the relay. Run alone
5 times, and as the pair CLAIM-22 then CLAIM-19 6 times, it passed every time. It looks like a
harness socket from an earlier case of the suite still holding 192.0.2.53:53 on the `ip`
target, which would make it a specs-side issue, but I did not prove that.

No TLS "bad record MAC", no unexpected 502 (the only 502s are the cases that expect one, and
they passed) and no hang in any of the 4 rounds, nor in the bench's HTTPS, HTTPS x 8 and
Small runs.

## Entropy

Unikernel booted under KVM with q35, 1 CPU, 512M, two virtio-net-pci (disable-legacy=on), 30 s each:

| CPU | Entropy device | Console |
|---|---|---|
| `host,-rdseed` | none | `No entropy source: the processor has none and there is no virtio entropy device`; no start line, VM idle until stopped |
| `host` (RDSEED) | none | `relay 0.0.0 started: mode vm, claim address 10.0.2.15:8301` |
| `host,-rdseed` | virtio-rng-pci, disable-legacy=on | started (a transitional virtio-rng without disable-legacy is skipped and it fails closed as above) |

## Token on the console

Each boot above took a random 24-byte hex claim token on its command line. A search of the
three consoles found it 0 times, including the one that started.

## GUEST-38

Each GUEST-38 case alone, as root, wall clock including the target's boot:

| Target | forwards to the collector | collector refuses | 256 MiB limit, then 413 |
|---|---|---|---|
| relay-unikernel-x86_64 | 1.7 s | 0.9 s | 62.0 s |
| relay-unikernel-x86_64-frames | 1.2 s | 1.0 s | 60.4 s |
| relay-appliance-x86_64 | 2.3 s | 2.0 s | 4.8 s |

All passed, in every round too.

## Throughput

`sudo env "PATH=$PATH" target/debug/xtask bench run`, exit 0, 2,500 s, machine otherwise idle.
`target/bench/throughput-20261222T215636Z.md`:

Throughput of the relay's forms: the median of five runs (lowest to highest)

- machine: DigitalOcean Droplet
- CPU: DO-Premium-Intel, 2 CPUs
- kernel: 6.8.0-155-generic
- qemu: QEMU emulator version 8.2.2 (Debian 1:8.2.2+ds-0ubuntu1.20)
- buildwarden-relay: 692977bb1f0915c32ebbaacccabc15c5cc2889b5
- Go relay (buildwarden): 480069a287922c760d3c7f17e5a5018a4edf2841
- hermit-kernel: ab3cfd1142ec9b36b8ae7155148c95d3223aefd3
- hermit-loader: 47c70ab7c247dd72d38b3c9a2d3c4a1405be69ed
- harness: v0.3.0-dev.2.0.20261222180145-ba5e6cda2ce0

Build side: Linux's stack (`ip`)

| Form | CPUs | HTTP, MiB/s | HTTPS, MiB/s | HTTPS x 8, MiB/s | Small, requests/s |
|---|---|---|---|---|---|
| unikernel | 1 | 6 (6 to 7) | 6 (6 to 6) | 5 (5 to 6) | 67 (66 to 67) |
| appliance | 1 | 40 (38 to 45) | 40 (39 to 41) | 38 (37 to 38) | 1100 (992 to 1305) |
| Rust relay, vm mode | 2 | 64 (62 to 64) | 59 (56 to 60) | 102 (95 to 104) | 1788 (1634 to 1829) |
| Go relay, vm mode | 2 | 59 (57 to 66) | 51 (50 to 51) | 131 (127 to 136) | 1688 (1550 to 1785) |

Build side: The harness's stack (`frames`)

| Form | CPUs | HTTP, MiB/s | HTTPS, MiB/s | HTTPS x 8, MiB/s | Small, requests/s |
|---|---|---|---|---|---|
| unikernel | 1 | 7 (7 to 7) | 7 (7 to 7) | 4 (4 to 4) | 64 (63 to 65) |
| Rust relay, host mode | 2 | 37 (36 to 39) | 34 (34 to 37) | 31 (22 to 37) | 1276 (1216 to 1298) |
| Go relay, host mode | 2 | 38 (37 to 39) | 31 (29 to 33) | 39 (37 to 42) | 962 (926 to 1129) |
