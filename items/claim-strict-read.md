# relay-claim: a lenient claim read becomes a MUST refuse

## What and why

Filed 2026-12-09 from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden (the cut-over's step 11), on Jeff's word.

Observation N7: the Go relay decodes the claim's body leniently (null as absent, names
folded in case and duplicated, trailing data, line breaks in base64,
`relaycfg/relaycfg.go:268`). seam-specs r2 accepted it for v0.1 (a21): CLAIM-18 and CLAIM-28
stay a MAY, and a later minor version of relay-claim narrows them to a MUST refuse once no
reference relies on it, which is after M6 retires the Go relay. The Rust relay's strict
read is M2's (noted on `m2-relay-core`); this is the buildwarden-specs version and its suite
cases. The other a21 narrowings could ride with it: BOOTCFG-14 (with
`executor-initialize-conformance`) and COLLIN-23 (with `disk-collector-lenient-completion`).

## Decided by Jeff

- 2026-12-09: a post-program idea, in buildwarden/buildwarden-specs. It could instead fold into
  M6's restatement of the relay rules.
