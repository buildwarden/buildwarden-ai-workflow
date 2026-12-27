# The vz driver is one file

## What and why

The registry installs one executable per driver, so each driver must work with nothing beside it.
This is the vz driver's part of `kit-lookups-outside-warden-tree`: it embeds the macOS `warden-io`
that `image prepare` installs, and a driver built without it says so and names the fix.
Brief: https://claude.ai/artifact/PGjjeRVVgfHdGNNJbWibGL.

## Decided by Jeff

- 2026-12-26 (card): the brief.
- 2026-12-27 (card, design review): approved: the driver embeds its guest files and refuses to run
  without them.

## Decided without Jeff

- It follows the qemu driver: the package `guestfiles`, its build tag, `make assets` inside
  `make build`, `make test-assets`, the same error words, and a test that no file names one of the
  kit's lookups. No new command is needed to build the driver.
- A driver built without its `warden-io` refuses every build, `doctor` and `image prepare`, also a
  build from a prepared image, which needs none of it: qemu's one rule. Before, such a build ran.
- That refusal comes before the one for the missing signature. A plain `go build` leaves out both,
  and signing it by hand would not make that driver whole.
- `make assets` runs on any host, so CI on Linux checks what is embedded: `warden-io` from the kit
  pin, for darwin/arm64.
- The kit pin moves to buildwarden's program trunk at 529d25b2. The driver needs none of the kit's
  new calls.
- The driver grows by 6.0 MB, the size of `warden-io`: from 12.0 to 18.0 MB, measured on Linux on
  the build without cgo. The signed Mac build has the same addition; its own size is the Mac's to
  report.

## Native validation, macos-vz

Not proved on Linux: the cgo build and its signature, that macOS runs the embedded `warden-io`,
and any image or build. The cases are in the repository's AGENTS.md; the profile re-runs the whole
suite. What this change adds:

**Without `sudo`, unattended** (cases 1 and 13; builds start from Terminal, for macOS's Local
Network permission):

1. `make build` and `make test-assets`, which runs the embedded `warden-io` on the Mac.
2. The driver alone in an empty directory, `warden` in another, no `go` on `PATH`: `doctor`, and a
   build from the image already prepared. This is the brief's check but for preparing the image.
3. The signed driver holds the `warden-io` that `make assets` made, byte for byte.
4. `image prepare` by that lone driver gets past its guest files and is refused only for want of root.
5. A plain `go build` driver is refused with the message and the fix, signed or not.
6. While 7 waits: a build from a clone of the image with the embedded `warden-io` copied in by hand,
   which shows it working in a guest. Not tried before; if macOS refuses the mount or the copy, that
   is recorded and fails nothing.

**With `sudo`, so Jeff at the Mac** (case 3):

7. The lone driver prepares the image: `sudo env PATH="<the driver's directory>:/usr/bin:/bin:/usr/sbin:/sbin"
   <warden's directory>/warden image prepare --driver vz`. It refreshes the active image in place, a
   few minutes and no 25 GB download. A build after it, without `sudo`, prints the digest of the
   image's `warden-io`, which must be the embedded one's.

Nothing in 1 to 6 replaces 7: only it shows the driver's own install into an image. So an unattended
round ends by giving the step back with 7 left to run, and `validate/macos-vz` has no pass until
Jeff has run that one command. A first restore from an IPSW is not asked for: it installs
`warden-io` by the same function.
