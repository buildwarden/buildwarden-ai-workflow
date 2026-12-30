# Design: warden's in-build agent meets its specification

"The agent" is `warden-io initialize`, in buildwarden (`cmd/warden-io`). It goes into every container and VM.
A separate driver carries the agent of the warden version it pins. "Exclusive" and "append" are the two trust
modes: the relay's certificate in place of the system's own roots, or beside them.

## Decisions

1. **The approach is the brief's.** Next versions of `executor-initialize` and `bootstrap-config` say what the
   agent must do for N1, N3, N4, N28, N29, N30 and D12 to D14, with a conformance suite for
   `executor-initialize`; warden-io meets them; the vz driver stops passing `--ip`. One item, before the
   program lands.
2. **Both specifications stay `v1.md`, under their open v0.2.0 heading.** Below v1.0.0 a document changes in
   place, incompatibly too, and the changelog says so. No new major. A removed requirement's id is not reused.
3. **A failed trust or network step stops the build; an image that works today keeps working.** A step has
   failed when its result is not there afterwards, not when a tool on the way complained. The cases that newly
   stop are listed under "What a user sees". This is the brief's first use case.
4. **D12, D13 and D14 are all fixed.** Each is a few lines, each leaves a user with silence or a 60 s wait
   today, and the suite would otherwise hold other agents to behaviour we call wrong. N2 and N24 stay recorded.
5. **Exclusive on Linux works through each system's own certificate tools**, so that the distribution's roots do
   not come back when a build runs them. On Red Hat style systems that is one p11-kit configuration
   file, under which a build may add an authority of its own beside the relay's (Jeff, q1: the relay is still the
   only endpoint). On Debian and Alpine it is the existing hook, widened, which drops such an authority. Replacing
   files alone does not last.
6. **The agent does not run `update-ca-trust`.** Minimal images that build today lack what it needs.
7. **The suite is for Linux guests.** It needs a system it can throw away for each case, which a container gives
   and Windows and macOS do not. Their requirements stay in `not-machine-checked.txt`, with that reason.
8. **No tag is needed between the merges.** buildwarden pins the two specifications and the harness at a commit
   of the specs pull request, which `pin-specs` can already write; the checks accept it on a pull request to a
   program trunk and never on one to `main`.
9. **The vz change stands alone.** The agent vz carries now reads `--ip` on macOS and does nothing with it.

## How it works

### buildwarden-specs

`bootstrap-config/v1.md`:

| Id | New text says |
|---|---|
| BOOTCFG-8 | An executor whose guest has no procedure for `exclusive` MUST stop with an error that names the mode and the system. It MUST NOT apply `append` instead (N28) |
| BOOTCFG-10 | Only a body of JSON white space, or none, is the empty config |
| BOOTCFG-12 | Also rejected: a member name that differs in case, a member given twice, anything but white space after the object, a byte order mark (N1) |
| BOOTCFG-14 | Removed: it allowed the loose reading |

`executor-initialize/v1.md`:

| Id | New text says |
|---|---|
| INIT-5 | With no gateway, or one that is not an IPv4 address, `initialize` MUST stop at once. The path through `http://artifacts/health` goes (D12) |
| INIT-6 | An argument that is no flag of INIT-3, or a value flag with no value after it, MUST stop `initialize`, named (D14). An empty value, `--workdir=`, still means "not given". "Versioning" says that a launcher passes a new flag only to an agent that knows it |
| INIT-13 | macOS: a resolver file that cannot be written stops. So does a DNS setting that does not read back as the gateway (N30) |
| INIT-14 | Windows: a hosts file that cannot be written stops, and a rewrite adds no line that was not there (N4, N30). Afterwards each interface that is up and not loopback MUST have the gateway as its DNS server; with `--ip`, one MUST also hold that address and route. What fails on an interface that is down does not matter. No such interface is left to the relay wait, whose error names the addresses |
| INIT-15 | `--ip`, or a `WARDEN_IP` that is not empty, MUST stop `initialize` on Linux and macOS (N29) |
| INIT-19 | Linux, exclusive: below (N3) |
| INIT-20 | Linux, append: `update-ca-certificates` absent: the certificate is appended to the system bundle, as today. Present and failing: stops. A failed write, or a bundle that does not hold the certificate afterwards, stops (N30) |
| INIT-21, 22 | macOS and Windows, append: the system's trust store MUST take the certificate, or `initialize` stops (N30) |
| INIT-23 | macOS and Windows, exclusive: MUST stop before it changes any trust, as BOOTCFG-8 (N28) |
| INIT-43 | With a gateway whose relay has answered, and without `--hold`, a step that fails before the script MUST be reported: its error line to `POST http://<gateway>:8300/v1/output`, then `POST http://<gateway>:8300/v1/complete?code=1`, 10 s each at most. A report that fails is ignored. The exit status stays 1 (D13). A failed network step is reported too: its line is on the console at once, the executor then waits for the relay as INIT-16 and INIT-17 have it, 60 s at most, and reports when the relay answers. Where it does not, the line stays on the console alone. A refused argument (INIT-5, INIT-6, INIT-15) is not reported |

