# relay-claim-attempt-timeout

## What and why

On windows-hyperv a build's relay is ready about 2.5 s after its VM is made and is claimed about 1.5 s
after a connection reaches it, yet builds waited ~62 s (2 of 3) between the two
(`evidence/research/relay-claim-wait-windows-hyperv-20261218.md`). Most of that was the host's ARP entry
for the relay's address, which relay-init-announce-address fixes. What is left after that fix, ~4.5 s, is
warden's own: the collector tunnel's dial that went out before the relay was up waits out its 5 s timeout
before the retry, and the claim POST has a 60 s client timeout, while a request that may have reached the
relay cannot be resent (a second claim is refused 409). There is also no way to ask a relay whether it is
ready short of claiming it, and its startup times reach only its serial console.

This item bounds the dials, adds an unauthenticated readiness answer on the claim port, claims once, and
carries the relay's startup times to the collector.

## Decided by Jeff

- 2026-12-18, the shape of the claim retry: "instead of a 60s http timeout, a shorter timeout (1s) but
  then is retried every second up to 120 seconds"; refined in the sitting to bound the connect and not the
  answer, since a resent claim is refused.
- 2026-12-18: "allow for a health-check on its claim port (i.e. a GET/HEAD that simply responds OK instead
  of a POST with claimant config)".
- 2026-12-18: the relay's startup timings should reach what it sends the collector (his "timings/performance
  data in its logs it sends to the collector on startup").
- 2026-12-18: priority 2, after relay-init-announce-address; option 2 of the sitting (bounded dials,
  /healthz, one claim, timings in /v1/ready) and kind scoped: "Yes, both of these look good and we've done
  the scoping here now".
- q1, 2026-12-18: "1b, 2b, 3a, 4a", and "implement it in the Rust version first and then have the drivers adopt it afterwards"; "the warden part split into a later item leaving this as the specs + Rust Relay". A claimant refuses a relay whose /healthz does not answer 200; the claim keeps following the proxy environment (N31 stays); the relay's work entry is after the specification's; doctor gains no check. The brief was narrowed to specs and buildwarden/buildwarden-relay in the same sitting, and warden's side became the idea relay-claim-warden-adoption.
- 2026-12-18: held until the program ends, "since we have the scoped fix for the windows slowness on startup (ARP broadcasting). It can happen after the program"; no native host, "It no longer needs Windows as the validation host with the ARP broadcasting fix, so none".
- 2026-12-27: q1's 2b is replaced: the claim, and so the health check, never follows the proxy environment
  (`proxy-bypasses-relay`). N31 goes there.

## Decided without Jeff

- Attempts a second apart, as Jeff's "retried every second", for a failed connect and for the health
  check; only the health check is tried again after its connection was made, since it is idempotent.
- A health check's answer is bounded at 2 s, so a connection accepted with nothing behind it moves on to
  the next attempt; the tunnel's 15 s and the claim's 60 s are today's answer bounds, kept, and the claim's
  60 s also covers the relay's ready, which the relay sends before it answers.
- The startup times are durations on the relay's own clock, `since` its kernel's boot (vm mode) or its
  own start (host, container): a VM's wall clock need not agree with the host's. "init ready" is the
  relay process's start, which the init begins right after its `ready` line.
- The ready body is a MAY (new COLLIN-38), and a collector answers 200 whatever the body: a relay that
  predates it, the Rust relay among them, stays conformant.
- The health answer is served while a claim is being processed too, and answers another method 405 `GET
  or HEAD only`, as the claim endpoints answer theirs.
- The disk collector prints the times with `--verbose` and stores them nowhere; it reads at most 4 KiB.
