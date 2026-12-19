# hyperv-make-disk-refused-keeps-stamps

## What and why

`tools/relay-disk/make-disk.sh` removed both stamps of the relay boot disk
before moving the new disk into place, so when the move was refused because a
build had the disk open, the old disk stayed but unstamped, and every later
build and doctor refused it until the recipe ran again (k3-hyperv-binary's
round 3, case 12). The install now sets the stamps aside and puts them back
when the move fails, so a refused install leaves `dist/` exactly as it was;
exit 1 and the message are unchanged.

## Decided without Jeff

- The stamps are set aside by renaming them to `<stamp>.old` in `dist/` and
  renamed back on a refused move, rather than rewritten from what was read:
  a rename restores the files byte for byte. The new disk is copied to its
  temporary name before the stamps are touched, so a failed copy changes no
  stamp either. A `.old` left by a run stopped midway is dropped by the next
  install and never restored over a missing stamp.
- The test stubs `mv` on PATH to refuse the move onto the disk, as Windows
  does for an open file, and compares `dist/`'s listing and SHA-256s before
  and after.
