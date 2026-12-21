# m3-relay-host-mode: validate/macos-vz at buildwarden-relay aaeb80156a3d

Session `macbook.attended-20261221T213510Z` (attended), 2026-12-21. Mac,
Apple silicon, macOS 27.2.1, `cargo 1.100.1`, `go1.26.5 darwin/arm64`.
Worktrees detached and clean at the pushed heads, checked again before
marking: buildwarden-relay `aaeb80156a3d`, buildwarden-specs
`f0fa619ec99c`. Provisioning: launchd `com.buildwarden.conformance` (the 12
lo0 aliases and the `pf` anchor `com.apple/buildwarden-conformance`); 13
`inet` on lo0. The redirects were checked as `jeff`: a TCP connect to
192.0.2.80:80 and 203.0.113.10:80 reaches a listener on :10080, and a UDP
datagram to 192.0.2.53:53 reaches :10053.

## Result: **fail**

The low-port failure of `36b92f2e3248` is gone (101 cases now pass), but the
design's macOS case (every case passes) does not hold: 101 passed, 42
failed, 8 not applicable.

| Suite | Passed | Failed | n/a |
|---|---|---|---|
| bootstrap-config | 7 | 0 | 0 |
| collector-inputs | 10 | 1 | 0 |
| collector-outputs | 3 | 5 | 0 |
| relay-claim | 33 | 15 | 7 |
| relay-guest-api | 48 | 21 | 1 |

### Cause 1 (a relay defect, macOS only): the resolver's UDP send fails with EISCONN

Every DNS case, and every case whose upstream is a name, fails: the relay
answers the build SERVFAIL and the harness's resolvers receive no query. The
relay logs, for each resolver of the claim:

```
WARN resolver 192.0.2.53: Socket is already connected (os error 56)
```

`crates/relay-native/src/unix/net.rs`: `UdpDialer::open` binds and
`connect`s the socket to its peer, then `Udp::send` calls `send_to(bytes,
to)`. BSD, macOS included, refuses `sendto` with an address on a connected
UDP socket (EISCONN); Linux accepts it, which is why linux-kvm passes. It
takes with it the cases whose collector is a name (`collector.example does
not resolve`).

### Cause 2 (not yet explained): a body from the relay to the build stalls

Some cases with no name lookup also fail: the build reads a 200's headers,
then its body read times out after 10 s on the frames link, and the harness
stops the relay (the relay's following `broken pipe` on the tunnel is the
teardown). For example:

```
the build's GET /build-script HTTP/1.1 on port 80: reading the body of a 200: read tcp 10.100.0.2:37768->10.100.0.1:80: i/o timeout
the build's GET /bootstrap HTTP/1.1 on port 80: reading the body of a 200: read tcp 10.100.0.2:17346->10.100.0.1:80: i/o timeout
the build's POST /v1/output HTTP/1.1 on port 8300: read tcp 10.100.0.2:53162->10.100.0.1:8300: i/o timeout
```

A guess, not tested: frames lost on the `AF_UNIX` `SOCK_DGRAM` pair, whose
macOS defaults (`net.local.dgram.maxdgram` 2048, small send buffers) differ
from Linux's. Fixing cause 1 first will show which failures remain.

### Every failed case

