# relay-init-announce-address

## What and why

The relay VM init set its upstream address and never announced it. On
windows-hyperv warden's first claim attempt reaches the relay's static address
before it exists; the host's failed ARP lookup then stays Incomplete ~58 s
although the relay is up, so 2 of 3 builds waited ~62 s for the claim
(evidence/research/relay-claim-wait-windows-hyperv-20261218.md). Core's
`tools/relay-vm/init` now runs `arping -U -c 3` on the upstream interface for
its address, in the background, right after the address is set (static and
DHCP), with one console line; nothing waits on it. A research disk with this
change claimed 4 of 4 builds within ~4.5 s of the relay being ready.

## Decided without Jeff

- The address announced is the one read back from the upstream interface
  (`ip -4 addr show`), one path for static and DHCP, rather than `nat_ip` or
  the lease's value; an interface with none gets a console line and no arping.
- The brief keeps "the firecracker relay's own init" unchanged, but there is
  none: Firecracker, qemu and VZ relays boot this same `tools/relay-vm/init`,
  so each announces its upstream address too once its pin moves (measured
  on Hyper-V only). The one shared init is changed, not forked.
- No asset stamp changes: a relay boot disk built before this keeps working,
  with the old wait, until `refresh-cache.sh` rebuilds it.
