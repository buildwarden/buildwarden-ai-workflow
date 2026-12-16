# integration-relay-image-125

## What and why

buildwarden's integration workflow failed in tier1 at the container driver's
relay image build (`FROM alpine:latest`, `apk add ca-certificates`) with a bare
"exit status 125" from about 20:15 UTC 2026-12-16, with no repository change:
the driver drops the runtime's output, so the cause was hidden. The fix is
CI-only, in `.github/workflows/integration.yml`: a step before tier1 builds the
same base directly, so a failure shows its own error, and takes the external
dependencies out of the driver's build. It uses no secret and leaves
`driver/container` untouched.

## Decided without Jeff

- The brief chose the remedy by the diagnosis: mirror.gcr.io if Docker Hub,
  an apk retry if the Alpine mirror. The outage had cleared before the step
  first ran (the direct build passed, and a rerun of the trunk's failed run at
  848a2027 passed too), so the cause could not be told; the step does both.
- The pre-build runs in each runtime the job builds with: the one `make
  integration-test` detects, read from `warden doctor` as the test's
  named-runtime case reads it (podman on the hosted runner, so exit status
  125 was podman build's), and docker, which the driver-conformance steps
  name. In each, alpine:latest is pulled from mirror.gcr.io and tagged
  docker.io/library/alpine:latest, the name the short name resolves to, and
  the base is built up to three times, so the driver's build finds its apk
  layer cached. Checked with podman 4.9.3, the runner's: with docker.io
  blocked, a build FROM alpine:latest used the local image and the cached
  layer.
- The workflow's `pull_request` paths now include the workflow file itself,
  so a change to it runs it on its pull request.
