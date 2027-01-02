# round-proof: validate/linux-kvm at buildwarden 706f88bb7702

Session `linux-amd64-tester1.attended-20261226T223641Z`, run unattended on the coordinator's request, 2027-01-02
02:10 to 02:14Z, on `buildwarden-linux-kvm-tester1`: Ubuntu 24.04 on x86-64, Linux 6.8.0-155, KVM, QEMU 8.2.2,
Firecracker v1.18.0 in /usr/local/bin, Podman 4.9.3 (rootless, running). The head is buildwarden `feat/round-proof`
`706f88bb770259d8621cb395ffbb7fdc4a951715`, in a detached, clean worktree, still the branch's head at the end. No
`warden-driver-*` on `PATH`; the script unsets every `WARDEN_*`.

The note's commands, from the loop checkout's root, `RF` being `native/native-run.sh --
.scratch/buildwarden/buildwarden/round-proof/tools/native/released-files.sh v0.7.0-dev.11`:

1. `RF .scratch/rp-linux linux-kvm`: exit 0, `linux-kvm: every check passed`.
2. `sudo .scratch/rp-linux/bin/warden setup --driver .scratch/rp-linux/drivers/warden-driver-firecracker` (the line
   it printed, with its absolute paths): exit 0, `firecracker: 16 slot(s) for jeff`, `verified: 64`, `removed: 0`.
3. `RF .scratch/rp-linux linux-kvm-builds`: exit 0, `linux-kvm-builds: every check passed`; it printed `sudo
   systemctl restart warden-firecracker.service` at its end.
4. `sudo systemctl restart warden-firecracker.service`: exit 0, wfc links 64 (16 slots).

What ran as root: steps 2 and 4, and `warden doctor` at the end. The directory `.scratch/rp-linux` (on the machine)
keeps every command's output.

## Result: pass

| What | Shown |
|---|---|
| warden from its release | `install.sh` of the program branch: `Installed: .../rp-linux/bin/warden (v0.7.0-dev.11)`; `buildwarden_0.7.0-dev.11_linux_amd64.tar.gz is the file checksums.txt names, b8bc53a0…2ae3f8`; the installed `warden` is the archive's and alone in `bin`; `warden --version`: `warden version 0.7.0-dev.11` |
| firecracker from the registry | `driver which --driver firecracker`: `fits (would download 1.0.0-dev.2 from https://buildwarden.github.io/buildwarden-registry)`; `driver install firecracker`: `downloading firecracker 1.0.0-dev.2 for linux/amd64 from https://github.com/buildwarden/buildwarden-driver-firecracker/releases/download/v1.0.0-dev.2/warden-driver-firecracker-linux-amd64`, `installed firecracker 1.0.0-dev.2` (sha256 `f2e85a5b…526cc2`) |
| fc, direct boot, `http` | SUCCEEDED; `driver.json` names firecracker 1.0.0-dev.2, installed; `relay 1.0.0-dev.2 started: mode vm`; 14 signatures valid; `GET http://example.com/ (577 bytes)` |
| fc-image, `ubuntu:24.04` by its prepared file, `https` | `image prepare` → `.../firecracker/images/ubuntu_24_04-8b30889c4dd7.raw`; SUCCEEDED; the same checks; `GET https://example.com/` |
| qemu, direct boot, `http` | `qemu is not installed: downloading it`, `downloading qemu 1.0.0-dev.2 ... /buildwarden-driver-qemu/releases/download/v1.0.0-dev.2/warden-driver-qemu-linux-amd64`; SUCCEEDED; `driver.json` has `installed_from` with the registry and `sha256:a2b44ef6…2926`, the file that ran; relay 1.0.0-dev.2; 14 valid; `GET http://example.com/` |
| qemu-image, `alpine:3.21`, `https` | SUCCEEDED; the same checks; `GET https://example.com/` |
| container, no driver named, `public.ecr.aws/docker/library/alpine:3.20` | `driver which --guest container:linux` chose podman; `downloading podman 1.0.0-dev.2 ... /buildwarden-driver-container/releases/download/v1.0.0-dev.2/warden-driver-container-linux-amd64`; SUCCEEDED; `installed_from` with `sha256:b9c2c39d…b244`; `relay 1.0.0-dev.2 started: mode container`; 14 valid; `GET https://example.com/` |

## The end

`sudo systemctl restart warden-firecracker.service` exit 0 (16 slots); `sudo warden doctor --driver <the round's
firecracker>` ends `ok` (`orphaned VMMs` ok). No firecracker, QEMU, work directory or build container left.
