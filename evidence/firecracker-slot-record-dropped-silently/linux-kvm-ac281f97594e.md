# firecracker-slot-record-dropped-silently: validate/linux-kvm at ac281f97594e, stopped

Session `linux-amd64-tester1.attended-20261226T223641Z`, 2026-12-28 19:30 to 20:25Z, on
`buildwarden-linux-kvm-tester1`:
`Linux buildwarden-linux-kvm-tester1 6.8.0-155-generic #155-Ubuntu SMP PREEMPT_DYNAMIC Wed Dec 2
12:32:28 UTC 2026 x86_64 x86_64 x86_64 GNU/Linux` (Ubuntu's build, gcc 13.3.0), 2 vCPU, 8 GB, KVM,
Firecracker v1.18.0, go1.27.5 linux/amd64.

## Result: none; the round stopped

The cloud asked for it to stop once the finding below was in, so no case of AGENTS.md ran at this
head and no pass or fail is marked. The step goes to the head with the fix. Nothing ran as root here.

## What was found

### `make test` fails now and then at this head, on a cause older than the branch

`make build` exit 0. `GOFLAGS=-count=1 make test` exit 2: `--- FAIL: TestReapRunProcess`,
`reap_linux_test.go:56: reap = 2, <nil>`. The run process was left unmatched, so only the two work
directories were removed. Rates seen:

| Where | Runs | Failed |
|---|---|---|
| ac281f9, `make test` | 1 | 1 |
| ac281f9, `go test -count=1 ./...` | 8 | 1 |
| ac281f9, `go test -count=1 ./internal/firecracker/` | 15 | 0 |
| ac281f9, `-run 'TestReapRunProcess$' -count=100`, then `-count=1000` | 1100 | 0 |
| trunk eb560a9d, `go test -count=1 ./...` | 10 | 0 |
| trunk eb560a9d, `-run 'TestReapRunProcess$' -count=1000` | 1000 | 1 |

The test's helper `child()` (`exec.Command("sleep", "600").Start()`, then `processRecord` at once)
is the same at trunk and at this head.

### A process just started can still show its parent's executable

A probe (its source beside this file, `exeprobe.go.txt`) does the following, n times: start `sleep
600` with `exec.Command(...).Start()`, then at once `readlink /proc/<pid>/exe` and read
`/proc/<pid>/stat`, then kill and wait. It counts the executable it saw, `SELF` when it is the
probe's own, with the stat's comm. Built with go1.27.5, run as jeff on this kernel:

| Run | n | `/usr/bin/sleep` | `SELF`, comm `(probe)` | `SELF`, comm `(sleep)` |
|---|---|---|---|---|
| 19:40Z | 3000 | 2659 | 331 | 10 |
| 20:07Z | 3000 | 2835 | 164 | 1 |
| 20:07Z | 3000 | 2875 | 125 | 0 |

So 4 to 11% of the time, the child Start has returned still shows the parent's executable in
`/proc/<pid>/exe`. In a few cases the comm already says `sleep`.

### The driver recorded VMMs under its own path

`startVMM` (`vm_linux.go`) calls `processRecord(c.Process.Pid, ...)` right after `c.Start()`. In
the earlier traced round at explicit-build-input-firecracker 9bcaa6f (`.scratch/session-ebf2/pids.log`
on the machine), the 0.1 s saves of `firecracker-slot-*.pids` held 30152 record lines naming
`/usr/local/bin/firecracker`. They also held 137 lines, for two VMMs, naming
`.../explicit-build-input-firecracker/dist/warden-driver-firecracker`. For example:

```
2893654 116088513 - /home/jeff/buildwarden-ai-workflow/.scratch/buildwarden/buildwarden-driver-firecracker/explicit-build-input-firecracker/dist/warden-driver-firecracker
   stat 2893654: 2893654 (firecracker) S 2893012 2893654 2868308 0 -1 4194304 7473 ... 116088513 ...
   exe 2893654: /usr/local/bin/firecracker
```

Neither was kept, so nothing failed there. If the record of a kept relay gets the driver's path,
`present()` later sees another executable and counts the VMM as gone. `acquireSlot` then removes
the pid file and takes the slot the relay still holds, with no `killing` line. That is the failure
of `linux-kvm-9bcaa6f5a16c.md` (`wfc0r is held by a process no build of this user records`, and a
clean that killed nothing), though that round's pid file was not seen.
