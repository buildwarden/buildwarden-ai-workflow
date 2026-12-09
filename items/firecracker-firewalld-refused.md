# Firecracker setup refuses on any firewalld host

## What and why

Filed 2026-12-09 from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden (the cut-over's step 11), on Jeff's word.

`driver/firecracker/setup.go` `checkPosture`, `doctor.go` `checkFirewalld` and
`tools/firecracker-vm/slots.sh` refuse whenever `systemctl is-active -q firewalld`
succeeds. None checks whether the upstream TAPs (`wfc+u`) are in the trusted zone, which is
the fix the refusal itself names (`posture.go` `firewalldFix`). So on a firewalld host
setup can never pass, against the firecracker-driver design's a11 (refuse only when
firewalld would drop slot forwarding; "setup refuses with the zone fix, then works"). It
fails closed, so it is not a security issue. Found by reading the code for the native gap
`firecracker-distro-firewalld`, deferred on 2026-11-03 until a Fedora or RHEL-family KVM
host exists; `config.yaml` names none yet.

After the program it belongs to buildwarden/buildwarden-driver-firecracker.

## Decided by Jeff

- 2026-12-09: a post-program idea. If `build-link-firecracker` reworks the same posture checks
  (S3's DRV-82 per-build check) and takes this in, this idea closes.
