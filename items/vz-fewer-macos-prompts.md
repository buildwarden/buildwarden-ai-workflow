# vz-fewer-macos-prompts

## What and why

Jeff, 2027-01-01: "I'm seeing a lot of messages from the OS about drives not being unmounted
cleanly. I do want to file an item to look into these prompts and ways to reduce them wherever we
can to one-time first-setup items or ideally fully unnecessary going forwards". Before it he asked
whether the sudo for the image and the Local Network prompts are a growth in privilege.

Read for the filing in buildwarden-driver-vz at 63e22181; no cause below has been tried on a Mac.

- **Disks.** `image prepare` detaches with `hdiutil detach -force` and ignores the result
  (`unmountDiskImage`, `internal/vz/image.go`). A build attaches its own clone to write the relay
  certificate's trust file and detaches it without force; force is used only for what a killed or
  failed build left (`detach`, `detachLeft`, `internal/vz/trust.go`). So the sources to try first
  are the prepare, and the test rounds that kill builds on purpose. `vz-hdiutil-deprecated` touches
  the same calls.
- **Local Network.** `warden` connects to the relay VM on VZ's NAT; the host-process relay before it
  was on 127.0.0.1, which needs no permission. To try: whether macOS asks again because each
  freshly built, ad hoc signed binary is a new program to it, and whether a stable signing identity,
  or the released file, is asked about once.
- **sudo.** Only `image prepare` needs it, as the vz code compiled into `warden` before the
  componentization did: it attaches with `-owners on` and installs root-owned files. A build needs
  none, its certificate step included. A refresh is due when the driver's embedded `warden-io`
  changes. To try: whether the agent can be replaced without root, or reach the guest without being
  in the image.