The network step comes before the wait, when the relay may still be starting or a Windows guest may have no
lease yet, so a report sent at once could be lost. INIT-43 uses the gateway's address, not `artifacts/exit`, because the step that failed may be the one that makes
names resolve. The relay already serves that path (GUEST-39).

**INIT-19, exclusive on Linux.** The executor MUST:

- leave the relay's certificate as the only one in `/etc/ssl/certs` and in each of these that exists:
  `/etc/ssl/cert.pem`; `/etc/pki/tls/cert.pem`; `/etc/pki/tls/certs/ca-bundle.crt`; and, under
  `/etc/pki/ca-trust/extracted`, `pem/*-ca-bundle.pem`, `openssl/ca-bundle.trust.crt` and
  `pem/directory-hash`. In `/etc/pki/tls/certs` it removes the certificate-hash links and keeps other files;
- write through symbolic links and keep them. Today it replaces the `/etc/ssl/certs` link of Red Hat style
  systems by a directory, and every later upgrade or reinstall of `ca-certificates` in the build fails on it.
  Only where a link's target cannot be written, or the link leads to itself, does a file (for `/etc/ssl/certs`, a
  directory) with the relay's certificate take the link's place, as today: such an image keeps working (decision 3);
- where `/etc/pki/ca-trust` exists, write `/etc/pkcs11/modules/p11-kit-trust.module` so that p11-kit's
  trust sources are the relay's certificate and `/etc/pki/ca-trust/source`, the administrator's folder, and not
  the distribution's, `/usr/share/pki/ca-trust-source`. `update-ca-trust` then writes no root of the
  distribution's to any file it makes, Java's included. No package owns the file, so a reinstall leaves it;
- install the `update-ca-certificates` hook for Debian and Alpine, which restores every file of the first point
  that exists, not `/etc/ssl/certs` only;
- stop when any of this fails, as today.

The distribution's roots stay out when the build installs, upgrades or reinstalls certificates, or runs either
update tool. What exclusive means for another authority, by family:

- Red Hat style: what is in `/etc/pki/ca-trust/source` is trusted beside the relay's certificate from the next
  `trust anchor --store` or `update-ca-trust`, whoever put it there. An authority that the base image already
  carried in that folder is therefore not in the bundles when the script starts, and is back after either command.
  The folder also has the distribution's link to its retired roots, an empty file on every system looked at.
- Debian and Alpine: the relay's certificate alone. The hook drops any other, from the image or the build, each
  time `update-ca-certificates` runs. Making them match is a saved idea, `exclusive-own-authority-debian-alpine`.

The document says what it does not hold: a program that carries its own roots (Node, Python's `certifi`, a JDK's own
`cacerts` where the baseline does not reach it); a build that, as root, undoes this configuration; and on Red Hat
style systems the extracted Java and EDK2 stores until `update-ca-trust` first runs.

The divergence entries N1, N3, N4, N28, N29, N30, D12, D13 and D14 go. N2 and N24 stay. `relay-guest-api`'s
GUEST-54 loses its remark that the reference executor does not complete such a build (D13); its rule stands.

**The suite.** The harness (`conformance/`) gains a sixth role, `executor`. A target file for it:

```toml
name = "my-agent"
role = "executor"
os = ["linux"]

[executor]
binary = "/path/to/agent"    # one static file, as a driver delivers it
runtime = "docker"
```

Per case, the suite starts a stand-in relay (names, the guest paths, the control plane; each answer can be made
to fail; every request recorded) and a guest, in two containers on a network with no way out. It copies the
agent into the guest, runs `initialize` as root, then looks at the files, the environment the script saw, the
requests and the exit status. Guests are public images named by digest: Debian, Alpine, Enterprise Linux 9 and
10, and Fedora. Each is prepared with its own certificates package beforehand, so that a real reinstall runs
without a network. Trust is judged by the guest's own OpenSSL, against a server with the relay's certificate and
one with a second root, which stands for the distribution's, or for one that the build adds.

