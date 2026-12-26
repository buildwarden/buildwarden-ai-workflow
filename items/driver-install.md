# warden installs a driver

## What and why

`warden driver install <name>` fetches a driver from a configured registry to where `warden` finds
it. Row 6 of K5's plan. Nothing is installed by itself, and there is no default registry yet.
Brief: https://claude.ai/artifact/Gaw5d67X68y11JNSPbTdVp. Registry design: buildwarden's
docs/design/driver-registry.md, "The registry" and "Install".

## Decided by Jeff

- 2026-12-26 (card): "Yes, with the recommendation", at priority 4: a registry may be a directory or
  an https address from the start.
- 2026-12-14 (the design): an entry with no digest is installed unchecked. State it in the design's
  security note, as the brief did.
- 2026-12-26 (later card): "Yes to both": no config file sets the registries or the driver folder.
  They come from the environment (WARDEN_REGISTRIES, and a variable for the folder) or the built-in
  defaults. This changes the installing brief, and the registry design's `[drivers] registries` and
  `dir`: amend docs/design/driver-registry.md in this item. The reason is driver-contract's
  decision 5: no config file names a driver by path, so a cloned repository cannot point `warden`
  at a program it ships.

## For the designer

- Say what a `[drivers] registries` or `dir` key in a config file gets: an error that names the
  variable, not silence.
- Firecracker builds run with sudo, whose per-user folder is root's: say what an install there does.
- Native checks: install, replace and remove on macOS, Linux and Windows, with the driver running on
  Windows. None needs Jeff. The driver-registry suite's client cases run against `warden`.
- Its pin needs the tag driver-registry-suite's note names.
