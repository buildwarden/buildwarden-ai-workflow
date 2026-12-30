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
- 2026-12-29 18:38 PT (q1, asked whether Red Hat style builds should stop trusting certificate authorities they
  install themselves): "It's okay for there to be other certificate authorities installed as there's nothing
  inherently insecure since the relay is still the only available endpoint". So a build may add its own. Applied:
  under exclusive, p11-kit reads the relay's certificate and `/etc/pki/ca-trust/source`, not the distribution's
  folder.
- 2026-12-29 20:31 PT (q2, after the two ways were laid out: the vz driver writes macOS's trust file on each build's
  disk copy before it boots, or builds go on without the trust and say so): "Let's go with option 1 for now but we
  should revisit this in more detail as a follow up to see if there's an officially supported way to add a new
  trusted root certificate over command line, but for now the workaround is fine". He was told: the file is
  undocumented, the agent checks the trust and stops without it, 3 s a build, Apple's own requests in the ledger with
  some left open.
- 2026-12-30 08:16 PT (card, "Accept one exception to the bootstrap rules, on macOS VMs only?"): "Accept the
  exception". This is the acceptance BOOT-07 asks for, of deviation D4 and its comparison in the design.
- 2026-12-30 08:16 PT (q3, card, "How should the vz driver get the relay's certificate for the trust file?"): "The
  file warden already writes". Applied: the driver contract's DRV-92, its suite, and vz's build step.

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
- `implementations.yml` builds warden-io from the release's tag, since no release has it as a file of its own, and
  runs the two suites with cases for an executor.
- After the first review and the first native rounds:
  - A failed network step is reported too, as the brief asks (f9). The design's INIT-43 kept it to the console. The
    executor writes the line, waits for the relay as a build would, 60 s at most, and then reports: a report sent
    at once could meet a relay that is still starting, or a Windows guest without its lease. A refused argument, or
    a relay that never answers, still leaves the line on the guest's console alone.
  - Exclusive replaces a link whose target cannot be written, or that leads to itself, as the old agent did
    (f2, by decision 3). Any other link is written through and kept.
  - A pin at a commit always takes the harness from that commit, tagged or not, so tagging the harness does not turn
    the `pin` job red (f7).
- After q1's answer: the rule is the folder's, whoever put an authority there. One that the base image already has
  in `/etc/pki/ca-trust/source` is out of the bundles when the script starts, and back in them from the next
  `trust anchor --store` or `update-ca-trust`. Telling the image's from the build's would take a list of our own.
  Debian and Alpine still drop every other authority; matching them is the idea
  `exclusive-own-authority-debian-alpine`.
- A path that goes (f5): on Enterprise Linux 9 and 10 there is no `/etc/ssl/certs/ca-certificates.crt` any more, since
  only the old agent made it. A script that has the path in it, and not `SSL_CERT_FILE` or its like, passed and
  will not. The book's baseline page says so.
- After the second review:
  - The hook follows links itself, and not by `readlink -f`, whose Busybox form answers otherwise than GNU's for a
    target that is missing (f10). The suite runs both of the hook's cases on Alpine too.
  - In a directory of certificates the links with a bundle's name are written last, by `initialize` and the hook, since
    one may lead to a file there that is removed. The hook also makes a target's missing directory, as `initialize` did.
  - A build address on Windows that is no IPv4 address is refused with the other arguments: at once and unreported (f11).
  - The suite judges a file by the certificates in it, not by its bytes (f12). The model agent writes
    `ca-bundle.trust.crt` in OpenSSL's trusted form, so that the suite is held to taking it.
  - f13, which the old agent does too, is the idea `java-store-epoch-old-red-hat`.
- After q2's answer:
  - The agent checks the trust with `security verify-cert` and still puts the certificate in the System keychain, with
    no trust setting (`security add-certificates`): macOS's calls that list trusted roots look it up there, and the
    research builds had it there from the old agent's attempt. The keychain's list decides whether it took it.
  - An image's own `Admin.plist` is replaced in the clone, with a line that says so, and is no error: the relay ends
    every HTTPS connection, so no other root serves one.
  - `reap` detaches a clone that a killed driver left attached. The state file's format is as it was.
  - buildwarden's bootstrap model gains the deviation D4; the design has the comparison that its rule BOOT-07 asks for.
- After q3's answer:
  - The contract keeps version 1 and no pin of warden moves: DRV-92 writes down what warden always did. The four other
    drivers never read or write the file, and work with either suite.
  - The vz driver tells an earlier build's certificate from this one's by its content: the file must differ from what it
    was before the relay was reported.
  - A stop between the claim and the guest's boot ends the build with no guest and no error. A clone that the Mac will
    not let go of keeps its work directory, whose files would else be deleted through the mounted volumes.
  - The suite at vz's pin does not write the file, so vz's native case 5 runs the suite of buildwarden's checkout until
    the pin moves.
- `go test`'s limit in buildwarden-specs is 30 minutes, for the images that the first run on a host prepares.

## Merge order

buildwarden-specs first, with a merge commit, since buildwarden pins a commit of it; then buildwarden.
buildwarden-driver-vz at any time.

The tags of the next specs round leave buildwarden's two pins at a commit good on the program trunk, unless
`conformance/v0.3.0-dev.11` goes on the pinned commit itself: the `pin` job then fails until `make pin-specs` has
written them again (f14). They move to the
tags before the program lands, since `main` takes no commit.