The suite never skips: no docker is an error. A target for this role also runs `bootstrap-config`'s new executor
cases (BOOTCFG-7 and 9 to 13). Each requirement gets a case, or a line in `not-machine-checked.txt` with its
reason: Windows and macOS (INIT-13, 14, 21, 22, 23, BOOTCFG-8), and what a launcher must do (INIT-2, 5, 15).
The suite is tested against a model agent that breaks one requirement at a time.

The harness change moves its version in every suite of the repository to `conformance` v0.3.0-dev.11, the open
heading. README's index and conventions gain the role, and `implementations.yml` the row for warden-io.

### buildwarden

- `cmd/warden-io` and `bootstrap/` meet the texts above. On macOS the agent first allows root to change trust
  settings (`security authorizationdb`), adds the certificate, then puts that setting back.
- `tools/conformance`: `check-pins` and `pin-specs` accept a suite's specification at a commit, with the harness
  replaced at the same commit, on a pull request to a program trunk. Moving another specification leaves such a
  pin alone. `executor-initialize` and `bootstrap-config` are pinned so.
- `tools/conformance/targets/warden-io.toml`, and a job on Ubuntu in `conformance.yml` that also starts on a
  change to `cmd/warden-io/**` or `bootstrap/**`. A person runs `make conformance TARGETS=warden-io`.
- Docs: the book's `baseline`, `overview`, `seams` and `network-isolation` pages; `in-vm-executor.md`
  (EXEC-02 to 04), `bootstrap.md`, and TEST-05 in `testing.md`.

### buildwarden-driver-vz

The boot script runs `initialize --gateway="$GW"`. Its test then refuses `--ip`. Case 13 of `AGENTS.md`, which
puts a locally built agent into a clone of the image, also replaces the boot script in the clone, since the new
agent refuses the old script's `--ip`. The pin of warden does not move.

### Which agent meets which launcher

| Launcher | Agent | Result |
|---|---|---|
| vz's image today | the one inside it, old | As today: `--ip` passed and unused |
| vz's new boot script | the old one, which vz still carries | Works: on macOS the old agent never uses `--ip` |
| vz after a later move of its pin | new | Works. `image prepare` installs script and agent together, so an image never mixes them |
| vz's old boot script | new | Stops, naming `--ip`. Only by putting an agent into an image by hand: case 13 |
| Every other driver, any release | old or new | Works: they pass `--gateway`, `--workdir` and `--hold` only |

warden sends exclusive to Linux guests and append to the others, so none of its builds meets INIT-23's error.
A released driver keeps its old agent, and the old behaviour, until it moves its pin.

### Merge order

buildwarden-specs, then buildwarden, whose pins name a commit of the first. The specs pull request is merged
with a merge commit, or that commit is lost to its trunk. buildwarden-driver-vz merges at any time.

**Tags, Jeff's, at the next round of specs releases, not before:** `conformance/v0.3.0-dev.11` first, then
`bootstrap-config/v0.2.0-dev.6` and `executor-initialize/v0.2.0-dev.1`, or the final versions at the landing.
buildwarden's pins move to them before the program lands, as `check-pins` refuses a commit on `main`.

## What a user sees

A failed setup shows its line in the build's output, then `build exited with code 1`. Today only the guest's
console has the line, and the build says that the environment exited before the build completed. If the relay
itself was never reached, or the agent refused its arguments, it stays as it is today. The exit status of the agent
stays 1.

Lines that are new, after `warden-io: `:

| When | Line |
|---|---|
| No gateway | `network config: no gateway: pass --gateway=<address> or set WARDEN_GATEWAY` |
| Bad gateway | `network config: --gateway "<value>" is not an IPv4 address` |
| `--ip` on Linux or macOS | `network config: --ip is for Windows guests only: remove it` |
| Bad build address on Windows | `network config: --ip "<value>" is not an IPv4 address, alone or with its prefix length` (or `WARDEN_IP`) |
| `WARDEN_IP` on Linux or macOS | `network config: WARDEN_IP is for Windows guests only: unset it` |
| Unknown argument | `initialize: unknown argument "<argument>"` |
| Flag with no value | `initialize: --<flag> needs a value` |
| macOS or Windows network step | `network config: <file or setting>: <what failed>` |
| Exclusive on macOS or Windows | `setup: CA install: exclusive trust is not supported on <macOS or Windows> guests: use append` |
| Certificate not installed | `setup: CA install: <tool or file>: <what failed>` |
| Config not read strictly | `setup: bootstrap config: <what is wrong, with the member's name>` |

The "(continuing)", "(expected)" and "applying append" lines go.

**Builds that pass today and will stop**, once their driver carries the new agent:

