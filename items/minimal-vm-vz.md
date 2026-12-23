# The minimal Linux VM boots on vz and passes the relay suites

## What and why

The vz driver's relay is to run in the minimal Linux VM (vz-relay-vm). This proves the image there first. Split from minimal-vm-firecracker-vz.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: the vz driver's relay in a Linux VM" (https://claude.ai/artifact/KiwGqYrz4LDkJwojaazLZ2),
  approved on a card.
- 2026-12-23: the vz work comes out of the firecracker item, at priority 4.
- 2026-12-23: the claim goes over the VM's network, as for the other VM drivers, not over a VM socket.

## For the designer

- The spike booted the old appliance. relay-minimal-vm's image has not run on vz.
- relay-minimal-vm's DHCP client hears only broadcast replies (its review's f4); the spike's `udhcpc` got its lease. If VZ's NAT answers unicast, the init has to change.
- `console=hvc0` works: `virtio_console` is built into Alpine's `virt` kernel. The spike's ARP announcement made no difference to a macOS guest (one run each): leave it and its boot key out.
- On a target with `kernel_interface = true` the harness skips GUEST-2's case and DNS over TCP, though both apply to a relay that serves its kernel's interface. Make `onInterface` and `transports` read the key (from relay-minimal-vm's note on GUEST-2).
- A claim refused by Local Network privacy shows as `no route to host`. Apple exempts Terminal, SSH, root and launchd daemons, not launchd agents (TN3179). If the scheduled runs cannot be given access, ask Jeff: it reopens his choice of the VM's network.
