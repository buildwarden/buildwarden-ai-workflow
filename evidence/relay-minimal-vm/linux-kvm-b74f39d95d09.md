# relay-minimal-vm: validate/linux-kvm at buildwarden-relay b74f39d95d09

## Session

Attended, as `linux-amd64-tester1.attended-20261223T195603Z`, 2026-12-23, 19:56 to 20:30 UTC, on linux-amd64-tester1 (DigitalOcean droplet,
Intel Cascade Lake, 2 vCPUs, Linux 6.8.0-155-generic, /dev/kvm, qemu 8.2.2). Worktrees detached and
clean at the pushed heads:

- buildwarden/buildwarden-relay `feat/relay-minimal-vm` at `b74f39d95d0952ce948f404ca2c371d715f3b819` (PR 17)
- buildwarden/buildwarden-specs `feat/relay-minimal-vm` at `735fdd6244f048290826aa66ba309bea3e7fbc74` (PR 22)

`target/appliance` removed first. Root (sudo, Jeff's standing allowance for BuildWarden work on this
machine): `appliance check-firewall` and `conformance run`. Logs: `.scratch/session-relay-minimal-vm/logs/`.

## Result: pass

| Command | Exit | Result |
|---|---|---|
| `cargo xtask appliance build -arch x86_64` | 0 | linux-virt 7.3.7-1-virt, 13,505,024 bytes; initramfs of 17 files, 3,624,226 bytes |
| `cargo xtask appliance build -arch aarch64` | 0 | linux-virt 7.3.7-1-virt, 38,141,952 bytes; initramfs of 17 files, 3,411,045 bytes |
| `cargo xtask appliance check` (own build) | 1, then 0, 0, 0 | manifest sha256 `cfc9004268b1a6cf6da2e47739cae222c313f6cebafd7284792c3d4d4384250c` each time, after a rebuild too; see below |
| `sudo ... cargo xtask appliance check-firewall` | 0 | every probe as the design gives it |
| `gh run download 51418844614 -R buildwarden/buildwarden-relay -n appliance-x86_64 -D target/appliance/x86_64` | 0 | vmlinuz 13,505,024, initramfs 3,624,234, manifest.json 4,309 bytes |
| `cargo xtask appliance check` (CI's image), 4 times | 0, 0, 0, 0 | manifest sha256 `4b9bf8edf9f5f8d8ecf129fe9f15caafac3f0492838723b464140c4c9657a961`, as expected |
| `cargo xtask conformance build` | 1 | suites and relay built; only the relay-oci `docker build` refused (jeff not in the docker group) |
| `sudo ... target/debug/xtask conformance run -target relay-appliance-x86_64` (CI's image) | 0 | bootstrap-config 7, collector-inputs 11, collector-outputs 8, relay-claim 48+7 n/a, relay-guest-api 64+6 n/a; 0 failed |

The first `appliance check` of my own build passed its first four checks (manifest; DHCP lease and
`HTTP/1.1 404 Not Found` on the claim port; relay exit 1 and power-off; no DHCP server, stop and
power-off) and then stopped on its own capture:

    xtask: .../target/appliance/work/upstream.pcap has 9 frames, fewer than the 10 DISCOVERs sent: the capture missed

So the IPv6 check had no complete capture to judge that time; nothing failed in the image. The same
image's next three checks, and CI's image's four, all passed every check. Filed as an idea.

CI's image, `appliance check`:

    appliance check: ok: the files are the ones manifest.json describes; its sha256 is 4b9bf8edf9f5f8d8ecf129fe9f15caafac3f0492838723b464140c4c9657a961
    appliance check: x86_64, by KVM
    appliance check: ok: a DHCP lease, and `HTTP/1.1 404 Not Found` on the claim port
    appliance check: ok: the relay exits 1 and the VM powers off
    appliance check: ok: with no DHCP server the boot stops and the VM powers off
    appliance check: ok: it sent no IPv6 on either link
    appliance check: ok: with no claim token the boot stops and the VM powers off

`appliance check-firewall`:

    appliance check-firewall: ok: the init's rules are appliance/firewall.nft, as the kernel has them
    appliance check-firewall: ok: the build's udp to 198.51.100.7:53: answered by the relay
    appliance check-firewall: ok: the build's udp to 10.100.0.1:53: answered by the relay
    appliance check-firewall: ok: the build's tcp to 10.100.0.1:8300: answered by the relay
    appliance check-firewall: ok: the build's tcp to 10.100.0.1:8301: dropped
    appliance check-firewall: ok: the build's tcp to 192.0.2.1:8301: dropped
    appliance check-firewall: ok: the build's ping to 10.100.0.1: dropped
    appliance check-firewall: ok: the build's tcp to 198.51.100.7:8080: dropped
    appliance check-firewall: ok: the build's udp to 198.51.100.7:8080: dropped
    appliance check-firewall: ok: the build's ping to 198.51.100.7: dropped
    appliance check-firewall: ok: the upstream's tcp to 10.100.0.2:8080: dropped
    appliance check-firewall: ok: the upstream's tcp to 192.0.2.1:8301: answered by the relay
    appliance check-firewall: ok: the upstream's udp to 192.0.2.1:53: dropped
    appliance check-firewall: ok: the upstream's ping to 192.0.2.1: dropped
    appliance check-firewall: ok: the relay's tcp to 198.51.100.7:443: answered by the upstream
    appliance check-firewall: ok: the relay's udp to 198.51.100.7:53: answered by the upstream
    appliance check-firewall: ok: the relay's ping to 198.51.100.7: answered by the upstream
    appliance check-firewall: ok: the build's tcp to 198.51.100.7:80: answered by the relay
    appliance check-firewall: ok: the build's tcp to 198.51.100.7:443: answered by the relay
    appliance check-firewall: ok: the build's tcp to 198.51.100.7:53: answered by the relay
    appliance check-firewall: ok: the upstream's tcp to 192.0.2.1:80: dropped
    appliance check-firewall: ok: the upstream's tcp to 192.0.2.1:443: dropped
    appliance check-firewall: ok: the upstream's tcp to 192.0.2.1:53: dropped
    appliance check-firewall: ok: the upstream's tcp to 192.0.2.1:8300: dropped
    appliance check-firewall: ok: the upstream's tcp to 192.0.2.1:8080: dropped
    appliance check-firewall: ok: they let through what the relay serves and stop the rest
