# relay-claim-attempt-timeout: design

warden reaches a relay's claim port with connects bounded at 1 s, asks it `GET /healthz`
until it answers, and then opens the tunnel and sends the claim once each. The relay
answers that health check, unauthenticated, until it is claimed, and sends its startup
times in the body of `POST /v1/ready`, which warden prints with `--verbose`. Read at
buildwarden's `origin/program/componentization` (27673026, relay-init-announce-address
merged) and buildwarden-specs' (e074600).

## Decisions

1. **The brief's approach, unchanged.** "Option 2 of the sitting. warden (relaycfg, as
   driver/session.go and the suite's claimant use it) bounds every dial to the relay's
   claim port at 1 s and retries until an overall deadline of about 120 s, polling a new
   unauthenticated GET (and HEAD) /healthz on :8301 that answers 200 ok before the claim,
   as the collector's /healthz does. Once it answers, the tunnel is opened and the claim
   POST sent once, each with a generous answer timeout and never resent after the request
   may have reached the relay. The relay records its startup times (init ready,
   listening, claimed) and sends them in the body of its POST /v1/ready to the
   collector; warden prints them with --verbose. The relay-claim specification in
   buildwarden-specs gains the health answer and its conformance cases (a seam: Jeff's
   design review is owed); the ready body's documented form gains the times."
2. **A failed connect is tried again; a sent request is not, the health check apart.**
   Every connection warden makes to the claim port (the health check, the tunnel, the
   claim) has its connect bounded at 1 s, and a connect that fails (refused, timed out,
   unreachable) is tried again, attempts starting a second apart, until the readiness
   deadline. Only the health check is also tried again after its connection was made
   (closed with no answer, or no answer in time): it is idempotent. The tunnel request
   and the claim, once written, are final: an error after that fails the claim with what
   was seen. Why: once the first reached the relay, a resent tunnel is refused `409
   tunnel already open` and a resent claim `409 already claimed`; today's retry of a
   connection closed before an answer (a forwarded port with nothing behind it yet)
   becomes the health check's.
3. **The health check gates the claim.** warden asks `GET /healthz`, with no
   `Authorization`, until it gets an HTTP answer. A `200` is a relay ready to be
   claimed. Any other HTTP answer is a relay that predates the health check: warden goes
   on to the tunnel and the claim as after a `200`, and says so with `--verbose`
   (asked, q1.1). Why: a relay from another source or an older release (the operator's
   relay source, a Hyper-V boot disk not yet rebuilt, the Rust relay) answers `404`, and
   any HTTP answer already shows it serves its claim port.
4. **The relay's health answer**, in `relaycfg.Serve`, every mode: `GET /healthz`, `200`
   `text/plain` with the body `ok` and a line feed, as the collector's `/healthz`;
   `HEAD /healthz`, `200` and no body; any other method, `405` with the body `GET or
   HEAD only`. It looks at no token, reads no body, takes and changes no claim state, and
   is answered while a claim is being processed too. It ends with the listener, which
   closes once a claim is answered `200` (CLAIM-47): a probe is then refused.
