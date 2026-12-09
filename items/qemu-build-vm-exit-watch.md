# The qemu driver does not watch the build VM

## What and why

Filed 2026-12-09 from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden (the cut-over's step 11), on Jeff's word.

`driver/qemu` only waits on the host (`runVMs` calls `host.Wait`) and never reports
`host.Exited`. firecracker (`driver/firecracker/driver_linux.go`, `r.watch(host,
driver.ExitedBuild, ...)`) and hyperv (`driver/hyperv/buildhost.go`) do: the optional exited
message (DRV-48) that warden's build sequence fails on. So a qemu guest that powers off
without completing, Linux or Windows, leaves warden waiting until `--timeout`. Found by the
native gap `qemu-windows-guest-package` (macos-qemu, 2026-10-31): a Windows guest powered off
within two minutes and the host waited for hours. Hyper-V got its watch on 2026-10-26.

After the program it belongs to buildwarden/buildwarden-driver-qemu.

## Decided by Jeff

- 2026-12-09: a post-program idea, filed apart from the qemu Windows guest idea because it affects
  Linux guests too.
