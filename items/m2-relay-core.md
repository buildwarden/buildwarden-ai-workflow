# M2: relay-core

## What and why

Saved for scoping. Notes for its scoping, from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden, attached 2026-12-09 on Jeff's word: what
relay-core must not repeat from the Go relay (seam-specs r2 gave these observations to M2).

## From the old loop's observations

- N7: read the claim body strictly (CLAIM-18; a21). The spec's narrowing to a MUST is
  `claim-strict-read`.
- N12: `http://cwd//` must not reach the collector as `GET /v1/context//`, which the disk
  collector redirects to the root's listing (COLLIN-12, -29); the suite checks dot segments
  only.
- N14: an input over the limit is an error, not cut at 2 GiB and served as the collector's
  200 (COLLIN-28).
- N15: bound a capture's name: an unbounded Host makes the collector answer 400 and loses
  the capture, or ends the tunnel (COLLOUT-16; `disk-collector-refusal-ends-session`).
- N20: record a response's header fields byte for byte as sent, the relay's own 502
  included (GUEST-44, -49; RELAY-02, restated at M6, when relay-guest-api's cases should
  assert that the record equals the reply).
- N25: close a refused artifact's exchange (413 or 500) in the ledger (GUEST-29); at M6,
  relay-guest-api's refusal cases should assert no exchange is left unclosed.
- N33: refuse an artifact from 2 GiB plus one byte, keeping GUEST-29's SHOULD; at M6,
  `artifactTooLarge` can tighten to it.
- Collector redirects (N13) are `relay-no-collector-redirects`, an unscoped relay feature.
- Before relay-core runs through collector-outputs, `ledgerfirst-handler-order` lands
  (it blocks this item).
- The specs harness has no VM-image launcher. Whichever of M2, M3 or seam 8's item first
  has a VM image and a CI that boots it builds it (seam-specs a6) and runs the relay suites
  against it, qemu first. The Go relay VM image itself need not be validated
  (`seam-specs-relay-suite-relay-vm`, closed at M6).
- M3 (not yet filed) builds the harness's macOS exec launcher (root for loopback aliases on
  53, 80 and 443) and runs the relay suites on macos-vz (`seam-specs-relay-suite-macos-host-mode`).
