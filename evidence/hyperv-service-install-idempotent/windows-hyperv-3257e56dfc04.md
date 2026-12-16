# hyperv-service-install-idempotent: windows-hyperv at 3257e56dfc04

Session `windows-desktop.20261216T001001Z`, unattended, machine
`windows-desktop`. `buildwarden/buildwarden-driver-hyperv`, branch
`feat/hyperv-service-install-idempotent`, pushed head
`3257e56dfc0467359a1ff5397c28beac32a76c32`, in the worktree
`.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent`.

Result: **not run, given back**. The repository's `AGENTS.md` ("How
`windows-hyperv` validates") has an unattended session run `make test` and
`make build` and none of the cases: installing the service needs Jeff's
elevated shell. Both ran and passed; no native case ran, and nothing on the
machine outside the loop's checkout was changed.

## Commands

    make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent test

Exit 0.

    go test ./...
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/cmd/warden-hyperv-service	1.398s
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service	1.331s
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/client	1.229s
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/install	1.201s
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/protocol	1.224s

    make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent build && sha256sum .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent/dist/warden-hyperv-service.exe

Exit 0.

    go build -o dist/warden-hyperv-service.exe ./cmd/warden-hyperv-service
    e7c2eaa3598f6f31322992531138b7e17a4ec090577e5c0c4eb03608ceaaa949 *.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent/dist/warden-hyperv-service.exe

## Not run

Every native case of the item: the queue has no
`items/hyperv-service-install-idempotent.design.md`, so the cases an attended
round runs are those of the brief's shape (same binary registered and
running; registered but stopped; a different binary registered; marked for
deletion), ending with the uninstall and the comparison with what the first
case recorded.

To run them: `/native attended windows-desktop`, with Jeff's elevated shell.

## Session `windows-desktop.20261216T061001Z`

Unattended again, at the same pushed head
`3257e56dfc0467359a1ff5397c28beac32a76c32`, in a new worktree at the same
path (detached at `origin/feat/hyperv-service-install-idempotent`). Result:
**not run, given back**, for the same reason: the second release in a row at
this commit. No native case ran, and nothing on the machine outside the
loop's checkout was changed.

    make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent test

Exit 0.

    go test ./...
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/cmd/warden-hyperv-service	(cached)
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service	(cached)
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/client	(cached)
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/install	(cached)
    ok  	github.com/buildwarden/buildwarden-driver-hyperv/internal/service/protocol	0.714s

    make -C .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent build

Exit 0.

    go build -o dist/warden-hyperv-service.exe ./cmd/warden-hyperv-service

    sha256sum .scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent/dist/warden-hyperv-service.exe

Exit 0.

    e7c2eaa3598f6f31322992531138b7e17a4ec090577e5c0c4eb03608ceaaa949 *.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-service-install-idempotent/dist/warden-hyperv-service.exe

Not run: every native case, as above. The queue still has no
`items/hyperv-service-install-idempotent.design.md`.
