# m3-relay-host-mode: validate/macos-vz at buildwarden-relay 36b92f2e3248

Session `macbook.attended-20261221T203102Z` (attended), worker
`host:macos-vz/macbook.attended-20261221T203102Z`, 2026-12-21. Mac, Apple
silicon (arm64), macOS 27.2.1. `cargo 1.100.1`, `go1.26.5 darwin/arm64`.

Worktrees, detached, clean, at the pushed heads (checked again before marking):

- `.scratch/buildwarden/buildwarden-relay/m3-relay-host-mode` at
  `origin/feat/m3-relay-host-mode` = `36b92f2e32480fcb37b267ba412f2e5e576f7a2d`
- `.scratch/buildwarden/buildwarden-specs/m3-relay-host-mode` at
  `origin/feat/m3-relay-host-mode` = `ff005cc47987826837b22695bedc5ed08df2afc9`
  (the relay's `conformance/` pins name `ff005cc`)

Provisioning, as the specs README asks: the 12 `lo0` aliases (192.0.2.9,
.53, .54, .55, .70, .71, .80, .201, 198.51.100.53, .77, 203.0.113.10, .99)
present, 13 `inet` on `lo0`, added at boot by `dev.buildwarden.lo0-aliases`.

## Result: **fail**

The design's macOS case ("Conformance, macOS": `cargo xtask conformance
build` and `run`, unprivileged, every case passes) fails: 1 passed, 142
failed, 8 not applicable across the five suites. Every failure has one
cause: the harness's upstream resolver cannot bind UDP port 53 on an alias
address as an unprivileged process.

```
the harness's upstream: upstream: the resolver on 192.0.2.53:53: listen udp 192.0.2.53:53: bind: permission denied    (116 cases)
the harness's upstream: upstream: the resolver on 203.0.113.10:53: listen udp 203.0.113.10:53: bind: permission denied (26 cases)
```

Source of the message: buildwarden-specs `conformance/upstream/resolver.go:152`.

### The cause, measured on this Mac

macOS lets an unprivileged process bind a port below 1024 only on the
wildcard address; a specific address, `127.0.0.1` included, needs root.
`python3 -I -c 's=socket.socket(AF_INET, SOCK_DGRAM); s.bind((a, p))'`
as `jeff`:

```
0.0.0.0:53 udp ok           0.0.0.0:80 udp ok           0.0.0.0:8053 udp ok
127.0.0.1:53 udp [Errno 13] 127.0.0.1:80 udp [Errno 13] 127.0.0.1:8053 udp ok
192.0.2.53:53 udp [Errno 13] 192.0.2.53:80 udp [Errno 13] 192.0.2.53:8053 udp ok
192.0.2.80:53 udp [Errno 13] 192.0.2.80:80 udp [Errno 13] 192.0.2.80:8053 udp ok
```

So the design's "unprivileged" darwin start cannot serve the suites' low
ports (53, and by the same rule 80 and 443) on the documentation aliases.
The relay itself is not implicated: it built, refused each malformed launch,
started in host mode and passed the one claim case that needs no upstream.

## Commands

```
cd .scratch/buildwarden/buildwarden-relay/m3-relay-host-mode
cargo xtask conformance build          # exit 0 (20:32:09Z to 20:32:20Z)
conformance: built bw-conformance-bootstrap-config
conformance: built bw-conformance-collector-inputs
conformance: built bw-conformance-collector-outputs
conformance: built bw-conformance-relay-claim
conformance: built bw-conformance-relay-guest-api
    Finished `release` profile [optimized] target(s) in 6.35s
conformance: staged /Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-relay/m3-relay-host-mode/target/conformance/relay
conformance: the relay refused each of 7 launches with exit 2, and a closed --fd with exit 1

target/debug/xtask conformance run     # exit 1 (20:32:20Z to 20:32:22Z), as jeff, no sudo
bootstrap-config v0.2.0, conformance v0.3.0, against conformance/targets/relay-host.toml: 0 passed, 7 failed, 0 not applicable
collector-inputs v0.2.0, conformance v0.3.0, against conformance/targets/relay-host.toml: 0 passed, 11 failed, 0 not applicable
collector-outputs v0.2.0, conformance v0.3.0, against conformance/targets/relay-host.toml: 0 passed, 8 failed, 0 not applicable
relay-claim v0.2.0, conformance v0.3.0, against conformance/targets/relay-host.toml: 1 passed, 47 failed, 7 not applicable
relay-guest-api v0.2.0, conformance v0.3.0, against conformance/targets/relay-host.toml: 0 passed, 69 failed, 1 not applicable
xtask: suites failed: bootstrap-config against relay-host, collector-inputs against relay-host, collector-outputs against relay-host, relay-claim against relay-host, relay-guest-api against relay-host
```

The one pass:

```
pass	relay-claim v0.2.0	conformance v0.3.0	an authorized claim over the tunnel is answered 200 with an identity	CLAIM-2 CLAIM-8 CLAIM-13 CLAIM-33
```

### The repository's gate: not run to the end here

```
cargo xtask gate                       # exit 1, at lint-fixtures
xtask: gate step lint-fixtures failed: the Hermit channel nightly-2026-02-01 has no clippy: run `rustup component add clippy --toolchain nightly-2026-02-01`
```

A missing rustup component on this Mac, not a finding on the branch: the
steps before it (check-pins, fmt, clippy, lint-sources) passed. CI runs the
gate on macOS. Not installed here (the session reconfigures nothing).

## Network state around each step

Read with `ifconfig lo0`, `ps` (mDNSResponder), `time dscacheutil -q host -a
name github.com`, `curl -I https://github.com`, `netstat -rn -f inet`. It did
not change at any step:

```
### net before-gate 20:32:00Z
lo0 inet: 13
83991   0.0       18:45 /usr/sbin/mDNSResponder
real	0m0.005s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
### net after-gate 20:32:09Z
lo0 inet: 13
83991   0.0       18:54 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
### net after-build 20:32:20Z
lo0 inet: 13
83991   0.0       19:05 /usr/sbin/mDNSResponder
real	0m0.005s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
fail	relay-guest-api v0.2.0	conformance v0.3.0	a connection is kept after an HTTP/1.1 request, and after an HTTP/1.0 request that says keep-alive	GUEST-47
### net after-run 20:32:22Z
lo0 inet: 13
83991   0.0       19:07 /usr/sbin/mDNSResponder
real	0m0.005s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
```
