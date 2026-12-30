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
- 2026-12-29 15:54 PT (card, the finished design): "Approve", after a message that listed the builds that pass
  today and would stop, and the gap on Red Hat style images.

## Since the note was written

- `cmd/warden-io/jks.go` is gone: old-drivers-removal (2026-12-29) has the agent fetch the trust store from the
  relay. The file and line numbers above are older than that.
- The old vz copy that was compiled into warden's repository is gone too. The one that passes `--ip` today is the
  separate vz driver, `internal/vz/image.go:850` in buildwarden-driver-vz.
- 2026-12-29: every gap above is still there on `program/componentization`, checked against the code. Two more
  were found by running today's agent in Red Hat style containers, both part of N3. On Enterprise Linux 10,
  OpenSSL still accepts a public root right after an exclusive setup. On 9 and 10, a build that upgrades or
  reinstalls `ca-certificates` fails, because the agent replaced the package's `/etc/ssl/certs` link by a
  directory (shown with a stand-in package that carries the same link; the distributions' own package servers
  were not reachable from the design session).

## Decided without Jeff

- Both specifications stay at major 1 under their open v0.2.0; no tag is needed between the merges.
- D12, D13 and D14 are fixed, not only recorded: no gateway stops at once, a failure before the script is
  reported with its error line, and an unknown argument is an error.
- Exclusive on Red Hat style systems is held by a p11-kit configuration file, not by a second hook: it was tried
  on Enterprise Linux 9 and 10 and Fedora 45 and holds through `update-ca-trust`; on 9 and 10 also through an
  upgrade of the stand-in package.
- Linux append without `update-ca-certificates` keeps today's fallback; one that is there and fails stops.
- Windows and macOS network and trust steps are judged by their result, not by each command's status.
- The suite runs Linux guests only, in docker. Windows and macOS are held by warden-io's own tests and the
  native rounds.
- vz's native case 13 also replaces the boot script when it puts a new agent into a clone.
- Built, beyond the design's text: a target file may have a `name`, as its example has. The prepared guest images
  stay on the host (`bw-conformance-guest:*`). A suite's command is built with `CGO_ENABLED=0` in buildwarden, as
  it is released, since a copy of it is the stand-in relay in its container.
- On Red Hat style systems the build's CA variables now name `/etc/pki/tls/certs/ca-bundle.crt` under exclusive,
  the first bundle of INIT-26 that exists, where the old agent's own directory made it
  `/etc/ssl/certs/ca-certificates.crt`. Both hold the relay's certificate alone.
- macOS append is judged by the status of `security add-trusted-cert`, run after `authorizationdb` allowed it;
  native case 3 on macos-vz decides whether that works in the guest.
- `implementations.yml` builds warden-io from the release's tag, since no release has it as a file of its own, and
  runs the two suites with cases for an executor.
- `go test`'s limit in buildwarden-specs is 30 minutes, for the images that the first run on a host prepares.

## Merge order

buildwarden-specs first, with a merge commit, since buildwarden pins a commit of it; then buildwarden.
buildwarden-driver-vz at any time.

Once `conformance/v0.3.0-dev.11` is tagged, `check-pins` wants the two pins written again without their `replace`
line, so that round moves buildwarden's pins right after the tags; until then its `pin` job is red on any pull request.
