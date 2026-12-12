# hyperv-service: windows-hyperv at 483b193a2a1e, unattended

- Session: `windows-desktop.20261212T181002Z`, unattended, on `windows-desktop`.
- Repository: buildwarden/buildwarden-driver-hyperv, `origin/feat/hyperv-service`
  at `483b193a2a1e9c61ec6b554936cf1f6724a4de64`, the head build and review
  passed at.
- Worktree: `.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service`,
  new, detached at that head.

Result: not a pass and not a fail. The step is given back: the 13 native
cases need Jeff's elevated shell (design decision 37; the branch's
`AGENTS.md`, "How `windows-hyperv` validates"). Unattended, only `make test`
and `make build` run; both passed. None of the 13 cases ran, and
`dist/wf native -check` (N14) was not run.

## Commands

Each from the loop checkout's root.

### `make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service test`

Exit code 0.

```
go test ./...
ok  	github.com/buildwarden/buildwarden-driver-hyperv/cmd/warden-hyperv-service	0.570s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service	0.954s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/client	0.699s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/install	0.311s
ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/protocol	0.820s
```

This is the first run of the Windows-tagged tests on this machine; before it
they had run only in CI.

### `make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service build`

Exit code 0.

```
go build -o dist/warden-hyperv-service.exe ./cmd/warden-hyperv-service
```

The binary was not run.

## Not run

- Native cases 1 to 13 of the design ("Tests", on host `windows-hyperv`):
  attended only. Nothing on the machine outside the loop's checkout and the
  worktree was read or changed.
- The profile's check, `dist/wf native -check` (N14).
- Finding f7 (the address read with `-ErrorAction SilentlyContinue`) was
  left for the native round; it waits for the attended round, cases 4 and 13.
