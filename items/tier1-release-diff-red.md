# tier1-release-diff-red

## What and why

Tier 1's check since v0.6.0, which a release and every push to a trunk run, has failed on
`program/componentization` since pull request 224. It names ten settings and options that `warden` no longer
declares, because their drivers do, and two exported types in `internal/config` with no comment. The types have
their comments. The ten are excused by three `Tier1-Allow` trailers on the commit, one per old file.

Each of the ten was tried as someone with an old command line or `warden.toml` would, with this `warden` and the
qemu and hyperv drivers built from their 1.0.0-dev.1 tags, beside v0.6.0's `warden`. Each is
still read by the driver that did so in v0.6.0, for what it did there.

| Old form | Now | Named by |
|---|---|---|
| `[vm] network`, `windows_image`, `windows_image_update` | The hyperv driver reads each until 1.0. `warden` prints `[vm] network is deprecated; use [driver.hyperv] network`, and the like | driver-contract, decision 9 and behaviour 18; k3-hyperv-binary, decision 21 |
| `--network`, `--nat-prefix`, `--host-ip` | The hyperv driver takes them. `setup` with no network's name, and `--nat-prefix` without `--host-ip`, are refused with what to add | driver-contract, decision 22; k3-hyperv-binary, decisions 21, 34, 50, 51 |
| `--edition`, `--virtio`, `--arch` | The qemu driver takes them | driver-contract, decision 22; extract-qemu, decision 6 |
| `--force` | The qemu and hyperv drivers take it | the same, and k3-hyperv-binary, decision 21 |

With a driver that does not declare it, an option is refused: `unknown flag --force for driver "<name>"`, and to fix,
that driver's `--help`. v0.6.0 ignored most of these. driver-contract names that break (behaviours 2 and 3,
accepted by Jeff on 2026-11-15); the option had no effect there, so there is no replacement to name. The three
settings are not read when another driver is selected, as in v0.6.0 (behaviour 13).

## Decided without Jeff

- Trailers, not a change to the check: it reads one repository, and the names are declared in others now.
- The trailers are by old file, as their form is, so until the next release each also covers another option or
  key removed from that same file.

## Known

- `image prepare --force` does nothing for a Linux image of the qemu driver, and says nothing. That was so in
  v0.6.0 too, so it is no break; it is the idea `image-prepare-force-linux-ignored`.
- The hyperv driver was run on Linux, where it stops at the Windows privilege or service check. That the build and
  `image prepare` get the three settings was read from the driver's own resolution of them there, not seen on Windows.
- The trailers must reach `main`: a merge commit keeps them, a squash would lose them.

One refusal more than the table says (f1): the Hyper-V driver refuses a `--network` or `[vm] network` name that is not 1 to
32 lowercase letters, digits and inner hyphens. v0.6.0 checked no name. Decision 35 of the Hyper-V driver's design names this
break, and the error says how to move to a new name.

## Decided by Jeff

- 2026-12-30 11:28 PT (card, "Approve the small style-check fix (buildwarden pull request 227)?"): "Approve".
