# The firecracker driver enforces and proves the build-link guarantee

## What and why

Saved for scoping. A note from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden, attached 2026-12-09 on Jeff's word:
if this item reworks `checkPosture` or the DRV-82 per-build check, take in
`firecracker-firewalld-refused` (refuse only when `wfc+u` is not in the trusted zone), and
that idea closes. Validating it needs a firewalld (Fedora or RHEL-family) KVM host.
