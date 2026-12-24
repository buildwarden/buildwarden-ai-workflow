# relay-linux-only: validate/macos-qemu at buildwarden-relay 9b50aca4c746

Session `macbook.attended-20261224T005554Z` (attended; Jeff away, nothing needed him), 2026-12-24. Mac,
Apple M5 Max, macOS 27.2.1, QEMU 11.2.0, `cargo 1.100.1`. A new worktree,
detached and clean (no `target/`), at the pushed head
`9b50aca4c74665471aa153ff484ee0a307be29b9`, unchanged through the run.
Unprivileged, no install, no image and no Mac relay built first; under
`caffeinate -i -s`.

## Result: **pass**

Every case of the design's macos-qemu section, each on its first run:

```
cd .scratch/buildwarden/buildwarden-relay/relay-linux-only
gh run download 51475498794 -R buildwarden/buildwarden-relay -n appliance-aarch64 -D target/appliance/aarch64
    # run 51475498794: workflow ci at 9b50aca4, success; exit 0: initramfs, manifest.json, vmlinuz

cargo xtask appliance check                         # exit 0, 27 s
appliance check: ok: the files are the ones manifest.json describes; its sha256 is c18b0c0c8e9f1ae43b42ba3daf60d60150e0216240a66431afde90b50720dc9f
appliance check: aarch64, by HVF
appliance check: ok: a DHCP lease, and `HTTP/1.1 404 Not Found` on the claim port
appliance check: ok: the relay exits 1 and the VM powers off
appliance check: ok: with no DHCP server the boot stops and the VM powers off
appliance check: ok: it sent all 10 DISCOVERs, once its late upstream link had a carrier
appliance check: ok: it sent no IPv6 on either link
appliance check: ok: with no claim token the boot stops and the VM powers off

cargo xtask conformance build                       # exit 0, 1 s
conformance: built bw-conformance-bootstrap-config
conformance: built bw-conformance-collector-inputs
conformance: built bw-conformance-collector-outputs
conformance: built bw-conformance-relay-claim
conformance: built bw-conformance-relay-guest-api
conformance: built bw-conformance-relay-release-forms
conformance: no target for this system runs the relay's binary, so none is built
ls target/conformance/relay                         # No such file or directory

target/debug/xtask conformance run -target relay-appliance-aarch64-frames   # exit 0, 116 s
bootstrap-config v0.2.0, conformance v0.3.0: 7 passed, 0 failed, 0 not applicable
collector-inputs v0.2.0, conformance v0.3.0: 11 passed, 0 failed, 0 not applicable
collector-outputs v0.2.0, conformance v0.3.0: 8 passed, 0 failed, 0 not applicable
relay-claim v0.2.0, conformance v0.3.0: 48 passed, 0 failed, 7 not applicable
relay-guest-api v0.2.0, conformance v0.3.0: 65 passed, 0 failed, 5 not applicable

target/debug/xtask conformance run                  # exit 1
xtask: no target in conformance/targets/ that needs no image declares os darwin, so no suite ran; a target of an image runs when named with -target

cargo test --locked -p xtask -p relay-native        # exit 0, 5 s
test result: ok. 13 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
test result: ok. 81 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.27s
test result: ok. 2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.04s

cargo build --locked -p relay-native                # exit 0
WARDEN_CLAIM_TOKEN=tok target/debug/relay --mode=vm --claim-addr=127.0.0.1:8301 --build-if=eth0   # exit 1
relay: runs on Linux only
target/debug/relay                                  # exit 2
relay: --mode is missing: give --mode=container, --mode=host or --mode=vm
relay: --claim-addr is missing: give --claim-addr=<address>:<port>
relay: WARDEN_CLAIM_TOKEN is not set: the launcher gives the claim token in it
usage: relay --mode=container --claim-addr=<address>:<port> --build-if=<name>
       relay --mode=host --claim-addr=<address>:<port> --fd=<n>
       relay --mode=vm --claim-addr=<address>:<port> --build-if=<name>
       with the claim token in WARDEN_CLAIM_TOKEN
```
The image's not-applicable cases are relay-minimal-vm's last round's and no
others: relay-claim's 7 (CLAIM-9, CLAIM-32 twice, CLAIM-39 three times,
CLAIM-40), and relay-guest-api's GUEST-4, GUEST-5, GUEST-6, GUEST-7 and
GUEST-46. No hang, time limit or panic. The relay's usage is Linux's, with no
Mac block and no `--mode` refusal of the Mac's.

One launch of mine is not in the case: I first gave the token as
`--token-file=`, which the relay rejects as an unknown argument (exit 2); the
case's launch passes it in `WARDEN_CLAIM_TOKEN`, as above. That was my error,
not the relay's.
