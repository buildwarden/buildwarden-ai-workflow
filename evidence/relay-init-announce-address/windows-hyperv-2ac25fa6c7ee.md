# relay-init-announce-address: validate/windows-hyperv (attended)

- Host windows-hyperv on windows-desktop, Jeff present. Head buildwarden/buildwarden
  2ac25fa6c7ee65aafd6259f9aa3c7b9f410259b6 (feat/relay-init-announce-address).
- How the branch reaches a Hyper-V relay: the Hyper-V driver builds its relay disk from its own copy of the
  init, `tools/relay-disk/init`, which at buildwarden-driver-hyperv ed42353a (k3-hyperv-binary, native pass
  today) is byte-identical to core v0.7.0-dev.7's `tools/relay-vm/init`. A scratch worktree of the driver at
  ed42353a took the branch's `tools/relay-vm/init` (sha256 29e13508...) as `tools/relay-disk/init`;
  `make build`, `make warden`, `make relay-disk` exit 0 (recipe 10b1f560...; disk sha256 6a2b24f0...). The
  Hyper-V driver takes the change for real by a core tag and its copy's update, after this merges.
- The run is the research's (evidence/research/relay-claim-wait-windows-hyperv-20261218.md): three builds in
  a row on warden-dev, each a one-line script; the relay's COM1 read with host stamps; the host's neighbour
  entries for 192.168.250.0/24 and its :8301 connections every 100 ms. Service 2ef60c42.

| build | relay "awaiting claim" | init's line | host ARP for .2 | relay "claimed" | ready -> claimed | build |
|---|---|---|---|---|---|---|
| 1 | 22:24:17.20 | announcing 192.168.250.2 on eth1 (22:24:17.19) | Probe 22:24:17.31 | 22:24:21.58 | **4.4 s** | 48 s |
| 2 | 22:25:04.52 | announcing ... (22:25:04.52) | Probe 22:25:04.88 | 22:25:09.09 | **4.6 s** | 47 s |
| 3 | 22:25:50.04 | announcing ... (22:25:50.03) | Probe 22:25:50.22 | 22:25:54.53 | **4.5 s** | 46 s |

- 3 of 3 claimed within ~5 s of the relay being ready (the brief's bar), against 2 of 3 at ~62 s with the
  stock init. The new console line appears once per boot, before "nat-if=" and "ready". Every build
  SUCCEEDED; no warden VM, build switch or helper process left.
- The ~4.5 s left is warden's attempt in flight before the relay was up: relay-claim-attempt-timeout.

Pass.
