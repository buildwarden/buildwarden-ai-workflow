# relay-minimal-vm: validate/linux-kvm at buildwarden-relay 2dc0bf8c4c01

## Session

Attended, as `linux-amd64-tester1.attended-20261223T222108Z`, 2026-12-23, 22:21 to 22:40 UTC, on linux-amd64-tester1 (DigitalOcean droplet,
Intel Cascade Lake, 2 vCPUs, Linux 6.8.0-155-generic, /dev/kvm, qemu 8.2.2). Worktrees detached and
clean at the pushed heads:

- buildwarden/buildwarden-relay `feat/relay-minimal-vm` at `2dc0bf8c4c01b37396c9f38bf1e682799d02cd99` (PR 17)
- buildwarden/buildwarden-specs `feat/relay-minimal-vm` at `7e9a9d3533e81af9b7c1c163785aa2e55d4a550d` (PR 22)

`target/appliance` removed first. Root (sudo, Jeff's standing allowance for BuildWarden work on this
machine): `appliance check-firewall` and `conformance run`. Logs: `.scratch/session-relay-minimal-vm-2/logs/`.

## Result: pass

| Command | Exit | Result |
|---|---|---|
| `cargo xtask appliance build -arch x86_64` | 0 | linux-virt 7.3.7-1-virt, 13,505,024 bytes; initramfs of 17 files, 3,625,661 bytes |
| `cargo xtask appliance build -arch aarch64` | 0 | linux-virt 7.3.7-1-virt, 38,141,952 bytes; initramfs of 17 files, 3,411,161 bytes |
| `cargo xtask appliance check` (own build) | 0 | every check; manifest sha256 `0901f53034438b75ed8f2d40d980327a30860814c22b008bf0779d23495baa74` |
| `sudo ... cargo xtask appliance check-firewall` | 0 | every probe |
| `gh run download 51442191912 -R buildwarden/buildwarden-relay -n appliance-x86_64 -D target/appliance/x86_64` | 0 | |
| `cargo xtask appliance check` (CI's image), 10 times | 0 every time | every check every time, including all 10 DISCOVERs after the late link; manifest sha256 `8decbdb58348ddd9f59960eb25ce11676c65ff3767d3e966ff9bd12ad1383462` each time, as expected |
| `cargo xtask conformance build` | 1 | suites and relay built; only the relay-oci `docker build` refused (jeff not in the docker group) |
| `sudo ... target/debug/xtask conformance run -target relay-appliance-x86_64` (CI's image) | 0 | bootstrap-config 7, collector-inputs 11, collector-outputs 8, relay-claim 48+7 n/a, relay-guest-api 64+6 n/a; 0 failed |

Nothing failed, not even once. GUEST-2 ran and passed. Not applicable:

- relay-claim: a relay started without a token accepts requests whatever their Authorization (CLAIM-9)
- relay-claim: without upstream_dns the relay asks the nameservers of its resolver configuration (CLAIM-32)
- relay-claim: without upstream_dns and with no usable nameserver the claim is refused (CLAIM-32 CLAIM-49)
- relay-claim: a host-mode relay builds its link on the build_link (CLAIM-39)
- relay-claim: a host-mode relay started with a segment and claimed without a build_link builds its link on that segment (CLAIM-39)
- relay-claim: a host-mode relay started without a segment refuses a claim without a build_link (CLAIM-39 CLAIM-48)
- relay-claim: a container-mode relay refuses a claim that carries a build_link (CLAIM-40 CLAIM-49 CLAIM-48)
- relay-guest-api: on a frame link, ARP for the relay's address is answered with its MAC address, and ARP for any other is not (GUEST-3)
- relay-guest-api: on a frame link, the relay sends to the MAC address of the first frame it receives, and before it to the broadcast address (GUEST-4)
- relay-guest-api: on a frame link, the relay announces its address with gratuitous ARP, broadcast, from the start of the link (GUEST-5)
- relay-guest-api: on a frame link, a TCP connection to any address and port is accepted and served by its port alone (GUEST-6)
- relay-guest-api: on a frame link, UDP is served only at port 53 of the relay's address, and a frame neither ARP nor IPv4 is not answered (GUEST-7)
- relay-guest-api: a host-mode relay refuses loopback, unspecified, private, link-local and the cloud metadata addresses (GUEST-46)

CI's image, `appliance check` (run 1 of 10; the other nine print the same):

    appliance check: ok: the files are the ones manifest.json describes; its sha256 is 8decbdb58348ddd9f59960eb25ce11676c65ff3767d3e966ff9bd12ad1383462
    appliance check: x86_64, by KVM
    appliance check: ok: a DHCP lease, and `HTTP/1.1 404 Not Found` on the claim port
    appliance check: ok: the relay exits 1 and the VM powers off
    appliance check: ok: with no DHCP server the boot stops and the VM powers off
    appliance check: ok: it sent all 10 DISCOVERs, once its late upstream link had a carrier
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
