# The vz driver's errors name drivers that exist

## What and why

Two errors of the vz driver, and the guide's line that quotes one, told the user to use `--driver container`, which
`warden` refuses. They now name the drivers in its place, each only where it exists.

| The error | Its fix now |
|---|---|
| Not a Mac on Apple Silicon: Linux | `for a Linux guest, use --driver qemu, finch, podman or docker on this host` |
| The same: Windows, or an Intel Mac | `for a Linux guest, use --driver finch, podman or docker on this host` |
| Built without cgo, on an Apple Silicon Mac | `build it from source on this Mac (xcode-select --install, then make build), or, for a Linux guest, use --driver qemu, finch, podman or docker` |

## Decided without Jeff

- **qemu is left out on Windows and on an Intel Mac.** The old text named it on every host, but the qemu driver
  refuses Windows, does not support Intel Macs, and is released for neither.
- **"For a Linux guest"** is new: the vz driver is for macOS guests, and none of the four runs one.
- hyperv, on Windows, and firecracker, on Linux, are not suggested: the brief names four drivers.
- The test of these errors expects the new words. What it protects is the same, that each refusal names a fix the user
  can run, and its rows for the hosts now also hold qemu to those that have it.
- The part of the title about the container drivers' guide and native cases was done by driver-docs-old-copy-fallback;
  checked, nothing is left there.

## Decided by Jeff

- 2026-12-30 16:43 PT (card, "Approve the separate vz driver's corrected error text?"): "Approve".
