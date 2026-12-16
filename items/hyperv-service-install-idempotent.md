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
- 2026-12-16, after the attended windows-hyperv round: Hyper-V validation
  is run attended, with his elevated shell (q1); the final design review
  passes, security and surface, with f1-f4 left as notes.

## Decided without Jeff

- Host `windows-hyperv`: install can be shown only on Windows, from an
  elevated shell, so the round is attended.
- Over a registered service, install also reads back the directory and
  the copy as a first install does (only LocalSystem, Administrators and
  TrustedInstaller can change them, no link) before it says it is
  installed: a success means what a first install's does.
- "The registered copy" is the registration whose command is install's own
  (`"<Program Files>\BuildWarden\warden-hyperv-service.exe" run`, compared
  without case); any other command is refused with today's message. A copy
  that differs, or cannot be read, is refused with that message followed by
  why, and the same fix.
- The specification is unchanged: its only text of install, the fix of
  `version_mismatch` (uninstall, then install with the matching file), still
  holds, since a different binary is still refused.
