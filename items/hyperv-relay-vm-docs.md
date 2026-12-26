# buildwarden's pages say that the hyperv driver runs the Rust relay

## What and why

hyperv-relay-vm moves the hyperv driver to the Rust relay's released Hyper-V disk. These are the
buildwarden pages that said otherwise: docs only, buildwarden PR 211 on branch `feat/hyperv-relay-vm`.

## Decided by Jeff

- 2026-12-26 (card): "Yes, split the docs out" of hyperv-relay-vm. The driver is tested on Windows
  alone; these pages, which some of buildwarden's tests read, on the Mac with buildwarden alone.

## Known

- The pages were reviewed as part of hyperv-relay-vm, at buildwarden 99ddbb0 with
  buildwarden-driver-hyperv 2417d7c. Since then qemu-relay-vm's pages have merged, and vz-relay-vm's
  are about to: the build merges the trunk in and names each driver. vz-relay-vm's open notes f12 and
  f14 are in the same paragraphs of `configuration.md` and `output.md`: settle them here.
