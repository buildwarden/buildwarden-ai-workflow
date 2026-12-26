# buildwarden's pages say that the firecracker driver runs the Rust relay

## What and why

firecracker-relay-vm moved the firecracker driver to the Rust relay's released Linux VM image.
buildwarden's guide and reference still described the Go relay for it: its keys, its VM's size,
`relay.log`, what a build reaches and its boot assets. They now say what the driver from its own
repository does, and which statements are the frozen copy's, as they do for qemu and vz.

## Decided without Jeff

- `--keep-vms`: `cli.md` and `first-build.md` said that both VMs keep running. After a finished
  build only the relay VM does (firecracker-relay-vm's f6), with the driver and the frozen copy.
- `configuration.md` says that with firecracker an `upstream_allow` entry opens nothing on the
  build host, beside its warning about qemu and the Mac: the slot rules drop it.
- The frozen assets' own page, `tools/relay-vm/README.md`, said that its init is every relay VM's.
  It now names the qemu and firecracker copies and Hyper-V. No asset changes.
- `drivers.md` and `installation.md` name the copies where they say that the qemu and firecracker
  relay initramfs need no rebuild: the drivers have none.

## Merge order

buildwarden-driver-firecracker's PR 4 has merged. PR 211 (Hyper-V's pages) changes sentences beside
these: the later of the two merges the trunk and names both drivers.
