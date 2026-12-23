# relay-minimal-vm: validate/macos-qemu at buildwarden-relay b74f39d95d09

Session `macbook.attended-20261223T195600Z` (attended; Jeff away, nothing needed him), 2026-12-23. Mac,
Apple M5 Max, macOS 27.2.1, QEMU 11.2.0, `cargo 1.100.1`, `go1.26.5
darwin/arm64`. Worktrees detached and clean at the pushed heads, unchanged
through the run: buildwarden-relay `b74f39d95d0952ce948f404ca2c371d715f3b819`,
buildwarden-specs `735fdd6244f048290826aa66ba309bea3e7fbc74`. Unprivileged,
no squashfs, no install; run under `caffeinate -i -s` so the Mac stayed awake.

## Result: **pass**

The image was not built on the Mac: it is CI's artifact `appliance-aarch64`
of run 51418844614 (head `b74f39d95d09`, conclusion success).

```
cd .scratch/buildwarden/buildwarden-relay/relay-minimal-vm
rm -rf target/appliance/aarch64
gh run download 51418844614 -R buildwarden/buildwarden-relay -n appliance-aarch64 -D target/appliance/aarch64   # exit 0: initramfs, manifest.json, vmlinuz
cargo xtask appliance check                        # exit 0
appliance check: ok: the files are the ones manifest.json describes; its sha256 is 2de3bd62f42a015ed76df6a0d809e54e267bcba9bc4547adf6e2f4c84fb21fdd
appliance check: aarch64, by HVF
appliance check: ok: a DHCP lease, and `HTTP/1.1 404 Not Found` on the claim port
appliance check: ok: the relay exits 1 and the VM powers off
appliance check: ok: with no DHCP server the boot stops and the VM powers off
appliance check: ok: it sent no IPv6 on either link
appliance check: ok: with no claim token the boot stops and the VM powers off
cargo xtask conformance build                     # exit 0
target/debug/xtask conformance run -target relay-appliance-aarch64-frames   # exit 0, 121 s
bootstrap-config v0.2.0, conformance v0.3.0: 7 passed, 0 failed, 0 not applicable
collector-inputs v0.2.0, conformance v0.3.0: 11 passed, 0 failed, 0 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 8 passed, 0 failed, 0 not applicable
relay-claim v0.2.0, conformance v0.3.0: 48 passed, 0 failed, 7 not applicable
relay-guest-api v0.2.0, conformance v0.3.0: 64 passed, 0 failed, 6 not applicable
```

The manifest sha256 is the expected
`2de3bd62f42a015ed76df6a0d809e54e267bcba9bc4547adf6e2f4c84fb21fdd`. Five
suites, 0 failed. Not applicable in relay-guest-api: GUEST-4 to GUEST-7 as the
design expects, and GUEST-2 and GUEST-46, which are for a kernel interface and
host mode (n/a on every vm target). No hang, time limit or panic.

## Network state around each step

```
### net before 19:56:32Z
lo0 inet: 13
  501   0.0 01-21:56:21 /usr/sbin/mDNSResponder
real	0m0.005s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
default            link#27            UCSIg           bridge100      !
utun: 6 bridge: 2
### net after-check 19:56:56Z
lo0 inet: 13
  501   0.0 01-21:56:45 /usr/sbin/mDNSResponder
real	0m0.005s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
default            link#27            UCSIg           bridge100      !
utun: 6 bridge: 2
### net after-run 19:59:08Z
lo0 inet: 13
  501   0.0 01-21:58:57 /usr/sbin/mDNSResponder
real	0m0.048s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
default            link#27            UCSIg           bridge100      !
utun: 6 bridge: 2
```
