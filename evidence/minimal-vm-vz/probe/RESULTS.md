# The Mac probe's results, 2026-12-24

As the Mac thread reported them through the coordinator. MacBook, macOS 27.2.1
(26B131), no sudo; image manifest sha256
`c392959614e3b02bc53d15852d25f06fbf838f00eda239b65941c44a923d6141` (relay CI run
51492818752). The runner compiled unmodified; every step exited 0; no launchd
job is left. Logs: `~/buildwarden-loop/.scratch/mvz-probe/` on the Mac.

- `agent` (launchd agent, ProcessType Background, 43 s): lease yes,
  192.168.64.55; relay started; claim port never connected: `connect: no route
  to host`, from the first dial to the last. The guest's console shows the
  lease, the firewall and `relay dev started: mode vm`.
- `nat` (the session: the Claude desktop app's Code tab over Remote Control):
  lease yes, the same address; connected after 0.00 s, `HTTP/1.1 404 Not Found`.
- `pair`: relay started; `ARP answered by 52:54:00:62:77:02`; 1 s.

That Local Network privacy is what blocks the agent is inferred (the same VM
and address answer from the session), not confirmed. Nobody could see whether a
prompt appeared, and none was answered, so the runs with the permission allowed
and with a rebuilt binary are not made.

The settings of the Mac's scheduled runs allow `make`, `go` and
`native/native-run.sh`, and neither `cargo` nor `gh`.
