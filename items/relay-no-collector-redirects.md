# The relay follows no redirect from the collector

## What and why

Filed 2026-12-09 from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden (the cut-over's step 11), on Jeff's word.

A relay feature, not tied to an implementation: the relay follows no redirect from the
collector on inputs, signals or outputs (COLLIN-28, COLLOUT-25, RELAY-07). From
observation N13: the Go relay's collector client (`relay/collector_client.go`
`newCollectorClient`) has no `CheckRedirect`, so it follows up to ten redirects, keeping its
token on the same host. No relay case in buildwarden-specs answers 3xx; the harness's
reference relay already follows none (`conformance/relay/transport.go` `noRedirect`).

## Decided by Jeff

- 2026-12-09: the Rust relay will be the authoritative implementation, so work on the Go relay is
  on indefinite hold, unless the Go relay is still in use after the componentization
  program for some unforeseen reason. N13 is kept in spirit, since it applies to the Rust
  relay equally: an unscoped relay feature that does not specify the implementation.
