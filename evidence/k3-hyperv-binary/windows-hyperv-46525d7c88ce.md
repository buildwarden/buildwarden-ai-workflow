# k3-hyperv-binary: windows-hyperv at 46525d7c88ce

Session `windows-desktop.attended-20261216T233317Z`, attended (Jeff at windows-desktop, elevated shell for the A
steps). `buildwarden/buildwarden-driver-hyperv`, branch `feat/k3-hyperv-binary`,
pushed head `46525d7c88ce9ca27a4815fb78590e768fd7ffe7`, worktree
`.scratch/buildwarden/buildwarden-driver-hyperv/k3-hyperv-binary` (detached at `origin/feat/k3-hyperv-binary`). First attended round
(decision 118). go1.26.3 windows/amd64. Before the round: extract-container's
container-any round ran on the machine (podman), and its podman machine was
stopped again before step 1.

## Preparation

### 1. Builds and driver list (session)

    make test        exit 0, 17 s (every package ok)
    make build       exit 0, 8 s
    make warden      exit 0, 1 s
    dist\warden.exe driver list    exit 0
      hyperv  <worktree>\dist\warden-driver-hyperv.exe  beside warden
              shadows the driver linked into warden
    where warden-driver-hyperv.exe  (none on PATH)

Logs of the three make runs are in the session's scratch directory (k3/make-*.log).
