# m3-relay-unikernel: validate/macos-qemu at buildwarden-relay 692977bb1f09

Session `macbook.attended-20261222T190934Z` (attended), 2026-12-22. Mac, Apple
silicon, macOS 27.2.1, QEMU 11.2.0 (Homebrew), `cargo 1.100.1`, `go1.26.5
darwin/arm64`. Worktrees detached and clean at the pushed heads:
buildwarden-relay `692977bb1f0915c32ebbaacccabc15c5cc2889b5`,
buildwarden-specs `ba5e6cda2ce0dec1d14fe47bdeea3c28504be187`. Both unchanged
during the run. Unprivileged throughout; no sudo was needed.

## Result: **fail**

The design's macos-qemu case: `unikernel build`, then every suite on
`relay-unikernel-aarch64`, under HVF, unprivileged. The build works and the
unikernel boots and serves; 51 cases pass, 91 fail, 9 n/a. **Every failure
is the same harness error**, and each failing case tried alone passes:

```
the harness's upstream: upstream: an origin on 192.0.2.80:80: bind tcp 192.0.2.80:80: port is in use     (75 cases)
the harness's upstream: upstream: an origin on 203.0.113.10:80: bind tcp 203.0.113.10:80: port is in use  (16 cases)
```

(buildwarden-specs `conformance/upstream/origin.go:142`.) In each suite the
cases pass until the first case that has the relay connect to an origin of
the upstream, and from the next case on every origin bind on that address
fails. Reproduced with two cases of collector-inputs:

```
bw-conformance-collector-inputs run -target conformance/targets/relay-unikernel-aarch64.toml \
  -case "a relay sends every input and signal under the path of a base URL, with its trailing / removed" \
  -case "a relay whose claim has no collector token sends no Authorization header on the inputs and signals"
pass  ... under the path of a base URL ...   (COLLIN-4: the relay itself requests collector.example, an origin of the upstream)
fail  ... no collector token ...             (bind tcp 203.0.113.10:80: port is in use)
# the second case alone: pass
```

The likely cause, from the code but not tested: on darwin, every instance's
upstream lives on one harness stack (`conformance/launch/guests.go`,
`hostGuests`), where on Linux each has its own namespace. Its listeners come
from `gonet.ListenTCP` (`conformance/netstack/netstack.go:255`), which sets
no address reuse, so a closed origin's connections in TIME_WAIT keep the
next case's origin from binding the same address and port. The relay is
not implicated: every case that ran got as far as its own checks.

## GUEST-38, the large upload, timed (asked by the M3 thread)

Run alone, so that its origin could bind:

```
bw-conformance-relay-guest-api run -target conformance/targets/relay-unikernel-aarch64.toml \
  -case "the relay forwards at most 256 MiB of output, cuts short the request that crosses it, and answers the next 413"
pass  ...  GUEST-38      # exit 0, 74 s wall clock (HVF, one vCPU, 512 MiB)
```

## Commands

```
cd .scratch/buildwarden/buildwarden-relay/m3-relay-unikernel
cargo xtask gate                                   # exit 0, "every step passed"
cargo xtask unikernel build -arch aarch64          # exit 0
unikernel: hermit-loader at 47c70ab7c247dd72d38b3c9a2d3c4a1405be69ed
unikernel: hermit-kernel at ab3cfd1142ec9b36b8ae7155148c95d3223aefd3
unikernel: target/unikernel/aarch64/loader
unikernel: target/unikernel/aarch64/relay
cargo xtask conformance build                     # exit 0
target/debug/xtask conformance run -target relay-unikernel-aarch64   # exit 1, as jeff (19:12:08Z to 19:12:58Z)
bootstrap-config v0.2.0, conformance v0.3.0: 7 passed, 0 failed, 0 not applicable
collector-inputs v0.2.0, conformance v0.3.0: 2 passed, 9 failed, 0 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 1 passed, 7 failed, 0 not applicable
relay-claim v0.2.0, conformance v0.3.0: 20 passed, 28 failed, 7 not applicable
relay-guest-api v0.2.0, conformance v0.3.0: 21 passed, 47 failed, 2 not applicable
xtask: suites failed: collector-inputs against relay-unikernel-aarch64, collector-outputs against relay-unikernel-aarch64, relay-claim against relay-unikernel-aarch64, relay-guest-api against relay-unikernel-aarch64
(specs) cd conformance && go test -count=1 ./...   # exit 0, 25 packages ok
```

`check-pins --online` was not run: the gate runs `check-pins` offline, which
passed. The kernel tag `v0.13.2-bw.3` is not made yet, as expected.

## Network state around each step

It did not change at any step:

```
### net before-gate 19:09:56Z
lo0 inet: 13
  501   0.5 21:09:45 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-gate 19:11:05Z
lo0 inet: 13
  501   0.0 21:10:54 /usr/sbin/mDNSResponder
real	0m0.254s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-ubuild 19:11:57Z
lo0 inet: 13
  501   0.0 21:11:46 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-cbuild 19:12:07Z
lo0 inet: 13
  501   0.0 21:11:56 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-run 19:12:58Z
lo0 inet: 13
  501   0.0 21:12:47 /usr/sbin/mDNSResponder
real	0m0.037s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
### net after-specs 19:13:11Z
lo0 inet: 13
  501   0.0 21:13:00 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
```
