# The separate firecracker driver's release attaches the source it offers

## What and why

A release links the source of the GPL programs it carries and offers it for three years, so whoever pushed
the tag had to keep a copy. The release workflow already downloads and checks that source; it now attaches it.

## Decided by Jeff

- 2026-12-28, to the coordinator's proposal that the workflow attach the sources to each GitHub release as an
  archive, so that there is nothing for him to run or store, for the container, QEMU and Firecracker drivers and
  the container release already out: "I think that makes sense."

## Decided without Jeff

- One file, `warden-driver-firecracker-sources.tar`, uncompressed, as what it holds is compressed already.
- The workflow fetches into a directory named `warden-driver-firecracker-sources`, so that name is the archive's
  top folder with no rewriting, and one `tar` step puts it among the release's files, before their digests are
  printed. From there it is a file like the others: the dry run's artifact, the exact list, the upload.
- The offer keeps its terms, its three years and its contact, and gains one line that names the archive. A test
  holds that name to the workflow's.
- The releasing page says not to delete a release for those three years: the archive goes with it.
- The registry's `add` needs no change: it reads only a release's `registry-entry-*.json`.
