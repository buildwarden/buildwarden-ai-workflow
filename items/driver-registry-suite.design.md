# A suite for the driver registry: design

One repository, `buildwarden/buildwarden-specs`, on `program/componentization`: the harness
(`conformance/`) gains two roles, and `driver-registry/` gains its suite and its one rule change.
One PR.

## Decisions

1. **As the brief says.** The suite checks a registry, given as a directory or an `https` base, and
   a client, `warden` being the first. The specification changes in one requirement, REG-32: a
   pre-release client may pick a pre-release driver when no version is named; a released client
   still does not. No other requirement changes; the informative text that says the specification
   has no suite (Scope and roles, Conformance) is rewritten to describe the suite.
2. **REG-32 reads, after the change:** "The *newest* entry of a driver for a host platform, as a
   client understands it, is the one of highest precedence among the entries that have that
   `host`, are not yanked, and share at least one `spec_version` with the versions of the driver
   contract the client speaks, and that have no pre-release in their `version` when the client's
   own version has none. A client whose own version has a pre-release MAY count the entries that
   have one as well." Its first and last sentences stay as they are. MAY, as Jeff's word was "may
   pick".
3. **Two new roles of the harness, `registry` and `client`,** in `target.Roles` and in `runner.Case`'s
   `Role`. Both are files and commands, not running components: neither has a `launcher`, as a
   `release` has none.
4. **A registry target names its base, and the suite reads only the registry's own files.** It
   never fetches what a `location` names, and runs nothing it reads. Why: a registry's driver
   files can name hundreds of entries whose files are large and elsewhere, and the use case is an
   operator checking the files they are about to publish. REG-25 is checked in form (`sha256:` and
   64 lowercase hex digits), not against the file.
5. **A client is driven as a command: "fetch this driver, from these registries, into this
   directory".** The target gives the two command lines (with and without a version) and their
   environment; the harness judges each run by its exit status, what it left in the directory, the
   requests the client made of the harness's `https` origin, and the client's output. This needs
   nothing of a client beyond what REG-1 to REG-44 already ask, and nothing of `warden` beyond
   `warden driver install`, so the specification gains no test interface (decision 1).
6. **Each client case makes its own registries, fresh**: a directory under the run's temporary
   directory, or a path of the harness's own `https` origin on `127.0.0.1` with a CA made for the
   run, never reused by another case. So a client's cache (REG-37) cannot carry one case's files
   into another, and nothing a case serves reaches the network.
7. **The driver files the harness serves are stand-in drivers made from the command's own
   executable**, one distinct file per entry, each answering the driver contract's `describe`
   (buildwarden/buildwarden `specs/driver-contract/v1.md`, the commit named in the stand-in's
   package comment) with its entry's statement, and the contract's required members beside it.
   Each stand-in reports every run of itself to the harness. So a run needs no Go toolchain,
   REG-28 can be checked, and REG-26's "before it runs or keeps them" is observed, not assumed.
   Each file must run on its host as it is (on darwin/arm64 the linker's signature must stay
   valid). How the statement and the report address get into the file is the builder's.
