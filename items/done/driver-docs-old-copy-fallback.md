# The drivers' documents say how warden gets a driver today

## What and why

Since old-drivers-removal, `warden` has no driver of its own and refuses `--driver container`. The five
driver repositories' guides, install pages and AGENTS.md still described the old copies, and an install by
hand. They now describe what is true. Documents only, and one comment in vz's `Makefile`: no code, no test, no
workflow.

## Decided without Jeff

- **Two versions of the truth, each named.** No released `warden` downloads a driver by itself yet, so the
  documents say "later than v0.7.0-dev.10" for that. For v0.7.0-dev.10, which has `warden driver install` but
  no default registry, they give the command with `WARDEN_REGISTRIES` set to BuildWarden's.
- **The old drivers stay in one short passage of four of the guides**, by version, since v0.7.0-dev.10 runs one without
  a word when no other is installed. For vz there is none: its old copy was only in a build from source.
- **The install by hand stays**, second, for a machine that cannot reach the registry; for Firecracker also
  where the driver that root runs must be owned by root.
- **Native cases removed, and what still covers what they checked:**

  | Case | Covered by |
  |---|---|
  | container, "the old copy's cases" 1, and "a case run again with the old copy" | Nothing: they checked the old driver itself, which is gone |
  | container, "the old copy's cases" 2: `clean` leaves a running build of either driver | `clean_test.go`, which has process lists with `warden-driver-container`; no longer two real builds |
  | qemu 5: the same output as the copy | Cases 1 (`doctor`, `setup`) and 2 (`image list`, `image verify`, a direct boot) check the commands by themselves |
  | qemu 11, last step: the refusal names the old copy | Nothing: `warden` says that no more |
  | firecracker 5: the same output as the copy | Cases 1 and 2, likewise |
  | vz 6: the same output as the copy | Cases 1, 2 and 11. `image list` and `image verify` were in no other case, so case 2 gained them |
  | vz 9: at most 1.5 times the old copy's time for one download | No case until `vz-throughput-test`, a script queued for after the program's landing, replaces it (Jeff, below). The old case compared the relay in a VM with the one that ran as a process on the Mac, and has no meaning without that one |

  The cases after a removed one move up a number, and so do the references to them. vz's `Makefile` named two of
  them in a comment; it now names them by title, so no later renumbering breaks it. The `Makefile` is a
  path that can reach `macos-vz`, but this item names no host and vz's profile requires none, so no native run is
  owed. It is also a `security` path of that profile, so the build mark raises that trigger, for the comment alone.
- **From the review's notes:** the READMEs of container, qemu, vz and firecracker say that v0.7.0-dev.10 must be told
  the registry (f5), and qemu's install page that an image by name needs a driver later than v1.0.0-dev.1 too (f3).
  Left: the links to "Driver registries", which work once the program lands on `main` (f4), and code comments that
  speak of the old copies (f6), as this item changes no code.
- Firecracker's timing case loses two sentences for a trunk older than the one-file driver, which rested on case 5.
- container's names' case 2 gives the wrongly named file by its path, not by `--driver container`, which a
  newer `warden` refuses before it runs the file. Its intent holds: the driver's own refusal is what is seen.
- container's guide: images of `ghcr.io/buildwarden/relay` from v1.0.0-dev.1 on are supported; `latest` and
  the `v0` tags are not. That closes the idea container-guide-relay-package-image.
- qemu: the wrong make target went with case 5, and the cache's path on macOS is right in AGENTS.md and both
  documents. That closes the idea qemu-agents-doc-slips.
- hyperv's `service.md` now says how to remove the old service `WardenHyperV`, as buildwarden's upgrade page does.
- vz's lines that quote `--driver container` stay for driver-repos-old-container-named.

## Tried

On Linux x86-64, with a `warden` from the program trunk and one built at v0.7.0-dev.10, and the registry
compiled from its repository's trunk into a directory, as this machine may not reach the public address:

- `warden driver install` of qemu, firecracker, finch, podman and docker, `driver list` and `driver which`, with both;
- with the trunk's, a build with no driver installed downloads qemu, and the direct-boot build passes; a container guest
  downloads docker. `--driver container` and the old settings are refused in the words the guide quotes;
- the relay image v1.0.0-dev.1, from the release's file, starts with the driver's arguments.

Not tried: the public registry's address, anything on macOS or Windows, `sudo` with another user's drivers, and a
whole container build (this machine cannot download the helper images).

## Decided by Jeff

- 2026-12-30 15:42 PT, on vz's speed case: "If it should land, it likely lands as part of vz driver development, not in the
  general warden space. Where is the speed test implemented today and should re-implementing that speed test be an item to be
  taken on in the queue?"
- 2026-12-30 16:02 PT (card, "Approve the five drivers' guides, and queue a real vz speed test?"): "Yes, speed test after the
  landing". So the written case goes (f2 accepted), and `vz-throughput-test` replaces it.
- 2026-12-30 16:22 PT (card, "Approve a one-comment fix in the vz driver's Makefile?"): "Approve".
