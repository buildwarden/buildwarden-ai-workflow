# The separate qemu driver's release attaches the source it offers

## What and why

A release links the source of the GPL programs it carries and offers it for three years, so whoever pushed
the tag had to keep a copy. The release workflow already downloads and checks that source; it now attaches it.

## Decided by Jeff

- 2026-12-28, to the coordinator's proposal that the workflow attach the sources to each GitHub release as an
  archive, so that there is nothing for him to run or store, for the container, QEMU and Firecracker drivers and
  the container release already out: "I think that makes sense."

## Decided without Jeff

- One file, `warden-driver-qemu-sources.tar`, uncompressed, as what it holds is compressed already.
- The workflow fetches into a directory named `warden-driver-qemu-sources`, so that name is the archive's top
  folder with no rewriting, and one `tar` step in the job that assembles the release puts it among the files, which
  are now eight. From there it is a file like the others: the dry run's artifact, the exact list, the upload.
- The offer keeps its terms, its three years and its contact, and gains one line that names the archive. A test
  holds that name to the workflow's.
- The releasing page says not to delete a release for those three years: the archive goes with it. Its dry run's
  `chmod` now names the drivers alone, as the archive's name starts as theirs do.
- The published `v1.0.0-dev.1` got its archive by hand, as Jeff approved for each QEMU release: the Linux machine
  made it with that tag's `fetch-sources.sh` and attached it on 2026-12-28 (161,167,360 bytes, SHA-256
  `583c0ee1a3d84ad46379107bb6296c50f3cd9785b736d7c7873319436a16cf49`). So nobody keeps a copy for it either.
