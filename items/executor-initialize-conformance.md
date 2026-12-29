# The executor meets its specifications, at M6's last step

## What and why

Filed 2026-12-09 from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden (the cut-over's step 11), on Jeff's word.

seam-specs r2 gave these to S2's item, and a11 gave it the executor-initialize suite ("the
item that changes what initialize does"). S2's executor half lost its owner when S2 was
folded into the relay-only M5 on 2026-12-03. Each is still present on main:

- N1: `bootstrap.Parse` folds member names in case, merges duplicates, ignores trailing
  data and reads Unicode white space as the empty config, against its "strictly" comment
  (BOOTCFG-10, -12, -14; a21).
- N3: the exclusive-trust hook `99warden` rebuilds `/etc/ssl/certs` only, not the other
  three bundles initialize replaced, and runs from `update-ca-certificates` only, not
  `update-ca-trust` (INIT-19; EXEC-03).
- N4: each rewrite of the Windows hosts file adds an empty line (INIT-14).
- N28: on macOS and Windows exclusive trust is logged as unsupported and applied as
  append; a23 makes it an error that names it, with INIT-23 and BOOTCFG-8 saying so in their
  next versions.
- N29: `--ip` and `WARDEN_IP` are read on every OS and used only on Windows; refuse them
  elsewhere, INIT-15 says Windows-only, and vz stops passing `--ip` first or together
  (`driver/vz/image.go:849`; K1 did not do it).
- N30: initialize steps that fail and go on (Linux append's fallback, unchecked macOS
  resolver and trust steps, Windows hosts, network and certutil failures), so the CA can
  be missing from Root (INIT-13, -14, -20 to -22; GLOBAL-10, -11).
- The executor-initialize conformance suite, and the divergences D12 to D14 recorded in
  buildwarden-specs. Its `executor-initialize/not-machine-checked.txt` still names S2's
  item: point it here.

Not here: N2, the executor's proxy transport, is `proxy-bypasses-relay`.

## Decided by Jeff

- 2026-12-09: inside the program, at the end of M6, where the executor changes anyway
  (`cmd/warden-io/jks.go` goes and initialize fetches the truststore from the relay).
- 2026-12-29 10:23 PT (card, "Scope the last program item: make warden's in-build agent match its
  specification?"): "Yes, fixes and test suite", after a message that listed the fixes: a failed trust or
  network step stops the build; `exclusive` on macOS and Windows guests is an error; on Linux it survives a
  reinstall of the certificates, on Red Hat style systems too; the config is read strictly; `--ip` is refused
  on Linux and macOS.

## Since the note was written

- `cmd/warden-io/jks.go` is gone: old-drivers-removal (2026-12-29) has the agent fetch the trust store from the
  relay. The file and line numbers above are older than that.
- The old vz copy that was compiled into warden's repository is gone too. The one that passes `--ip` today is the
  separate vz driver, `internal/vz/image.go:850` in buildwarden-driver-vz.
