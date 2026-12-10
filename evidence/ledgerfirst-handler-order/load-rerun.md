# The rerun under load, 2026-12-10 (build, cloud)

buildwarden at 06cbd236 (program/componentization), the suite built from
buildwarden-specs at 8116f54 (feat/ledgerfirst-handler-order), Linux amd64,
4 CPUs, root, with four `while :; do :; done` processes running:

    make conformance SUITES=collector-outputs \
      TARGETS="relay-host relay-vm relay-container" SPECS_DIR=<specs worktree>

30 runs, 90 suite runs. 28 runs passed. No run failed on the ledger's order
(COLLOUT-26). Two failed on the "connection refused" sighting, the build's
first request refused at the relay's port 80 just after the claim:

- run 3, relay-vm, the ledger's order case: `the build's POST
  http://artifacts/out/report.txt: ... dial tcp 10.100.0.1:80: connect:
  connection refused` (load-rerun-03-relay-vm.log);
- run 6, relay-container, the capture's hash case: the same, `dial tcp
  10.88.0.2:80` (load-rerun-06-relay-container.log).

In both the relay had logged `listening on :53/udp :80/tcp :443/tcp
:8300/tcp` and `claimed`. Idle, one run of the same command with
collector-disk added passed on every target. relay-oci was not run: this
machine has no container runtime.
