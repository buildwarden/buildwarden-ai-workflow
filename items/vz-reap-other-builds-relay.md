# vz-reap-other-builds-relay

Saved by Jeff, 2026-12-11: finding f6 of k2-vz-binary, a note that merged with the item.

- `processesNamed` (`driver/vz/procs_darwin.go`) keeps every process whose command name
  equals the first 16 characters of `warden-relay-<id>` (macOS truncates there), that is
  `warden-relay-` and three characters of the build ID, and returns an error when the
  executable of any of them cannot be read. So `reap` exits 1 for a build that left nothing
  when another vz build with the same three characters is running or ending, or is another
  user's.
- It fails safe: it never removes another build's relay and never reports success over
  something left; a second run succeeds.
- The shape of a fix, as read to Jeff, not decided: a candidate whose executable cannot be
  read is passed over when it is not this build's, in place of failing the whole reap. It
  must keep design decision 6 of k2-vz-binary: `reap` never reports success for something
  it could not look at.
