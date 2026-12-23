# relay-minimal-vm: validate/macos-qemu at buildwarden-relay 2dc0bf8c4c01

Session `macbook.attended-20261223T222121Z` (attended; Jeff away, nothing needed him), 2026-12-23. Mac,
Apple M5 Max, macOS 27.2.1, QEMU 11.2.0, `cargo 1.100.1`, `go1.26.5
darwin/arm64`. Worktrees detached and clean at the pushed heads, unchanged
through the run: buildwarden-relay `2dc0bf8c4c01b37396c9f38bf1e682799d02cd99`,
buildwarden-specs `7e9a9d3533e81af9b7c1c163785aa2e55d4a550d`. Unprivileged,
no install, no image build on the Mac; under `caffeinate -i -s`.

## Result: **pass**

The image is CI's artifact `appliance-aarch64` of run 51442191912 (head
`2dc0bf8c4c01`).

```
cd .scratch/buildwarden/buildwarden-relay/relay-minimal-vm
rm -rf target/appliance/aarch64
gh run download 51442191912 -R buildwarden/buildwarden-relay -n appliance-aarch64 -D target/appliance/aarch64   # exit 0: initramfs, manifest.json, vmlinuz
cargo xtask appliance check                        # exit 0
appliance check: ok: the files are the ones manifest.json describes; its sha256 is 290389ec414d6972597ee3c97e91ecd182d3854097af3f904263a7194539ebc0
appliance check: aarch64, by HVF
appliance check: ok: a DHCP lease, and `HTTP/1.1 404 Not Found` on the claim port
appliance check: ok: the relay exits 1 and the VM powers off
appliance check: ok: with no DHCP server the boot stops and the VM powers off
appliance check: ok: it sent all 10 DISCOVERs, once its late upstream link had a carrier
appliance check: ok: it sent no IPv6 on either link
appliance check: ok: with no claim token the boot stops and the VM powers off
cargo xtask conformance build                     # exit 0
target/debug/xtask conformance run -target relay-appliance-aarch64-frames   # exit 0, 123 s, once
bootstrap-config v0.2.0, conformance v0.3.0: 7 passed, 0 failed, 0 not applicable
collector-inputs v0.2.0, conformance v0.3.0: 11 passed, 0 failed, 0 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 8 passed, 0 failed, 0 not applicable
relay-claim v0.2.0, conformance v0.3.0: 48 passed, 0 failed, 7 not applicable
relay-guest-api v0.2.0, conformance v0.3.0: 65 passed, 0 failed, 5 not applicable
```

The manifest sha256 is the expected
`290389ec414d6972597ee3c97e91ecd182d3854097af3f904263a7194539ebc0`. Five
suites, 0 failed, in one run with no retry. relay-guest-api's not applicable
cases are GUEST-4, GUEST-5, GUEST-6, GUEST-7 and GUEST-46; GUEST-2 ran and
passed:

```
pass  on a kernel interface, the relay serves DNS on UDP and TCP port 53, the proxy on 80, interception on 443 and the control plane on 8300  GUEST-2
```

No hang, time limit or panic.

## Network state around each step

```
### net before 22:21:34Z
lo0 inet: 13
  501   0.1 02-00:21:23 /usr/sbin/mDNSResponder
real	0m0.019s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
appliance check: ok: a DHCP lease, and `HTTP/1.1 404 Not Found` on the claim port
### net after-run 22:24:16Z
lo0 inet: 13
  501   0.0 02-00:24:05 /usr/sbin/mDNSResponder
real	0m0.051s
HTTP/2 200 
default            10.0.0.1           UGScg                 en0       
utun: 6 bridge: 1
```