5. **The claimant dials the relay itself** (asked, q1.2): the health check, the tunnel
   and the claim connect to the relay's address directly and never through the proxy the
   environment names. Why: the 1 s bound must bound the connect to the relay, not to a
   proxy; and today the claim, which carries the claim token and the collector token,
   goes through `HTTP_PROXY` to a relay whose address is not a loopback one
   (relay-claim's N31), which CLAIM-1 and CLAIM-17 do not allow. N31 and CLAIM-17's
   parenthesis about it are removed from the specification.
6. **The relay's startup times** are the body of its `POST /v1/ready`, with
   `Content-Type: application/json`:

   ```json
   {"since": "boot", "started_ms": 321, "listening_ms": 350, "claimed_ms": 4810}
   ```

   - `since`: `boot`, the times count from the boot of the kernel the relay runs on,
     which a vm-mode relay sends; `start`, from the relay process's own start, which a
     host-mode or container-mode relay sends, whose kernel is the host's or the
     runtime's; `started_ms` is then 0.
   - `started_ms`: the relay process started; in a relay VM that is just after its
     init's `ready` line, the brief's "init ready".
   - `listening_ms`: its claim endpoint accepts connections.
   - `claimed_ms`: it began processing the claim it then answers (CLAIM-46, its headers
     read).

   Whole milliseconds, on one clock of the relay's. Why: durations on the relay's own
   clock are exact whatever its wall clock says, and a VM's clock need not agree with
   the host's. The times go to the collector only: never into the ledger (GLOBAL-12) or
   the build's outputs.
7. **The ready body is optional in the specification.** collector-inputs gains COLLIN-38:
   a relay MAY send its startup times as the body of `POST /v1/ready`, a JSON object
   that validates against a new `v1.ready.schema.json`. COLLIN-31 allows no body or
   that one; COLLIN-21 requires a collector to answer `200` whatever the body and to
   ignore members it does not know. The Limits sentence on the kit's session gets the
   new numbers. Why: a relay that predates it, the Rust relay among them, stays
   conformant, and no collector fails a ready for its body.
8. **The disk collector reads the times** and prints them with `--verbose`, in one line
   ("What a user sees"). A body it cannot read is said in that line and is never a
   failure. It writes them nowhere else.
9. **The relay-claim specification** gains the health answer:
   - CLAIM-56: while it accepts connections on the claim endpoint, the relay MUST answer
     `GET /healthz` and `HEAD /healthz` as decision 4, whatever the request's
     `Authorization` holds or without one;
   - CLAIM-57: a health request consumes and changes nothing: the relay answers the
     tunnel and the claim afterwards as if it had not been made, and answers it while a
     claim is being processed;
   - CLAIM-58: any other method on `/healthz`, `405` and `GET or HEAD only`;
   - CLAIM-59: a claimant MAY ask it before it opens the tunnel, a `200` meaning a relay
     ready to be claimed, and SHOULD NOT send its claim token on it.

   CLAIM-42's order is that of the two `POST` endpoints; the Errors table gains the
   `405`; "What is not part of the protocol", Scope and roles, and CLAIM-3's sentence on
   the reference claimant are rewritten to match; Conformance lists the new
   requirements. CLAIM-3 itself is unchanged.
10. **The harness answers it.** `conformance/relay`, as the relay under test and as the
    recorder that tests a claimant, answers `/healthz` by CLAIM-56 to CLAIM-58 and sends
    the startup times in its ready; the claimant cases accept a health request before
    the tunnel.
11. **The specification merges first.** buildwarden pins `relay-claim`,
    `collector-inputs` and the harness at the pre-releases tagged when the specifications
    merge (`make pin-specs`), so that its `make conformance` runs the new cases against
    the Go relay and the disk collector. The buildwarden work entry should name the
    specs entry in `after` (asked, q1.3).
12. **No doctor check** (asked, q1.4). doctor starts no relay, so it has none to ask; the
    health answer and relaycfg's health check are what a driver or doctor that holds a
    waiting relay uses (use case 2).
13. **The documents in the same change:** relaycfg's package doc; `overview.md`'s
    `ClaimRelay` and relay pseudocode (FLOW-15); `specs/driver-contract/v1.md`'s
    orchestration step 6 (its "at most 90 s"); `cli.md`'s `--verbose` row (UX-01);
    `tools/relay-vm/README.md`, which names the health check for an orchestrator other
    than warden.

## How it works

**buildwarden/buildwarden-specs**, `feat/relay-claim-attempt-timeout`:
`relay-claim/v1.md` and its cases (decision 9), `collector-inputs/v1.md`,
`v1.ready.schema.json`, `v1.openapi.json` and their cases (decision 7), the harness
(decision 10), each directory's `CHANGELOG.md` and `go.mod` as the repository's README
gives them.

**buildwarden/buildwarden**, `feat/relay-claim-attempt-timeout`:

```
Session.ClaimRelay(addr, claim token, ...):            # warden, cmd/collector
    ready-by := now + 120 s
    health check, until ready-by:
        attempts a second apart: connect (1 s), GET /healthz with no token,
            its answer within 2 s
        connect failed, closed or no answer -> the next attempt
        200 -> ready; another status -> ready, the relay predates it (q1.1)
        ready-by passed -> error, naming the attempts and the last error
    verbose: the readiness line
    tunnel: connect (1 s; a failed connect again a second apart until ready-by),
        POST /v1/tunnel once; its 101 within 15 s, else error, not resent
    serve the collector on the tunnel (as today)
    claim: connect as the tunnel's, POST /v1/claim once; its answer, then the
        relay's ready, within 60 s of sending it, else error, not resent
        a refused unknown field -> Fixable(oldRelayFix) (as today)
    write ca.cert.pem (as today)
conformance/driver's claimant: the same steps, through relaycfg

relay (cmd/relay):
    started := now (vm: the kernel's uptime, since boot; else since start)
    listen on the claim address -> listening
    relaycfg.Serve:
        /healthz: GET, HEAD -> 200 "ok\n" (HEAD no body); else 405
        /v1/tunnel, /v1/claim as today; a claim taken -> claimed
    the mode's step, relay.Start(... the three times) -> POST /v1/ready {times}

collector, POST /v1/ready: 200 whatever the body; times read -> the verbose line
```

**Merge order:** buildwarden-specs first; then buildwarden, pinned at the pre-releases
its merge tagged.

## What a user sees

- **The claim port** (`:8301`) answers `GET` and `HEAD /healthz` until the claim
  (decision 4), and `405` to another method there.
- **`POST /v1/ready`** carries the startup times (decision 6).
- **`--verbose`** (`build`, `shell`; each line after `[warden] `):

  ```
  relay 192.168.250.2:8301: ready to claim after 0.912 s (2 attempts)
  relay 192.168.250.2:8301: ready to claim after 0.912 s (2 attempts); it predates the health check (HTTP 404)
  collector: ready; relay times since its boot: started 0.321 s, listening 0.350 s, claimed 1.204 s
  collector: ready; relay times since its start: started 0.000 s, listening 0.012 s, claimed 0.850 s
  collector: ready; relay times not read: <reason>
  ```

  The second line instead of the first for a relay that predates the health check
  (q1.1); `collector: ready` alone, as today, for a ready with no body.
- **Errors** (changed; each after the wrapping it has today):

  ```
  connecting to relay: relaycfg: relay at <addr> did not answer its health check within 2m0s (<n> attempts; last error: <error>)
  connecting to relay: relaycfg: tunnel to relay at <addr>: <error>
  claiming relay: relaycfg: claim to relay at <addr>: <error>
  claiming relay: relaycfg: relay at <addr> did not answer the claim within 1m0s
  relay was claimed but never reported ready
  ```

  The first replaces `relay at <addr> never accepted the tunnel: ...`; the last is
  today's, now at the end of the claim's 60 s.
- No flag, configuration key or exit code changes.

## Defaults and fallbacks

| What | Value | Today |
|---|---|---|
| A connect to the claim port (health check, tunnel, claim) | 1 s | tunnel 5 s; claim within its 60 s |
| Attempts after a failed connect, and of the health check | a second apart | 250 ms after each failure |
| The wait for the relay to be ready (`driver.ClaimTimeout`) | 120 s from the claim's start | 90 s for tunnel, claim and ready |
| A health check's answer | 2 s, then the next attempt | none |
| The tunnel's `101` | 15 s, not resent | 15 s, retried |
| The claim's answer, then the relay's ready | 60 s from sending it, not resent | 60 s, retried; ready within the 90 s |
| A relay that predates the health check | claimed, said with `--verbose` (q1.1) | none |
| The proxy the environment names | not used for the claim port (q1.2) | used for the claim |
| The relay's `since` | `boot` in vm mode, `start` in host and container modes | none |
| The ready body the disk collector reads | at most 4 KiB; more is "not read" | no body |

## Security

The item touches the claim endpoint, the relay's one unauthenticated surface before its
claim. The health answer adds an endpoint that needs no token: it says only `ok`, which a
`401` to any request there already tells (the brief's alternatives); it takes no lock,
reads no body and changes nothing, so it cannot hold, spend or claim the relay, and the
token check and CLAIM-42's order are unchanged for the two `POST` endpoints. It is
reachable only where the claim port is: from the host, and on Hyper-V's shared NAT from
another relay, which can already reach `:8301`. The build environment never reaches it
(vm: the init drops `:8301` on the build interface; container: the build's rules allow
the relay's 53, 80, 443 and 8300 alone; host: the netstack serves no claim port), and it
ends with the claim's listener. The claimant sends no token on it. Not resending the
claim removes a second claim on a relay that is processing the first. Dialing the relay
directly keeps the claim token and the collector token off a proxy (q1.2). The startup
times carry no secret and go only to the collector over the session's authenticated
channel, never into the signed ledger.

## Tests

**buildwarden-specs** (each suite's in-process `go test` against the harness's relay and
collector, and the cases):

- relay-claim, relay: before the claim, `GET /healthz` is `200`, `text/plain`, `ok\n`,
  with no `Authorization` and with a wrong token on a relay started with one (CLAIM-56);
  `HEAD` is `200` with no body (CLAIM-56); `POST`, `PUT` and `DELETE` are `405 GET or
  HEAD only` (CLAIM-58); after several health requests the tunnel's `101` and the claim's
  `200` come as usual (CLAIM-57); after the claim's `200` no health request is answered
  `200` (CLAIM-47, CLAIM-56).
- relay-claim, claimant: a health request, when the claimant sends one, carries no
  `Authorization` and comes before its tunnel (CLAIM-59); the existing claimant cases pass
  against a claimant that asks it (`cmd/collector`).
- collector-inputs: the relay's ready has no body, or a body that validates against
  `v1.ready.schema.json` with `application/json` (COLLIN-31, COLLIN-38); a collector
  answers `200` to a ready with the times and to one whose body is not JSON (COLLIN-21).

**buildwarden**:

- relaycfg: `Serve`'s health answers as above; the health check returns within one
  attempt of a relay that starts listening, abandons a connect that hangs at 1 s (a test
  dialer), takes a non-`200` answer as a relay that predates it, and ends at its deadline
  with the error; the tunnel and the claim, against a peer that reads the request and
  then closes or never answers, fail with that peer having seen one request.
- cmd/relay and relay: `since` by mode; `started_ms <= listening_ms <= claimed_ms`; the
  ready's body carries them.
- collector: a ready with the times, with no body and with a body that is not JSON: `200`
  each time, and the verbose line of each.
- driver: the session's verbose lines, in the formats above.
- `make conformance` at the new pins: relay-claim and collector-inputs against
  `relay-vm`, `relay-host` and `relay-container` (and `relay-oci` where root and a
  runtime are present), and `collector-disk`.

**windows-hyperv** (after `tools/relay-vm/hyperv/refresh-cache.sh` builds the relay boot
disk from the branch):

1. Five consecutive `warden build --verbose` of a one-line script: each succeeds, shows
   the readiness line without "predates", and the relay times since its boot; in each,
   `claimed` is at most 1.5 s after `listening` (use cases 1 and 3). The evidence is the
   five outputs.
