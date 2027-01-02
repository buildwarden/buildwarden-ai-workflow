# round-proof, validate/windows-hyperv: PASS

Head 706f88bb770259d8621cb395ffbb7fdc4a951715, machine windows-desktop, attended, 2027-01-02 UTC.
`RF` is `native/native-run.sh -- .scratch/buildwarden/buildwarden/round-proof/tools/native/released-files.sh v0.7.0-dev.11`.

| Step | Result |
|---|---|
| `RF .scratch/rp-service windows-service` | exit 0. The zip has its `.sha256`'s digest, ea2b8cf69313522fa7bf3281b3dd4095dbd61b94bbc6b3517b231e69335f32fb |
| the two lines it printed, `uninstall` then `install` | run by Jeff in an elevated PowerShell; their output was not seen here |
| `RF .scratch/rp-service windows-service-record` | exit 0. The installed file is the released one and answers `{"version":3,"ok":true,"service_version":"0.1.0"}` |
| `RF .scratch/rp-hyperv windows-hyperv` | exit 0, "windows-hyperv: every check passed" |

The record `.dev/hyperv-service-installed` is now
`2db13c0e773ecc3d94819411e64b52b3d03fc311 1ef4f1ca1eba37a59f33ac5e5df1ab015cc71135256893333f75d81b7c2f9330`.
The service of before (built at a02db45c) and its record are kept in `.scratch/rp-service/before`.

## The builds

| | hyperv | container |
|---|---|---|
| Arguments | `--network warden-dev --script build.ps1`, no driver named | `--guest container:linux --image public.ecr.aws/docker/library/alpine:3.20 --script build.sh`, no driver named |
| Driver | hyperv 1.0.0-dev.2, downloaded from the published registry's entry | podman 1.0.0-dev.2, the same |
| `driver.json` | `installed_from`, with the digest of the file that ran | the same |
| `relay.log` | relay 1.0.0-dev.2, mode vm | relay 1.0.0-dev.2, mode container |
| `warden inspect` | all 14 signatures valid, all channels closed, `GET https://example.com/` | the same |
| Left behind | no VM, no switch | no container |

`warden` was the released v0.7.0-dev.11, its zip checked against `checksums.txt`.
`warden doctor --driver hyperv --network warden-dev` ends with `ok` and gives
"BuildWardenHyperVService answering, protocol 3, version 0.1.0". The prepared base's evaluation
grace ends 2027-01-05 04:48Z.

The container build used podman; docker is not on this machine. Podman's machine was started for
the round and stopped after it.
