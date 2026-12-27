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
- 2026-12-27 (cloud loop thread, design review), the design is approved with:
  - "the checksum needs to be checked during the installation phase and should remove the download before
    installing if the checksum mismatches. Checking before running is almost certainly going overboard as
    someone who swaps out the file could likely swap the checksums it checks." So no build checks an
    installed driver's digest, and a mismatch leaves no download behind.
  - On `sudo warden`: "it should be the installed one from the user's perspective. If another user has the
    ability to change a sudo-authorized user's files and home-directory, the chance they wouldn't also have
    sudo privileges is low enough I don't think it's a security boundary worth enforcing". Decision 7 stands.
- 2026-12-27 (card, q1 and q2, one question): "Only document it": the guide and the commands' help say that
  in a folder shared by several users the builds of other users are not checked. Nothing is printed when a
  command runs, and none refuses.
- 2026-12-27 (card, q3, on f13): "Accept them, don't print them": a registry's https address with an `@` in
  its path is accepted, and no message shows it: it is "registry 2", by its place in the list.

## For the designer

- Say what a `[drivers] registries` or `dir` key in a config file gets: an error that names the
  variable, not silence.
- Firecracker builds run with sudo, whose per-user folder is root's: say what an install there does.
- Native checks: install, replace and remove on macOS, Linux and Windows, with the driver running on
  Windows. None needs Jeff. The driver-registry suite's client cases run against `warden`.
- Its pin needs the tag driver-registry-suite's note names.

## Decided without Jeff

- Under `sudo`, `warden` looks in the folder of the user who ran it, so that `sudo warden setup` and
  `sudo warden image prepare` run the driver that user's builds run, and not an old copy built into
  `warden`. The five new commands refuse `sudo`, unless it is given WARDEN_DRIVER_DIR. The design's
  Security section says what this means for root.
- `install <name>` leaves an installed driver alone; `upgrade`, or a version given by number, replaces it.
- One version of a driver is installed at a time, and no record is kept beside it. `warden driver list`
  shows versions by asking the drivers, where it ran none before.
- A driver is not replaced or removed while a build of the same user runs with it, or while `warden
  clean` still needs it. This is the same on every system.
- A relative directory is refused for both variables: a cloned repository could otherwise supply a
  driver. The specification says only "the path of a directory".
- `install` reads the registry every time; `outdated` and `upgrade` use the copy, and say its date.
- WARDEN_REGISTRIES is separated by commas, as WARDEN_DRIVER_PREFER is.
- A `[drivers] registries` or `dir` key stops every command that looks up a driver, not only installs.
- SSL_CERT_FILE and SSL_CERT_DIR work on macOS and Windows too. Go 1.27 does this; `warden` is on 1.26.
  The suite needs it there, and it saves a variable of our own.
- Nothing is retried, and there is no progress bar.
- A driver without what it needs, such as QEMU, is installed, and the last line names what is missing.
- Build: `uninstall` without a version prints the removed file and no version, where the design's example has
  one: it runs no driver it is about to remove.
- Build: SSL_CERT_FILE and SSL_CERT_DIR are read by `warden` itself on Linux too, and replace the machine's
  certificates there as elsewhere, so that one rule holds on every system.
- Build: `clean --cache` spares the drivers' folder where it lies inside the cache (Windows).
- Build: the refusal of the two config keys holds where the config file is read for its values. `image list`,
  `image verify` and `warden <driver> ...` do not check them.
- Build: the driver files keep a `.lock` file beside them, which stays.
- Build: an interrupted `warden driver` command exits 130, as an interrupted build does, where the design has
  0 or 1 alone.
- Build: a directory with an `@` in its path that is not there is refused, since `//user:password@host` is
  such a path too. So a folder with one that is not mounted is an error and not passed over.
- Build: a file of a registry named by its place is "files/qemu of registry 2". A location that is an
  `https` address on another host is shown as the registry lists it.
- Build: a failed request says what kind of failure it was ("no such host", "the certificate is for another
  host") for every registry, and not Go's own text, which can hold the host, a redirect's address or
  what the server sent.
- Build: `warden`'s copies of a registry's files are found by the digest of its address and do not hold it.
- Build: the error of a refused location in a registry's file names the entry, and not the location.
- Build: golang.org/x/mod is a new dependency, for the order of versions.
- Build: the `conformance` workflow gains the job `client`, on Linux and Windows. That suite runs against
  `warden` alone. On macOS the host `macos-any` runs it, with `make conformance TARGETS=warden-client`.

## Overlaps

- explicit-build-input, designed at the same time, edits the same pages: `docs/design/driver-registry.md`
  (its "The build input", here "Install"), `cli.md`, `configuration.md`, `overview.md`, and
  `cmd/warden/config.go`. Neither needs the other's decisions. Whichever merges second merges the trunk in.
  Built: it merged first (buildwarden 219) and is merged in here. Only the lists of variables in README and
  `configuration.md` conflicted; both keep the variables of both items. An installed driver builds from a
  named Containerfile or script, and its own `[build.driver.<name>]` table. The native cases name theirs.
- driver-release's `cmd/driver-release` in this repository has the form of an entry, of a version and of
  a digest. Use its definitions rather than a second set, or move them where both can.
  Built: they are in `driver/registry`, and `cmd/driver-release`, which merged first, uses them: `Entry`,
  `ValidVersion`, `DigestMark` and `Digest`, and in its test the schema's copy. What it writes, prints and
  refuses is unchanged. Its module needs golang.org/x/mod now, which a driver's repository gets in its go.mod
  when it moves its kit pin.
- driver-auto-install builds on this: the default registry, `[drivers] install`, builds that read the
  copy, the entry in `driver.json`, and what `--driver <name>@<version>` does.
