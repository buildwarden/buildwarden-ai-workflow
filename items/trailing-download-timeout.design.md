# Design: how long the relay waits for downloads when a build completes

## Decisions

1. The brief's approach, unchanged: one optional integer in the relay's claim, set from
   `[relay] trailing_download_timeout_seconds` in warden.toml. 0, the default, waits for nothing; a
   positive number is the most seconds to wait; -1 waits until all have closed; any other value is
   refused. The relay stops taking recordable requests at the completion, waits as the value says for
   the recorded exchanges in progress, then ends the ledger. warden sends the field only when it is
   not 0. Why: Jeff's brief.
2. The claim field has the setting's name, `trailing_download_timeout_seconds`, and is specified as
   a new requirement of `relay-claim`, CLAIM-57, beside CLAIM-55 (`build_timeout_seconds`), its
   precedent. Why: one name from warden.toml to the wire; the field belongs to the claim.
3. On the wire the field takes -1, 0 or a positive integer up to 9223372036854775807 (a signed 64-bit
   integer, what TOML and Go hold). 0 means the same as the field absent. Every other value (a
   number below -1 or above that, a fraction, a string, a boolean) is refused `400 invalid claim: `.
   Why: the setting's values and the field's are the same set; warden never sends 0 (CLAIM-20), and a
   relay that took it as an error would give one value two meanings.
4. "The recorded exchanges in progress" are every exchange whose open record the ledger holds when the
   build completes and whose close it does not: a proxied exchange (its request body or its response
   still moving), a served input (`cwd`, `/build-script`, `/bootstrap`) and an artifact being stored.
   A request whose open is not yet recorded at the completion is refused as today. Why: the brief's
   approach says recorded exchanges; one rule for all of them is simpler than a list of kinds.
5. The wait ends at the first of: every such exchange has ended (its close recorded), at once and not
   at the limit; the limit has passed; the ledger's stream has failed. Exchanges still in progress
   then are cut off as they are today (relay-close-lost-at-completion): their connection closes before
   the response's end, and the ledger holds their open but no close. Why: the default's behaviour and
   the waited case end the same way; no record is lost at the limit, since a close is recorded before
   the last bytes are sent.
6. While it waits, the relay sends the collector heartbeats on its beat as for an active build: the
   wait is the build's activity (`collector-inputs` COLLIN-30, `relay-guest-api` GUEST-20). Why: the
   executor stops its own heartbeats before `/exit`, and the kit's session fails a build after 30 s
   without one ("build guest unresponsive"), which would end any wait longer than about 25 s, and every
   wait of -1, before the relay does.
7. `/exit` and `POST /v1/complete` are answered after the wait, the ledger's end and the completion
   signal, as GUEST-21 orders them now, so the executor holds the build environment up through the
   wait. Nothing between gives up earlier: the reference executor's `/exit` request has no timeout of
   its own, and warden's only bound is `--timeout`, counted from the build's start, the wait included.
8. A relay that refuses the field as unknown (CLAIM-19), the Go relay that warden's bundled drivers
   run among them, fails the build before the build environment starts, with an error of its own that
   names the setting, as `[vm] upstream_allow`'s does. The claim is not made again without the field.
   Why: the brief has such a build fail with the relay's refusal, and the general "reinstall warden"
   fix is wrong for a relay that will never take the field.
9. The field is the orchestrator's (`driver-contract` DRV-43): warden adds it to the claim it makes
   for every driver; no driver supplies it, and the driver contract does not change. `cmd/collector`
   gains no flag for it.

## How it works

The specifications merge first, then the relay, then warden. One PR in each repository, on
`program/componentization`.

