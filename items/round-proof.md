# round-proof

## What and why

Nothing has run the round's released files: every round so far built from a source
tree. `tools/native/released-files.sh` builds on each native host with what a user
downloads and nothing else: `warden` v0.7.0-dev.11 from its release, each driver's
1.0.0-dev.2 from the published registry, and relay 1.0.0-dev.2. The installation page
and the README install the pre-release, the integration tests use `docker@1.0.0-dev.2`,
and the guide's examples show the round's drivers.

## Decided by Jeff

- q1 (2027-01-01 23:49Z): the five drivers' `v1.0.0-dev.2` are released but vz's. He merged the
  registry's pull request 10, 20 entries of the other four repositories, after his card answer "Merge
  the 20 now, vz follows". vz's tag is at 9169ef1a; GitHub gave its release no Mac runner. So
  each host's case is a step of its own. Until vz's release and entry are out, `macos-vz` says
  `NOT RUN: the registry does not give vz 1.0.0-dev.2` and exits 3: that is no fail. Its checks
  are the other hosts' checks, none left out.
- The change, with its security and surface triggers: approved on a card, 2027-01-02 02:03Z ("Approve the
  test of the released files and the installation page's changes?": "Approve").
- vz's release is out too, and its entry (registry pull request 11) is merged, 2027-01-02 02:01Z: every host
  can run.

## Each host's command

From the loop checkout's root. `RF` stands for
`native/native-run.sh -- .scratch/buildwarden/buildwarden/round-proof/tools/native/released-files.sh v0.7.0-dev.11`.
Each directory is new. Exit 0 is a pass, 3 is "could not run here": give the step back.

- `macos-vz`: `RF .scratch/rp-vz macos-vz`, once vz's entry is out
- `macos-qemu`: `RF .scratch/rp-qemu macos-qemu`
- `macos-finch`: `RF .scratch/rp-finch macos-finch`
- `linux-kvm`: `RF .scratch/rp-linux linux-kvm`; the `sudo ... warden setup --driver ...` line it
  prints; `RF .scratch/rp-linux linux-kvm-builds`, podman running;
  `sudo systemctl restart warden-firecracker.service`, owed once `setup` was typed, however the
  builds end: that step prints it at its exit, whatever that is
- `windows-hyperv`, attended, in Git Bash, podman's machine started and no build running:
  `RF .scratch/rp-service windows-service`; **Jeff, in an elevated PowerShell**, the two lines it
  prints (`... uninstall`, then `... install`); `RF .scratch/rp-service windows-service-record`;
  `RF .scratch/rp-hyperv windows-hyperv`. Keep `.scratch/rp-service/before`: it is the way back.
- `macos-any`, which the profile requires: testing.md, "macOS".

The steps, what passes and the way back from the service are in `docs/development/testing.md`, "A
round's released files".

## Decided without Jeff

- **A VM driver's build with no image fetches over `http`, and a second build, in an image, over
  `https`.** The design has one build each, fetching `https`. The small Linux that qemu and
  firecracker boot has busybox alone, whose `wget` exits 1 on any `https` address; seen here with
  the released qemu driver. qemu's second build is in `alpine:3.21`, firecracker's in
  `ubuntu:24.04`, which the machines have prepared already.
- **The container build on Windows names no driver**, as on Linux: `--guest container:linux`, for the design's
  `--driver docker`. That machine has podman and no docker. On both, warden takes the first of
  finch, podman and docker that is there: podman on each.
- **The container image is `public.ecr.aws/docker/library/alpine:3.20`**, Amazon's copy of Docker Hub's
  `alpine:3.20`, as in the drivers' own rounds: Docker Hub's pull limit would be a fail that is not ours.
- **firecracker's download is checked at `warden driver install`**, as the design's commands
  have it: its builds then use an installed driver, whose `driver.json` has no `installed_from`.
- **The script checks more than the design lists**: what `install.sh` installed against the release's
  `checksums.txt` (it checks no digest itself), the digest of the driver that ran, and every signature.
- **The container runtime is checked before a step's VM builds**, so a stopped podman ends the step (exit 3)
  before the first build. On Linux, start it and run `linux-kvm-builds` again; on Windows, in a new directory.
- **The script's PowerShell calls pass `-ExecutionPolicy Bypass`**, for that one process: Windows' default
  policy does not load `Expand-Archive`. The machine's policy is not changed.
- **The README's one-liner is the installation page's**, for the same reason.
- **Sentences in the guide**: a relay older than 1.0.0-dev.1 runs by its image or its one
  binary (round-warden's f1); the drivers run a later relay than 1.0.0-dev.1 by default.
  The installation page links the release's own page (land-ready's f1).
- **What keeps an older number**: `cli.md`'s example of `driver outdated`, whose point is an old
  version; the texts that say since when something holds; tests' own data; the specifications' pins,
  which are the round's. The README's release badge shows the latest full release, as GitHub has it.
- **`install.sh` is taken from the program branch**, as the design says, so the address in the script moves to
  `main` with `program-land`.

## Not proved before the hosts run

Run here, without KVM and with the registry's compiled entries from a directory, a name server and an
`https` server in place of the blocked network: warden's download and checks, firecracker's download, and both
qemu builds, whole, with the released files. Every other build, and the whole Windows part, ran against stand-ins
only. Not run: the published registry's address, macOS's bash 3.2, PowerShell.
`main`'s own `install.sh` installs v0.7.0-dev.11 only once the program has landed.
