# minimal-vm-vz: validate/macos-vz at buildwarden-relay e73e64a7bc5f

Session `macbook.attended-20261224T032222Z`, 2026-12-24, attended (Jeff away, nothing needed him). The
session runs in the Claude desktop app (Code tab) over Remote Control: not
Terminal, not SSH, not launchd. Mac, Apple M5 Max, macOS 27.2.1 (26B131),
`cargo 1.100.1`, `go1.26.5 darwin/arm64`. Worktrees detached and clean at the
pushed heads, unchanged through the run: buildwarden-relay
`e73e64a7bc5fbc903d663cf3e4549060b1409d43`, buildwarden-specs
`e72daec54c30cf9863b7ce40d95541b187ff5512`. Unprivileged, no install; under
`caffeinate -i -s`.

## Result: **pass**

The image is CI's `appliance-aarch64` of run **51496943485** (head
`e73e64a7bc5f`, completed, success); the Mac built none. The vzrun that
`conformance build` compiled is the pinned specs module's
`conformance/vzrun/main.swift`, byte for byte the one at specs `e72daec54c30`
(with the SIGTERM handling and `--memory-mib`); swiftc took it at once.

```
cd .scratch/buildwarden/buildwarden-relay/minimal-vm-vz
rm -rf target/appliance/aarch64
gh run download 51496943485 -R buildwarden/buildwarden-relay -n appliance-aarch64 -D target/appliance/aarch64   # exit 0: initramfs, manifest.json, vmlinuz
cargo xtask conformance build                      # exit 0
conformance: built bw-conformance-bootstrap-config
conformance: built bw-conformance-collector-inputs
conformance: built bw-conformance-collector-outputs
conformance: built bw-conformance-relay-claim
conformance: built bw-conformance-relay-guest-api
conformance: built bw-conformance-relay-release-forms
conformance: no target for this system runs the relay's binary, so none is built
conformance: built and signed target/conformance/bin/vzrun
codesign -d --entitlements - target/conformance/bin/vzrun   # exit 0
[Dict]
	[Key] com.apple.security.virtualization
	[Value]
		[Bool] true
cargo xtask appliance check                       # exit 0
appliance check: ok: the files are the ones manifest.json describes; its sha256 is c392959614e3b02bc53d15852d25f06fbf838f00eda239b65941c44a923d6141
appliance check: aarch64, by HVF
appliance check: ok: a DHCP lease, and `HTTP/1.1 404 Not Found` on the claim port
appliance check: ok: the relay exits 1 and the VM powers off
appliance check: ok: with no DHCP server the boot stops and the VM powers off
appliance check: ok: it sent all 10 DISCOVERs, once its late upstream link had a carrier
appliance check: ok: it sent no IPv6 on either link
appliance check: ok: with no claim token the boot stops and the VM powers off
cargo xtask appliance check-vz                    # exit 0
appliance check-vz: ok: the files are the ones manifest.json describes; its sha256 is c392959614e3b02bc53d15852d25f06fbf838f00eda239b65941c44a923d6141
appliance check-vz: ok: a DHCP lease from VZ's NAT: 192.168.64.55
appliance check-vz: ok: `HTTP/1.1 404 Not Found` on the claim port, 192.168.64.55:8301
target/debug/xtask conformance run -target relay-appliance-aarch64-vz       # exit 0, 133 s
bootstrap-config v0.2.0, conformance v0.3.0: 7 passed, 0 failed, 0 not applicable
collector-inputs v0.2.0, conformance v0.3.0: 11 passed, 0 failed, 0 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 8 passed, 0 failed, 0 not applicable
relay-claim v0.2.0, conformance v0.3.0: 50 passed, 0 failed, 8 not applicable
relay-guest-api v0.2.0, conformance v0.3.0: 69 passed, 0 failed, 4 not applicable
target/debug/xtask conformance run -target relay-appliance-aarch64-frames   # exit 0, 117 s
bootstrap-config v0.2.0, conformance v0.3.0: 7 passed, 0 failed, 0 not applicable
collector-inputs v0.2.0, conformance v0.3.0: 11 passed, 0 failed, 0 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 8 passed, 0 failed, 0 not applicable
relay-claim v0.2.0, conformance v0.3.0: 50 passed, 0 failed, 8 not applicable
relay-guest-api v0.2.0, conformance v0.3.0: 69 passed, 0 failed, 4 not applicable
pgrep -fl 'vzrun|com.apple.Virtualization.VirtualMachine'                     # exit 1: nothing left
```

The manifest sha256 check-vz printed is
`c392959614e3b02bc53d15852d25f06fbf838f00eda239b65941c44a923d6141`, the same as
`appliance check`'s. check-vz reported no Local Network refusal: its lease and
claim port both answered from this session. No prompt was answered.

On both targets relay-guest-api's not applicable cases are GUEST-4 to GUEST-7
and no others; relay-claim's are CLAIM-9 CLAIM-32 CLAIM-39 CLAIM-40 CLAIM-48 CLAIM-49 CLAIM-56 (8 cases).
No hang, time limit or panic.

## Network state

```
### net before 03:22:37Z
lo0 inet: 13
real	0m0.041s
HTTP/2 200 
utun: 6 bridge: 1
appliance check: ok: a DHCP lease, and `HTTP/1.1 404 Not Found` on the claim port
appliance check-vz: ok: `HTTP/1.1 404 Not Found` on the claim port, 192.168.64.55:8301
### net after 03:27:41Z
lo0 inet: 13
real	0m0.044s
HTTP/2 200 
utun: 6 bridge: 1
```
