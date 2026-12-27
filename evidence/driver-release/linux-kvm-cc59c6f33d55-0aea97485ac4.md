# driver-release: validate/linux-kvm at buildwarden cc59c6f33d55, driver-qemu 0aea97485ac4

Session `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-27 19:10 to 19:55Z, on
`buildwarden-linux-kvm-tester1`: Ubuntu 24.04, Linux 6.8.0-155, x86-64, 2 vCPU, 8 GB, KVM,
QEMU 8.2.2, Go 1.27.5. Both worktrees detached and clean at the pushed heads: buildwarden
`cc59c6f33d551dc806005efb173471d66499f0fe` (PR 218, unchanged) and buildwarden-driver-qemu
`0aea97485ac43e73882d2e8985995a9d03a7b8db` (PR 7). Nothing ran as root; no sudo, no install.
Logs: `.scratch/session-drel/logs`, build link `.scratch/session-drel/bl` (on the machine).
The previous round's fail is `linux-kvm-cc59c6f33d55-0a558de311b6.md`; since 0a558de the branch
changed only `internal/qemu/main_test.go` and `internal/qemu/procs_live_test.go` (the helper
`sleeper` now waits for the copy to say it sleeps). The whole suite ran again; nothing carried.

## Result: pass

The race fix, on the machine that showed the race:

```
both vCPUs busy (two shell loops), go test -count=30 ./internal/qemu -run 'TestHostProcesses|TestReapLiveProcesses':
  run 1 exit 0, 0 FAIL; run 2 exit 0, 0 FAIL; run 3 exit 0, 0 FAIL   (180 runs; 0a558de failed 3 of 60, the trunk 5 of 60)
make build: exit 0
GOFLAGS=-count=1 make test: 6 runs (5 alone, 1 in the suite's build step), each exit 0, 7 packages ok, 0 FAIL
  (0a558de failed 2 of 2, the trunk 1 of 2)
```

## The cases (every one but 5, which is macos-qemu's; Linux guests only)

| Case | Seen |
|---|---|
| 1 host | doctor `ok`; driver list shows the driver beside warden; setup its one line |
| 2 builds | direct-boot (7 valid), `FROM alpine:3.21` with COPY and HTTPS fetch (13 valid, `inspect --verify-disks`), `image prepare ubuntu:24.04` then `--image` build (7 valid), image list, image verify: all exit 0; driver.json names the driver |
| 3 ends | SIGINT 130, SIGTERM 1, kill -9 warden, kill -9 driver, STOP driver then clean (second clean 0), --keep-vms then clean leaves the kept dir: after each 0 QEMUs naming the work dir, no `warden-qemu-*` left but the kept one, removed by hand after |
| 4 suite | `make driver-conformance DRIVER_CONFORMANCE_FLAGS=--guest linux`, both tiers: exit 0, guest linux pass, skips only ext, clean, shell, exited (not listed or false) |
| 6 build link | `make build-link`, no sudo, no other QEMU: exit 0, 1318 lines pass, 0 fail; the host's public address 146.190.57.230 has its lines (51) |
| 7 relay release | cache moved aside: first build `Downloading relay 1.0.0-dev.1`, second not; inspect passes; relay.log `relay 1.0.0-dev.1 started: mode vm`, no token; local copy with `manifest` builds; wrong `sha256:` refused in 0 s, 0 QEMUs; empty initramfs ends in 5 s with the console's last lines and relay.log's path. Cache restored: 3 entries |
| 8 relay size | default `-m 512 -smp 1`, build passes; 1024/2 `-m 1024 -smp 2`, build passes; 256 MiB and 33 CPUs refused, 0 QEMUs; `relay_cpus = 0` refused by doctor |
| 9 one file | doctor ok, both builds pass (7 and 13 valid), driver.json names the copy, its dir one file; digests are guestfiles' (vmlinuz c45fdd18, initramfs 1bb64704, warden-io-linux f75c2a29); same with junk files and a go.mod above; `image verify` names no work dir (0): it exits 1 on one `missing` entry, the previous round's build-link image, whose directory this session moved aside before this round; plain `go build` refused by doctor and by a build with `built without its guest files`, 0 QEMUs |
| 10 release file | dry run 52155829530 at 0aea974 (success), artifact `release`, chmod +x, linux-amd64 sha256 9f48fd24: `driver-release check` says `describe was run`, exit 0; the file alone passes the static tier (21 ok, 1 skip ext); on PATH with no go: doctor ok, direct-boot (7 valid) and FROM alpine:3.21 (13 valid) pass; describe version 0.0.0-dryrun, host linux/amd64 |

Not run: case 5 (macos-qemu's), Windows guests (`qemu-windows-guests`).

## End state

No `qemu-system-*`, no `warden-qemu-*` in /tmp, relay cache at its 3 entries, the CPU loops
stopped, Firecracker service untouched, no mirror config or ufw rule.