8. **What a client is checked to do, per requirement,** is in the case's comment; what a case
   does not check of a requirement it cites is said in the document's Conformance section. The
   requirements no case checks stay in `not-machine-checked.txt` with a reason: REG-21 (a client
   reports a missing program when selecting, which this command does not drive), REG-22 (what a
   location names is not read, decision 4), REG-30 and REG-31 (they hold over time, and the suite
   reads the files once), REG-37 (a MAY, and how long a copy is kept is the client's).
9. **A requirement whose words are "naming" or "show" is checked by the client's output
   containing the named thing**: the base (REG-1), the entry's location and both digests (REG-26),
   the member (REG-28), the reason (REG-33), the file's place (REG-38).
10. **The harness's model client and fixture registries, for `go test` only**, as the release
    fixture is: a client written from the document, run as a client target is, and faulty ones,
    each held to failing the case that looks for its fault; a good fixture registry in both forms,
    and faulty ones likewise.

## How it works

**A registry run**, `bw-conformance-driver-registry run -target registry.toml`:

    base := [registry] base (a path relative to the target file's directory, or an https URL)
    read drivers.json; for each name, read drivers/<name>.json   (bounded time per file)
    over https also GET relays.json, which must answer 404; in a directory, neither relays.json
      nor relays/ exists (REG-6)
    each case checks its requirements over what was read: the schemas, then what a schema cannot
      say (REG-7's order, REG-8 both ways in a directory and names-to-files over https, REG-11's
      names, REG-12, REG-14's semver, REG-23's forms, REG-25's form, REG-42 and REG-43's sizes)

**A client run**, `run -target client.toml`, on a host its `os` names:

    for each client case:
        make the case's registries (decision 6) and its stand-in files (decision 7)
        for each step of the case:
            fill the placeholders; run fetch, or fetch_version, in a fresh empty working directory,
              with exactly the target's env and the variables pass_env names
            observe: exit status (0 is done, any other is a refusal), the files under {dir} that
              are stand-ins and which, the requests the origin received, the stand-ins' runs,
              the client's stdout and stderr
        judge: e.g. REG-32 - entries of several hosts, yanked, pre-release and of other contract
          versions; a released client keeps exactly the newest released one, a pre-release
          client that or the newest of all

The cases cover the client's half of Conformance: REG-1 to REG-6, REG-9, REG-13, REG-24, REG-26 to
REG-28, REG-32 to REG-36, REG-38 to REG-42 and REG-44. A case that needs two registries or a time
bound says so in `Applies`, by what the target declares; every client is checked over both a
directory and `https`, since REG-1 requires both.

## What a user sees

**A registry target** (TOML, as every target file; a key the format does not name is an error):

    role = "registry"
    [registry]
    base = "path" | "https://..."     required: the registry's base, REG-1

No `os`, no `launcher`.

**A client target:**

    role = "client"
    os   = ["linux", "darwin", "windows"]                required, the hosts it runs on
    [client]
    fetch         = ["warden", "driver", "install", "{name}"]             required
    fetch_version = ["warden", "driver", "install", "{name}@{version}"]   required
    env           = { WARDEN_REGISTRIES = "{registries}", ... }           optional
    pass_env      = ["PATH"]                                              optional
    separator     = ","          optional: how {registries} joins several bases
    spec_version  = [1]          required: the driver contract versions the client speaks
    prerelease    = false        optional: the client's own version has a pre-release
    timeout       = "30s"        optional: the client's bound on a registry file (REG-44)

Placeholders, in `fetch`, `fetch_version` and `env`: `{name}`, `{version}` (in `fetch_version`
alone), `{registries}` (the case's bases, in order), `{dir}` (a fresh directory; the client keeps
what it fetches under it), `{ca}` (the path of a PEM file of the CA of the harness's `https`
origin; the client must trust it for that run). Each of `{name}`, `{registries}`, `{dir}` and
`{ca}` must appear in `fetch` or `env`, and in `fetch_version` or `env`, and `{version}` in
`fetch_version`; a file that leaves one out is an error that names it.

**Errors.** A target file's errors exit 1, as `target.Read`'s do today:

- `<file>: [client] <fetch|fetch_version> and env hold no {<placeholder>}`
- `<file>: [client] timeout <d> is not below a case's limit of 2m0s`

A case fails, and the run goes on, when a base it made contains the target's separator:
`{registries}: the base <base> contains the separator "<sep>"`.

**The command** keeps its form and exit codes. `requirements` now names cases for the
requirements above, and `version` is unchanged. A case is `n/a` with these reasons: "the target
names no separator, so the client takes one registry" (REG-35, REG-36, REG-41) and "the target
declares no timeout" (REG-44).

**The document**: REG-32 (decision 2); Scope and roles and Conformance describe the suite, and
what each partly checked requirement's case leaves out. The README: the roles in Conventions,
the two target formats, the harness's two new models; its line "driver-registry has none either"
goes. `CHANGELOG.md` of `driver-registry/` and of `conformance/` each gain their change under the
version `make check-release PROGRAM=1` requires.

## Defaults and fallbacks

- A relative `[registry] base` is relative to the target file's directory, as a release's
  `source` is.
- `[registry]` over `https` trusts the host's roots, with no option and no fallback; the harness
  bounds each file's read by a constant of its own (a constant of the mechanism).
- `[client] separator` absent: the client takes one registry, and the cases that need two are
  `n/a`.
- `[client] prerelease` absent: `false`, a released client, held to the released half of REG-32.
  A pre-release client declared released fails the REG-32 case if it picks a pre-release; it is
  reported, not excused.
- `[client] timeout` absent: the REG-44 case is `n/a`. Present, it must be below `CaseLimit`.
- A client command run is bounded by the case's limit, as every case is; a hanging client fails
  the case.
- `env` absent: the client gets the variables `pass_env` names and nothing else.

## Security

The suite runs, on the tester's host, the client program its target names and stand-ins made of
its own executable; it runs nothing it reads from a registry. A registry run reads files only.
The `https` origin listens on `127.0.0.1` alone, its CA's key stays in the harness's memory and
only the certificate is written, to `{ca}`, for the client run that is given it. No part of
BuildWarden's boundaries changes. The REG-32 change lets a pre-release client install a
pre-release driver unasked from the registries its operator configured, which it trusts already.

## Tests

- `go test` of `driver-registry/`: the registry cases against the good fixture registry, as a
  directory and over the harness's `https` origin; each faulty fixture fails the case for its
  fault (an unsorted `names`, a name without a file, a file without a name, a BOM, two entries of
  one version and host, a bad location form, a bad digest form, a file over 4 MiB, a `relays.json`).
- `go test`: the client cases against the model client declared released and declared
  pre-release, with one and with several registries; each faulty client fails the case for its
  fault (picks a pre-release, a yanked entry or another host's; follows a redirect to `http`;
  moves on after an error or a 500; reads a later registry's file of an owned name; runs or keeps
  a file whose digest differs; accepts a mismatched statement; uses the good entries of a refused
  file; waits on a stalled file past its bound).
- The stand-in: built for the six platforms of the release workflow; the Linux one run by the
  tests above.
- `conformance/target`: the two formats, each error above, a key it does not name.
- The coverage check: every REG requirement cited by a case or listed, as `make check` holds
  today; `make check-release PROGRAM=1`.
- No host is named. The first run of the client cases on darwin and windows is driver-install's
  native validation, against `warden`.
