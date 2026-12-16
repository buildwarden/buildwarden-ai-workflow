# Each relay release image is integration-tested on its platform's native host against a known driver

## What and why

Saved for scoping. Filed in the 2026-12-14 sitting, when Jeff ruled that the
relay-VM startup script shared by the qemu, firecracker and hyperv relays is
the relay's implementation choice, so proving each platform's image under a
real driver belongs to the relay's release, not to each item that changes it.

At relay-control-plane-build-link's final design review (2026-12-16) Jeff
moved that item's two-build Hyper-V case here, as release testing: two builds
at once on the shared NAT switch, build A reaching through its own relay for
build B's relay on 8300, 80, 443 and 53 (each answered 502 and recorded in A's
ledger), B completing with its own exit code and no trace of A, and probes
from the host that tell a dropped packet from a refused one. The case's full
text is in relay-control-plane-build-link.design.md, "Tests".
