# m3-relay-unikernel: validate/macos-qemu at buildwarden-relay 9859c3d29325

Session `macbook.attended-20261222T234431Z` (attended), 2026-12-22, after the harness fix for the fail at
`692977bb1f09` (`macos-qemu-692977bb1f09.md`). Mac, Apple silicon, macOS
27.2.1, QEMU 11.2.0, `cargo 1.100.1`, `go1.26.5 darwin/arm64`. Worktrees
detached and clean at the pushed heads, unchanged through the run:
buildwarden-relay `9859c3d293257b1a65f5bdaf5372061f3b6512fd`,
buildwarden-specs `6bffa3e02f691bb27ff908724f25a4cb5d9168de`. The build
fetched hermit-kernel at `de2e4e5291d94b5956bb60d4bac7d5698ca801bb`.
Unprivileged throughout.

## Result: **pass**

A fresh `unikernel build` and `conformance build` (`target/unikernel` and
`target/conformance` removed first), then every suite on
`relay-unikernel-aarch64` under HVF: 142 passed, 0 failed, 9 not
applicable. No hang, no case past its limit, and no late timer: the whole
run took 2 min 15 s, and the timing cases (GUEST-20's heartbeats, the 5 s
resolver fallbacks of GUEST-15 and GUEST-45, CLAIM-31) passed.

**GUEST-38**, the 256 MiB upload, run alone twice: **5 s** each (74 s at
`692977bb1f09`, before the kernel's timer change).

```
cd .scratch/buildwarden/buildwarden-relay/m3-relay-unikernel
cargo xtask gate                                   # exit 0, "every step passed"
cargo xtask unikernel build -arch aarch64          # exit 0
unikernel: hermit-loader at 47c70ab7c247dd72d38b3c9a2d3c4a1405be69ed
unikernel: hermit-kernel at de2e4e5291d94b5956bb60d4bac7d5698ca801bb
cargo xtask conformance build                     # exit 0
target/debug/xtask conformance run -target relay-unikernel-aarch64   # exit 0 (23:45:46Z to 23:48:01Z)
23:45:47 bootstrap-config v0.2.0, conformance v0.3.0: 7 passed, 0 failed, 0 not applicable
23:46:16 collector-inputs v0.2.0, conformance v0.3.0: 11 passed, 0 failed, 0 not applicable
23:46:17 collector-outputs v0.2.0, conformance v0.3.0: 8 passed, 0 failed, 0 not applicable
23:46:32 relay-claim v0.2.0, conformance v0.3.0: 48 passed, 0 failed, 7 not applicable
23:48:01 relay-guest-api v0.2.0, conformance v0.3.0: 68 passed, 0 failed, 2 not applicable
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
### net before-gate 23:44:50Z
lo0 inet: 13
  501   0.0 01-01:44:39 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-gate 23:44:57Z
lo0 inet: 13
  501   0.0 01-01:44:46 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-ubuild 23:45:42Z
lo0 inet: 13
  501   0.5 01-01:45:31 /usr/sbin/mDNSResponder
real	0m0.033s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-cbuild 23:45:46Z
lo0 inet: 13
  501   0.0 01-01:45:35 /usr/sbin/mDNSResponder
real	0m0.005s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-run 23:48:01Z
lo0 inet: 13
  501   0.0 01-01:47:50 /usr/sbin/mDNSResponder
real	0m0.043s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-specs 23:48:14Z
lo0 inet: 13
  501   0.0 01-01:48:03 /usr/sbin/mDNSResponder
real	0m0.016s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
```
