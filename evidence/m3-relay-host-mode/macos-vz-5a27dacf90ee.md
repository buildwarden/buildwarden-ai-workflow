# m3-relay-host-mode: validate/macos-vz at buildwarden-relay 5a27dacf90ee

Session `macbook.attended-20261221T213510Z` (attended), 2026-12-21, after
this machine's own build (relay `5a27dac`, specs `c7eeae3`) for the fail at
`aaeb80156a3d` (`macos-vz-aaeb80156a3d.md`). Mac, Apple silicon, macOS
27.2.1, `cargo 1.100.1`, `go1.26.5 darwin/arm64`. Worktrees detached and
clean at the pushed heads: buildwarden-relay
`5a27dacf90ee`, buildwarden-specs `c7eeae376401` (the relay's pins name
it). Provisioning: launchd `com.buildwarden.conformance` (12 lo0 aliases and
the pf anchor `com.apple/buildwarden-conformance`); 13 `inet` on lo0.

## Result: **pass**

Every case of the design's macOS case ran, unprivileged, and passed: 143
passed, 0 failed, 8 not applicable. The gate passes, and so does the darwin
start's own `go test`.

```
cd .scratch/buildwarden/buildwarden-relay/m3-relay-host-mode
cargo xtask gate                       # exit 0, "every step passed"
cargo xtask conformance build          # exit 0
conformance: staged target/conformance/relay
conformance: the relay refused each of 7 launches with exit 2, and a closed --fd with exit 1
target/debug/xtask conformance run     # exit 0, as jeff, no sudo (21:55:30Z to 21:57:15Z)
bootstrap-config v0.2.0, conformance v0.3.0: 7 passed, 0 failed, 0 not applicable
collector-inputs v0.2.0, conformance v0.3.0: 11 passed, 0 failed, 0 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 8 passed, 0 failed, 0 not applicable
relay-claim v0.2.0, conformance v0.3.0: 48 passed, 0 failed, 7 not applicable
relay-guest-api v0.2.0, conformance v0.3.0: 69 passed, 0 failed, 1 not applicable
(specs) cd conformance && go test -count=1 ./launch/...   # exit 0
ok  	github.com/buildwarden/buildwarden-specs/conformance/launch	8.589s
```

The two causes of the fail at `aaeb80156a3d` are gone: no `Socket is already
connected` in any relay's output (`grep -c` 0), and no body read times out.

## Network state around each step

It did not change at any step:

```
### net before-gate 21:55:22Z
lo0 inet: 13
83991   0.1    01:42:07 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
### net after-gate 21:55:28Z
lo0 inet: 13
83991   1.2    01:42:13 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
### net after-build 21:55:30Z
lo0 inet: 13
83991   0.0    01:42:15 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
### net after-run 21:57:15Z
lo0 inet: 13
83991   0.0    01:44:00 /usr/sbin/mDNSResponder
real	0m0.047s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
### net after-specs 21:57:24Z
lo0 inet: 13
83991   0.0    01:44:09 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
```
