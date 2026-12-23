# m3-relay-unikernel: validate/macos-qemu at buildwarden-relay 94b0a925faf0

Session `macbook.attended-20261223T022722Z` (attended; Jeff away, nothing needed him), 2026-12-23. Mac,
Apple M5 Max, macOS 27.2.1, QEMU 11.2.0, `cargo 1.100.1`, `go1.26.5
darwin/arm64`. Worktrees detached and clean at the pushed heads, unchanged
through the run: buildwarden-relay `94b0a925faf0cd79aeebb91b03c54252b15423e4`,
buildwarden-specs `6bffa3e02f691bb27ff908724f25a4cb5d9168de`. The build
fetched hermit-kernel at `4cc6e0b331111124aacd77ec896955fa882658e8`.
Unprivileged throughout.

## Result: **pass**

A fresh `unikernel build` and `conformance build` (`target/unikernel` and
`target/conformance` removed first), then every suite on
`relay-unikernel-aarch64` under HVF, once: 142 passed, 0 failed, 9 not
applicable, the same counts as at `9859c3d29325`. No case reported a hang,
a time limit or a panic, and the timing cases passed.

**GUEST-38**, the 256 MiB upload, run alone twice after the suite: **5 s**
each, as at `9859c3d29325`.

**The wall clock is not a measure this time.** The Mac went in and out of
maintenance sleep (pmset log: "Entering Sleep state due to 'Maintenance
Sleep'" and "DarkWake from Deep Idle", from 02:58Z to 03:31Z), with Jeff away,
so the steps took 10 to 33 min of wall clock against seconds of cargo's own
times; the suite ran 02:57:59Z to 03:30:52Z (2 min 15 s at `9859c3d29325`).
Its cases passed across those sleeps; the GUEST-38 timings ran awake.

So I ran the whole suite again, awake, under `caffeinate -i -s`, at the same
heads and build: 04:17:48Z to 04:20:03Z, **135 s, as at `9859c3d29325`**, with no
sleep or dark wake in the pmset log in that window. 142 passed, 0 failed, 9
not applicable; no hang, no time limit, no panic, no late timer.

```
cd .scratch/buildwarden/buildwarden-relay/m3-relay-unikernel
cargo xtask gate                                   # exit 0, "every step passed"
cargo xtask unikernel build -arch aarch64          # exit 0
unikernel: hermit-loader at 47c70ab7c247dd72d38b3c9a2d3c4a1405be69ed
unikernel: hermit-kernel at 4cc6e0b331111124aacd77ec896955fa882658e8
cargo xtask conformance build                     # exit 0
target/debug/xtask conformance run -target relay-unikernel-aarch64   # exit 0
# (the sleeping run; the awake rerun under caffeinate -i -s gave the same counts in 135 s)
bootstrap-config v0.2.0, conformance v0.3.0: 7 passed, 0 failed, 0 not applicable
collector-inputs v0.2.0, conformance v0.3.0: 11 passed, 0 failed, 0 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 8 passed, 0 failed, 0 not applicable
relay-claim v0.2.0, conformance v0.3.0: 48 passed, 0 failed, 7 not applicable
relay-guest-api v0.2.0, conformance v0.3.0: 68 passed, 0 failed, 2 not applicable
bw-conformance-relay-guest-api run -target conformance/targets/relay-unikernel-aarch64.toml \
  -case "the relay forwards at most 256 MiB of output, cuts short the request that crosses it, and answers the next 413"
                                                   # pass, 5 s; again: pass, 5 s
(specs) cd conformance && go test -count=1 ./...   # exit 0, 25 packages ok
```

`check-pins --online` was not run (the kernel tag is not made yet, as
expected); the gate's offline `check-pins` passed.

## Network state around each step

It did not change at any step:

```
### net before-gate 02:27:40Z
lo0 inet: 13
  501   0.0 01-04:27:29 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-gate 02:37:23Z
lo0 inet: 13
  501   0.3 01-04:37:12 /usr/sbin/mDNSResponder
real	0m0.031s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-ubuild 02:57:57Z
lo0 inet: 13
  501   2.4 01-04:57:46 /usr/sbin/mDNSResponder
real	0m0.068s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-cbuild 02:57:59Z
lo0 inet: 13
  501   0.7 01-04:57:48 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-run 03:30:52Z
lo0 inet: 13
  501   0.0 01-05:30:41 /usr/sbin/mDNSResponder
real	0m0.053s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-specs 03:31:14Z
lo0 inet: 13
  501   0.0 01-05:31:03 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
```
