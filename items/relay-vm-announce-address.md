# relay-vm-announce-address

## What and why

The appliance's Rust init set its upstream address and sent nothing from it,
so the host learned the address only when it first asked for it: on
windows-hyperv a claim port answered after 61.3 s, against 1.3 s with a trial
fix. Once the firewall stands, the init now sends one empty UDP datagram from
the upstream address to the gateway's discard port (9). The ARP request the
kernel sends for the gateway carries the address. It says
`init: nat-if=eth1 announced to its gateway <gw>`, or `... not announced:
<reason>`, and a failure does not stop the boot. `cargo xtask appliance
check` boots a static address on a silent qemu link and requires that ARP
request; the stock image fails it.

## Decided by Jeff

- Design review, 2026-12-24: "All approved" (security trigger).

## Decided without Jeff

- The brief asks for the frame once the address, the route and the link are
  ready. It is sent just after `firewall set` and before forwarding is turned
  on, so any reply is held to the firewall's rules.
- With a static address nothing used to wait for the link, so the init now
  waits for it (up to 20 s, as DHCP does) before it announces. If the link
  never comes up, that is reported and the boot goes on; it does not stop.
- The announcement is made in DHCP mode too, from the leased address, so both
  modes behave the same way.
