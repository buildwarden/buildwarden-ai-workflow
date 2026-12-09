# The qemu driver enforces and proves the build-link guarantee

## What and why

Saved for scoping. A note from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden, attached 2026-12-09 on Jeff's word:
its native validation cannot include a Windows guest until `qemu-windows-guests` lands
(`build-link-subnet-qemu-windows`: a qemu Windows build on the default and a non-default
build link has never run). The qemu Windows build has also had no native validation since
K1; when K2 is scoped, its macos-qemu validation can cover moving `prepareQemuWindows` but
not a Windows build.