```
collector-inputs v0.2.0	a relay sends every input and signal under the path of a base URL, with its trailing / removed	COLLIN-4
collector-outputs v0.2.0	a relay sends each output with its method, at a clean and percent-encoded path, with the token	COLLOUT-9 COLLOUT-12 COLLOUT-22
collector-outputs v0.2.0	a relay sends every request under the path of a base URL, with its trailing / removed	COLLOUT-4
collector-outputs v0.2.0	a relay whose claim has no collector token sends no Authorization header	COLLOUT-9
collector-outputs v0.2.0	a relay opens the ledger request before any output of the build, sends one, and has it and every output answered before the completion	COLLOUT-26 COLLOUT-29
collector-outputs v0.2.0	a relay sends each capture with no length, declaring Warden-Hash, the BLAKE2b-256 of its body	COLLOUT-18
relay-claim v0.2.0	with upstream_dns the relay asks exactly the listed resolvers, the first first	CLAIM-31
relay-claim v0.2.0	after its 200 the relay accepts no tunnel and no claim on a connection it was reading	CLAIM-15 CLAIM-46
relay-claim v0.2.0	the ledger's records verify under the reply's ledger_public_key	CLAIM-33
relay-claim v0.2.0	a claim with capture_mode absent captures nothing	CLAIM-25
relay-claim v0.2.0	a claim with capture_mode "" captures nothing	CLAIM-25
relay-claim v0.2.0	a claim with capture_mode "none" captures nothing	CLAIM-25
relay-claim v0.2.0	a claim with capture_mode "headers" captures the build's exchange	CLAIM-25
relay-claim v0.2.0	a claim with capture_mode "bodies" captures the build's exchange	CLAIM-25
relay-claim v0.2.0	a claim with capture_mode "all" captures the build's exchange	CLAIM-25
relay-claim v0.2.0	upstream TLS with the origins' CA in the claim's upstream_ca_certs trusts the origin	CLAIM-26
relay-claim v0.2.0	upstream TLS with null in the claim's upstream_ca_certs opens no upstream TLS connection	CLAIM-26
relay-claim v0.2.0	with upstream_dns the relay asks the next listed resolver when the first does not answer	CLAIM-31
relay-claim v0.2.0	with upstream_dns whose one resolver does not answer the relay asks no other	CLAIM-31
relay-claim v0.2.0	a collector_url http://collector.example/ is a base URL the relay requests itself, with no tunnel open	CLAIM-23 CLAIM-22 CLAIM-31
relay-claim v0.2.0	a collector_url http://collector.tunnel/ is a base URL the relay requests itself, with a tunnel open	CLAIM-23 CLAIM-22 CLAIM-31
relay-guest-api v0.2.0	a query for another name goes to the first resolver in the list, and its answer, whatever it is, is the reply	GUEST-15
relay-guest-api v0.2.0	a query the first resolver refuses goes to the next in the list	GUEST-15
relay-guest-api v0.2.0	a query the first resolver has not answered in 5 s goes to the next in the list	GUEST-15
relay-guest-api v0.2.0	a request is routed by its target host, without a port, and the reserved hosts' paths are percent-decoded	GUEST-17
relay-guest-api v0.2.0	the build's activity, a proxied request or /heartbeat, has the relay send heartbeats while it is less than 4 s old, and none before it or at 5 s	GUEST-20
relay-guest-api v0.2.0	/build-script serves the collector's build script byte for byte, and records it	GUEST-25 GUEST-49
relay-guest-api v0.2.0	/bootstrap serves the collector's bootstrap config byte for byte, and records it	GUEST-26 GUEST-49
relay-guest-api v0.2.0	a POST to any other path of artifacts stores its body as the artifact it names, recorded, and an empty name is unnamed	GUEST-27 GUEST-49
relay-guest-api v0.2.0	cwd serves a context file byte for byte, recorded, and a listing unchanged, not recorded; a missing path is 404	GUEST-34 GUEST-49
relay-guest-api v0.2.0	POST /v1/output forwards the body to the collector as one /v1/output and is answered 200, not recorded	GUEST-38
relay-guest-api v0.2.0	the relay forwards at most 256 MiB of output, cuts short the request that crosses it, and answers the next 413	GUEST-38
relay-guest-api v0.2.0	on port 80 a request for another host, in origin or absolute form, over HTTP/1.1 or HTTP/1.0, is proxied to it over HTTP	GUEST-41
relay-guest-api v0.2.0	on port 443 the relay presents a leaf for the name sent, signed by its CA and naming its CRL, and serves the requests inside	GUEST-42
relay-guest-api v0.2.0	a request inside TLS is proxied to the name sent, over HTTPS on port 443, with its Host unchanged	GUEST-43
relay-guest-api v0.2.0	the relay's upstream TLS negotiates X25519MLKEM768 with an origin that supports it	GUEST-43
relay-guest-api v0.2.0	with upstream_ca_certs null a request inside TLS is answered 502 and recorded, no TLS reaches the origin, and HTTP is proxied	GUEST-43 GUEST-46 GUEST-49
relay-guest-api v0.2.0	the build receives the upstream's status, fields and body unchanged, and no encoding it did not ask for	GUEST-44
relay-guest-api v0.2.0	an upstream's name is resolved through the listed resolvers in order, the next after 5 s, and an address used as it is	GUEST-45
relay-guest-api v0.2.0	a connection is kept after an HTTP/1.1 request, and after an HTTP/1.0 request that says keep-alive	GUEST-47
relay-guest-api v0.2.0	the ledger states the hash of every body the build received and sent, for each exchange the relay recorded	GUEST-49
relay-guest-api v0.2.0	once the build has completed, the relay records nothing more and sends its collector no more of the ledger	GUEST-55
```

## Commands

```
cargo xtask gate                       # exit 0, "every step passed"
cargo xtask conformance build          # exit 0; the relay refused each of 7 launches with exit 2, and a closed --fd with exit 1
target/debug/xtask conformance run     # exit 1, as jeff, no sudo (21:35:29Z to 21:38:55Z)
(specs) cd conformance && go test -count=1 ./launch/...   # exit 0, ok 11.082s
```

## Network state around each step

It did not change at any step:

```
### net before-gate 21:35:18Z
lo0 inet: 13
83991   0.1    01:22:03 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
### net after-gate 21:35:25Z
lo0 inet: 13
83991   0.0    01:22:10 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
### net after-build 21:35:29Z
lo0 inet: 13
83991   0.0    01:22:14 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
### net after-run 21:38:55Z
lo0 inet: 13
83991   0.0    01:25:40 /usr/sbin/mDNSResponder
real	0m0.086s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
### net after-specs 21:39:07Z
lo0 inet: 13
83991   0.0    01:25:52 /usr/sbin/mDNSResponder
real	0m0.004s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 8 bridge: 1
```
