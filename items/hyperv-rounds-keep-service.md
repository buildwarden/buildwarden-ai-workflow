# Hyper-V test rounds keep the network service installed

## What and why

Every `windows-hyperv` round installed `warden-hyperv-service.exe` from its own
build and uninstalled it at the end, so every round needed Jeff's elevated
shell, although a build that uses the service needs none and the service's
code changes rarely. AGENTS.md, "How windows-hyperv validates", now keeps the
service installed between rounds: a round is unattended by default, against
the installed service, and attended only when the change touches the service
(then reinstalled from the head and left installed) or a case needs elevation.
Before the round the session checks the service is running, answers a ping,
and is current; otherwise it gives the step back with the reason and Jeff's
commands. Before the first unattended round Jeff installs the service once,
from the program trunk's build, and writes the record.

## Decided without Jeff

- The brief left the installed commit "recorded or found": it is recorded, as
  `<commit> <sha256>` in `.dev\hyperv-service-installed` in the loop's
  checkout, checked against `Get-FileHash` of the installed copy. It cannot be
  found from the binary: a Go build in a worktree under the loop's checkout
  stamps the loop checkout's commit as `vcs.revision` (seen on this branch:
  the service built in the worktree carried the loop's commit), and the
  service's version is `dev`.
- "Current" compares the service's sources by content (`cmd/warden-hyperv-service/`,
  `internal/service/`, `specs/hyperv-service/`, and the go.mod lines of its two
  modules and the go and toolchain directives) between the record's commit and
  the trunk, or the head for a change that touches the service, rather than by
  commit ancestry, so a service installed from an item's head stays current
  once that item merges.
- The header of `tools/native/service-timing.ps1` ("once the service of the
  build under test is installed") still holds and is unchanged.
- For a change that touches the service, a check that fails after Jeff's
  install from the head is the round's fail, not a give-back: the head's
  service is what is under test.
