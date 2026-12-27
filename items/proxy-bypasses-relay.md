# The executor and the claimant honour HTTP_PROXY

## What and why

The brief is in the item's file. Brief: https://claude.ai/artifact/7UV81DhQPU3AwRGixy395x. The findings behind it: https://claude.ai/artifact/QE95yAgHyGMjryAAXMZgRD.
It takes in `podman-proxy-env-in-build`, dropped the same day: podman's `--http-proxy`
defaults to true, so the build container inherits the host's proxy variables.

Filed 2026-12-09 from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden (the cut-over's step 11), on Jeff's word.

The relay is meant to be the build's one network path, but two clients use Go's default
transport, which honours `HTTP_PROXY`, `HTTPS_PROXY` and `NO_PROXY`:

- the executor, `cmd/warden-io` (observation N2): `http.Get` and `http.Post` in
  `main.go` and `initialize.go`, and clients with no `Transport`. With a proxy set, its
  requests, the gateway's included, go to the proxy and the proxy's reply is taken as the
  relay's. buildwarden-specs `executor-initialize/v1.md` records it as the one divergence its
  requirements do not allow, with a reproduction.
- the reference claimant, `relaycfg/relaycfg.go` `Claim` (observation N31):
  `&http.Client{Timeout: 60 * time.Second}`. With a proxy set and a relay not on loopback,
  the claim and its claim and collector tokens go to the proxy, and the CA in its reply is
  written to `<output>/ca.cert.pem`.

seam-specs r2 (a25) gave N2 to S2's item and N31 to K1. K1 (136be78) merged without it, and
S2 was folded into the relay-only M5 on 2026-12-03. The fix is small: a transport with
`Proxy: nil` for each, or for the claim the connection the tunnel already dials, with tests.

## Decided by Jeff

- 2026-12-09: after the program. He treats it as a bug more than anything else, so it does not
  break the freeze.
- 2026-12-27: setting up a local relay never follows the proxy environment. This replaces his
  choice of 2026-12-18 (`relay-claim-attempt-timeout` q1, 2b).
- 2026-12-27: approved the brief as written, to start after the program lands.
