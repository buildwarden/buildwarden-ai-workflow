# buildwarden's pages say that the firecracker driver runs the Rust relay

## Known

- `docs/book/src/guide/cli.md` and `getting-started/first-build.md` also say that `--keep-vms` leaves
  both VMs running. After a finished build only the relay VM runs (firecracker-relay-vm's f6).