**buildwarden/buildwarden-specs** (`relay-claim`, `relay-guest-api`, `collector-inputs`, the
harness's claim model):

- `relay-claim`: CLAIM-57 states the field (Decisions 2, 3) and its refusal, and points to
  `relay-guest-api` for what the relay does with it. The fields table, the schema
  `v1.config.schema.json` (`"type": "integer", "minimum": -1`), the example claim, the Errors table
  (CLAIM-57 among the `invalid claim` rows) and Conformance list it. A Known divergence says the Go
  relay knows no such field and refuses it as unknown (CLAIM-19).
- `relay-guest-api`: a new requirement, GUEST-61, the wait at the completion (Decisions 4, 5), in
  Ordering; GUEST-21 and GUEST-39 say the ledger is ended after it; GUEST-55's "MUST NOT record
  anything more" excepts the rest of the exchanges GUEST-61 waits for; GUEST-20 counts the wait as
  activity (Decision 6).
- `collector-inputs`: COLLIN-30's "Activity is" adds the relay's wait at the completion
  (`relay-guest-api`, GUEST-61).
- The harness's relay claim model (`conformance/relay/claim.go`) knows the field and its values.
- Each directory's `CHANGELOG.md` adds the change under its next version; none is incompatible.

**buildwarden/buildwarden-relay** (`relay-core`):

```
claim:
    trailing = field absent or 0 -> no wait; n > 0 -> n s; -1 -> no limit; else 400 invalid claim
    log the wait (What a user sees)

completion (once, /exit or /v1/complete):
    close the gates                       # every new recordable request: 503 build complete, as today
    in_progress = exchanges with an open record and no close
    if in_progress and trailing is not "no wait":
        log the wait's start
        heartbeat as active while waiting
        wait until in_progress is empty, or trailing has passed, or the ledger stream fails
    abort what is still in progress       # cut off, as today
    log the wait's end, when there was one
    finish the ledger; send complete; answer /exit
```

The conformance pins move to the specifications' merged versions, and `docs/running.md` documents the
log lines. The differential run against the Go relay sends no such field and is unchanged.

**buildwarden/buildwarden** (`cmd/warden`, `driver`, `relaycfg`):

```
config load (every command):
    [relay] trailing_download_timeout_seconds: absent -> 0; an integer >= -1 -> it; else refuse
build, shell (every driver):
    when it is not 0: print the line (What a user sees); BuildRequest carries it
    ClaimRelay: relaycfg.Config sends it as trailing_download_timeout_seconds, omitted when 0
    a relay that refuses it as unknown -> the setting's own error (Decision 8), before the environment starts
doctor:
    prints the same line when it is not 0
```

`relaycfg.Serve`, the Go relay's side, is unchanged and goes on refusing the field as unknown. The
seams page and the conformance pins move to the specifications' merged versions; the guide and
`overview.md`'s pseudocode for the claim gain the setting (UX-01).

## What a user sees

**warden.toml**, `[relay]`, a new key in the configuration guide's reference block and a section of
its own:

```toml
trailing_download_timeout_seconds = 0 # When a build completes, how long the relay waits for
                           #   downloads still running before it ends the ledger:
                           #   0 = not at all (they are cut off), a number of seconds,
                           #   or -1 = until every one has ended (bounded only by
                           #   --timeout). No flag, no variable
```

The section says: a download that ends within the wait is recorded whole and the build gets all of
it; one still running at its end is cut off, and the ledger holds no close for it; a new request
after the completion is refused; uploads of artifacts in progress are waited for the same way; the
wait counts toward `--timeout`; with -1 and no `--timeout`, a download that never ends holds the
build open for ever; and which relays take the key: the relay of buildwarden/buildwarden-relay, from
the release that carries this item, and not the relay warden's bundled drivers run.

**Refusals as the file loads**, by every command, with the file's path as warden prints it:

```
[warden] ERROR: [relay] trailing_download_timeout_seconds in warden.toml: "30s" is not a whole number of seconds
  To fix: set it to 0 (no wait, the default), a number of seconds such as 30, or -1 to wait until every download has ended
[warden] ERROR: [relay] trailing_download_timeout_seconds in warden.toml: -5 is not 0, -1 or a positive number of seconds
  To fix: (the same)
```

The first is for any value that is not a TOML integer (a string, a float, a boolean); its value is
shown as the TOML decoder gives it, quoted when a string.

**Each build and `warden doctor`**, when the key is not 0 (doctor without the prefix):

```
[warden] At completion the relay waits up to 30s for downloads in progress ([relay] trailing_download_timeout_seconds in warden.toml)
[warden] At completion the relay waits for every download in progress to end, bounded only by --timeout ([relay] trailing_download_timeout_seconds in warden.toml)
```

**A relay that does not take the field** (Decision 8), exit status 1 as for any claim error:

```
[warden] ERROR: this driver's relay does not take [relay] trailing_download_timeout_seconds (<the relay's reply>)
  To fix: remove [relay] trailing_download_timeout_seconds from warden.toml, or set it to 0, for builds with this driver
```

**The relay's claim reply**: `400` `invalid claim: trailing_download_timeout_seconds is not -1, 0 or a
positive integer of seconds` (the spec fixes the prefix; the rest is the relay's, documented in
`docs/running.md`).

**The relay's log** (`docs/running.md`, "Log"):

- at the claim, one of: `wait at completion: none`, `wait at completion: up to <n>s`,
  `wait at completion: until every exchange in progress has ended`;
- at a completion that waits: `completion: waiting for <k> exchanges in progress`, then
  `completion: <j> exchanges ended, <m> cut off`, before the existing completion line.

Exit codes: none new. A build that `--timeout` ends during the wait exits 124 with the existing
message.

## Defaults and fallbacks

- `[relay] trailing_download_timeout_seconds` defaults to 0, no wait, as builds behave today. There is
  no flag and no environment variable.
- The claim field absent, or 0, is no wait (CLAIM-57).
- -1 has no limit of the relay's own; the only bound is warden's `--timeout`, when given.
- A relay that does not know the field: no fallback; the build stops (Decision 8).
- The kit's 30 s heartbeat silence is unchanged; the wait keeps heartbeats going (Decision 6).

## Security

The item touches the relay's completion and its ledger, a security boundary. The posture holds:
nothing new is recorded after the completion, since every request whose open was not recorded before
it is refused unrecorded; nothing reaches the build unrecorded, since a response's close is still
recorded before its last bytes are sent, and an exchange cut off at the wait's end gets no end; a
ledger-stream failure during the wait aborts every exchange in progress as it does now. What the
setting adds is a way for an upstream, or the build's own background process, to hold a build open:
the operator's choice, bounded by the value or by `--timeout`, and said in the guide for -1. The
field is validated before the claim is accepted, and the claim's other fields are unchanged.

## Tests

**buildwarden-specs** suites:

- `relay-claim`: a claim with the field -1, 0 and 30 is accepted; one with -2, 1.5, `"30"`, `true` and
  9223372036854775808 is refused `400 invalid claim: ` and leaves the relay claimable (CLAIM-57,
  CLAIM-48).
- `relay-guest-api`, against an origin whose response the case trickles:
  - the default: a download in progress at `/exit` is cut off; the build does not get its end, the
    ledger holds no close for it, and `/exit` is answered without waiting for it (use case 1);
  - a field of 2: a download that ends 1 s after `/exit` is received whole and recorded with its close,
    and `/exit` is answered after it; one that has not ended 2 s after is cut off, and `/exit` is
    answered then (use case 2);
  - -1: a download that ends 4 s after `/exit` is received whole and recorded (use case 3);
  - during a wait, a new request on another connection is answered `503`, unrecorded, and the exchange
    waited for is still recorded;
  - a wait with nothing in progress ends at once: `/exit` with the field 30 and no exchange open is
    answered within the time of one without it.
- `collector-inputs`: during a 6 s wait the collector receives heartbeats at most 2 s apart
  (COLLIN-30).

**buildwarden-relay**: unit tests in `relay-core` for the field's parsing, the wait's three ends
(drained, limit, ledger failure) and its heartbeats, and the log lines; the suites above in its
conformance run, against every target the gate runs.

**buildwarden**: config tests for each refusal message, and absent, 0, 30 and -1 loaded; the claim
body omits the field for 0 and carries 30 and -1; a stand-in relay that refuses the field as unknown
gives the setting's error and no second claim; the build's and doctor's line for 30 and -1; the Go
relay (`relaycfg.Serve`) still refuses the field as unknown.

Hosts: the item names none. buildwarden's profile owes `macos-any` its `make build` and `make test`;
there is no native case of the item's own.
