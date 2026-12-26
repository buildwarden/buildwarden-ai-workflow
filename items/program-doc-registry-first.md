## What and why

The program document puts the driver registry, and every driver's adoption of it (K5), before the removal of the frozen driver copies (K3b). The Go relay is retired after the removals, because the copies still use it.

What it saves: no phase asks a user to install a driver by hand, and each removal deletes code that nothing runs.

## Decided by Jeff

- 2026-12-26, on a card: the registry goes before the copy removals, as [the brief](https://claude.ai/artifact/V3KEsAEj3JXUwrUJYWwWbY) proposes.
- With it: a pre-release `warden` may pick pre-release drivers, and vz's releases are built and signed on his Mac.
- 2026-12-26, on a second card, "Approve it, as a fix": the item's kind, and the document change as PR 36 has it at c1112a1.

## Decided without Jeff

- The Security note gains a bullet: `warden` fetches a missing driver by default, from a registry the operator can replace or turn off, as the approved registry design has it.
- The order becomes waves: 6 is K5, 7 is K3b per driver, 8 is the Go relay's retirement, kept as M6's last step.
- A driver's removal waits for that driver's own install to be proven, not for all five.
- K5 work that does not change the Firecracker or Hyper-V driver need not wait for wave 5.