- Linux: an image whose `ENV` sets `WARDEN_IP`. Nothing in BuildWarden sets it.
- macOS: a guest where the keychain, the resolver files or the DNS setting could not be changed.
- Windows: a guest where the hosts file, a live interface's DNS or the root store could not be changed.
- Another producer than warden that sends `append` to a Linux guest whose `update-ca-certificates` is there and
  fails, or that relies on the loose reading of the config.
- Anyone's own launcher that passes an unknown flag, passes no gateway, or asks for exclusive on macOS or
  Windows.

A Linux image without `update-ca-certificates`, or without any certificates, builds as before under exclusive,
which is what warden sends to Linux guests.

**Builds that fail today and will pass:** on Red Hat style systems, one that upgrades or reinstalls
`ca-certificates`.

**A path that goes:** on Enterprise Linux 9 and 10 the build's CA variables name `/etc/pki/tls/certs/ca-bundle.crt`,
and `/etc/ssl/certs/ca-certificates.crt`, which only the old agent made there, is gone. A script that has that path
in it, and not the variable, passes today and will not.

`warden-io trust` installs through the same code, so it too fails where it used to continue.

## Defaults and fallbacks

- `WARDEN_GATEWAY` when `--gateway` is absent, and `WARDEN_IP` when `--ip` is, on Windows: kept.
- The config absent (`404`) or empty, or `trust` absent, `null` or empty: `append`. Kept.
- Linux append without `update-ca-certificates`: the first of the three system bundles that exists. Kept, named
  in INIT-20.
- macOS: the certificate is also appended to `/etc/ssl/cert.pem`, for programs that read it. Kept; it no longer
  stands in for the keychain.
- Removed: the health check by name with no gateway; `append` in place of exclusive; going on after a failure.
- The suite's `binary` and `runtime` have no default. `make conformance` with no `TARGETS` includes `warden-io`
  on Linux and so needs docker there.

## Security

It touches the guest's system trust, inside the build environment. The boundary that isolates a build is the
relay and the driver's network, and neither changes. The change tightens:

- Enterprise Linux 10 today accepts a public root right after an exclusive setup, because OpenSSL there reads
  `/etc/pki/tls/certs`, which the agent leaves alone. Decision 5 closes it.
- No build runs with trust or network half set up.
- The two reports of INIT-43 use paths that every build script can already call, and carry only the agent's own
  error line. The relay gains nothing.
- The macOS authorization is opened for one command, in a throwaway guest, by root, and put back.

## Tests

| Use case | What proves it |
|---|---|
| 1, a failed step stops and is named | Suite: the certificate, config, trust store or script refused or broken; the resolver or a bundle not writable; no gateway; unknown argument; `--ip`. Each: the line, status 1, and no script run; and, but for a refused argument, the completion with code 1. Go tests of the macOS and Windows steps, with their commands replaced |
| 2, exclusive | Suite, on all five guests: only the relay's certificate is accepted after `initialize`, after a reinstall of the certificates package and after the system's update tool. On Enterprise Linux 9 and 10 and Fedora also: an authority the build adds, either way, is trusted beside it, as is one of the image's from the next update, and none of the distribution's is; it fails for an agent that forbids the first and for one that lets the last back. On Debian and Alpine also: the hook restores every file, not `/etc/ssl/certs` alone, and writes through relative links whatever directory it runs in. On Debian also: a link into a read-only store is replaced. Go tests for the error on macOS and Windows |
| 3, someone else's agent | Suite against the model agent: each planted fault fails the cases of its requirement, and no other fault passes |

Also: images with neither certificates nor `update-ca-certificates` still build; `check-pins` accepts a commit
for a program trunk and refuses it for `main`; vz's boot script has no `--ip`.

Linux needs no VM: the driver decides how the agent arrives, not what it does. Native cases, one unattended
round per host:

- **macos-any**: the five commands of `testing.md`, "macOS", in buildwarden.
- **macos-vz**, on clones of the active image, without `sudo`:
  1. `make build`, `make test`, `make lint` in buildwarden-driver-vz.
  2. A build with the new boot script and the agent the driver carries now passes.
  3. A build with the new boot script and the agent of this item's buildwarden branch passes, and its script
     reaches an HTTPS server through the system's trust with the certificate variables unset.
  4. The same with the trust step made to fail: the build stops and its output names the step.
- **windows-hyperv**, with the driver built in a scratch folder on this item's buildwarden branch, not
  committed:
  1. A build passes; the certificate is in the machine's Root store, and the hosts file has no added empty line.
  2. The same with the hosts file made unwritable: the build stops and its output names the step.

Case 3 on macos-vz decides something no record settles: today's agent logs the failure of its keychain step as
"expected". If the step cannot be made to work on the current macOS guest, the builder asks Jeff; it does not
bring back going on without it.
