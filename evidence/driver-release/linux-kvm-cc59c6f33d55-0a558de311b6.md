# driver-release: validate/linux-kvm at buildwarden cc59c6f33d55, driver-qemu 0a558de311b6

Session `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-27 17:20 to 18:20Z, on
`buildwarden-linux-kvm-tester1`: Ubuntu 24.04, Linux 6.8.0-155, x86-64, 2 vCPU, 8 GB, KVM,
QEMU 8.2.2, Go 1.27.5. Both worktrees detached and clean at the pushed heads: buildwarden
`cc59c6f33d551dc806005efb173471d66499f0fe` (PR 218) and buildwarden-driver-qemu
`0a558de311b625a38779f1b38f133696c3ee2840` (PR 7). Nothing ran as root; no sudo, no install.
Logs: `.scratch/session-drel/logs`, build link `.scratch/session-drel/bl` (on the machine).

## Result: fail

`make test` in buildwarden-driver-qemu exits 2: `internal/qemu` fails `TestHostProcesses` and
`TestReapLiveProcesses`. Every case of `AGENTS.md`'s list run here showed what it expects.
`origin/program/componentization` (merge base 68bf1fe) fails the same way; the tests and the
code they test are unchanged by the branch.

```
make build: exit 0
GOFLAGS=-count=1 make test: exit 2, twice (17:20Z and 18:05Z)
  ok   cmd/warden-driver-qemu, internal/qemu/guestfiles, tools/build-link, tools/build-link/probe,
       tools/build-vm, tools/statement
  FAIL internal/qemu
--- FAIL: TestHostProcesses (0.03s)
    procs_live_test.go:81: listed [{PID:2543412 Started:111078091 Executable:/tmp/TestHostProcesses4085472645/001/qemu-system-test Args:[-m 512]}],
      want {PID:2543412 Started:111078091 Executable:/tmp/go-build785160473/b290/qemu.test Args:[-m 512]} among them
--- FAIL: TestReapLiveProcesses (0.18s)
    procs_live_test.go:101: reap removed 2, <nil>, want the driver, the QEMU and the work directory
        Removing the build's QEMU, process 2543424 (.../001/qemu-system-test)
        Removing .../002/warden-qemu-k3v9x2ab-1234
```

What is known of the cause, as facts: it is timing. `go test -count=1 ./internal/qemu -run
'TestHostProcesses|TestReapLiveProcesses'` alone passes 3 of 3, and `go test ./internal/qemu`
alone passes; with the two vCPUs kept busy, `-count=30` of the two fails 3 of 60 at the head and
5 of 60 at the merge base. Under `make test` (packages in parallel) it failed 2 of 2 at the head
and 1 of 2 at the merge base. The failing record is the one `sleeper` (procs_live_test.go:20)
takes right after `cmd.Start`: its `/proc/<pid>/exe` is still the test binary, while the listing
moments later sees the copy, so the helper reads the child before its exec has shown there. In
the reap test the run process's record is then wrong and its three-way match misses it.

## The cases (every one but 5, which is macos-qemu's; Linux guests only)

| Case | Seen |
|---|---|
| 1 host | doctor `ok`; driver list shows the driver beside warden; setup its one line |
| 2 builds | direct-boot, `FROM alpine:3.21` with COPY and HTTPS fetch (`inspect --verify-disks`), `image prepare ubuntu:24.04` then `--image` build, image list, image verify: all exit 0; driver.json names the driver |
| 3 ends | SIGINT 130, SIGTERM 1, kill -9 warden, kill -9 driver, STOP driver then clean (second clean 0), --keep-vms then clean leaves the kept dir: after each 0 QEMUs naming the work dir, no `warden-qemu-*` left but the kept one, removed by hand after |
| 4 suite | `make driver-conformance DRIVER_CONFORMANCE_FLAGS=--guest linux`, both tiers: exit 0, guest linux pass, skips only ext, clean, shell, exited (not listed or false) |
| 6 build link | `make build-link`, no sudo, no other QEMU: exit 0, 1318 lines pass, 0 fail; the host's public address 146.190.57.230 has its lines (relay-side tcp ...:40823 from 146.190.57.230) |
| 7 relay release | cache moved aside: first build `Downloading relay 1.0.0-dev.1`, second not; inspect passes; relay.log `relay 1.0.0-dev.1 started: mode vm`, no token; local copy with `manifest` builds; wrong `sha256:` refused in 1 s, no QEMU; empty initramfs ends in 5 s with the console's last lines and relay.log's path. Cache restored: 3 entries |
| 8 relay size | default `-m 512 -smp 1`, build passes; 1024/2 `-m 1024 -smp 2`, build passes; 256 MiB and 33 CPUs refused, 0 QEMUs; `relay_cpus = 0` refused by doctor |
| 9 one file | doctor ok, both builds pass, driver.json names the copy, its dir one file; digests are guestfiles' (vmlinuz c45fdd18, initramfs fe2249b1, warden-io-linux f75c2a29); same with junk files and a go.mod above; `image verify` names no work dir (it exits 1 on 3 entries of worktrees removed earlier, outside this round); plain `go build` refused by doctor and by a build with `built without its guest files`, 0 QEMUs |
| 10 release file | dry run 52144217091 at 0a558de, artifact `release`, chmod +x: `driver-release check` on the linux-amd64 entry and file says `describe was run`, exit 0; the file alone passes the static tier (21 ok, 1 skip ext); on PATH with no go: doctor ok, direct-boot (7 valid) and FROM alpine:3.21 (13 valid) pass, driver.json version 0.0.0-dryrun |

Not run: case 5 (macos-qemu's), Windows guests (`qemu-windows-guests`).

## End state

No `qemu-system-*`, no `warden-qemu-*` in /tmp, relay cache at its 3 entries, Firecracker
service active and untouched, no mirror config or ufw rule left. The merge-base worktree used
for the comparison was removed.
