# hyperv-service-install-idempotent

## What and why

`warden-hyperv-service.exe install` succeeds when the same binary is already
installed, so an operator's setup script can run it every time without a
guard. It still never replaces a registered service.

## Decided by Jeff

2026-12-14.

- File it as a small fix; the shape, in his confirmation of it as written:
  - the registered copy's contents equal the binary being run, the service
    runs and answers a ping at this protocol version: exit 0, saying it is
    already installed;
  - registered but stopped: install starts it, and exits 0 if it then
    answers;
  - a different binary is registered: refused with exit 1 and the
    uninstall-then-install fix, as today;
  - marked for deletion: refused as today.
- Installing the service in a server's setup is the operator's own script;
  nothing installs it for them.

## Decided without Jeff

- Host `windows-hyperv`: install can be shown only on Windows, from an
  elevated shell, so the round is attended.
