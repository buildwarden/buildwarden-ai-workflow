# The relay VM image takes kernel fixes as fast as Alpine

## What and why

Jeff, 2026-12-24: the image is subject to kernel security updates too, and might need to be
as quick as Alpine or quicker, with frequent patch releases.

## Known so far

- 2026-12-24: the image pins Alpine 3.25.0's netboot kernel, 7.3.7. Alpine 3.25.1
  (2026-12-15) has 7.3.9, and Alpine's 3.25 package repository has 7.3.11.
- `appliance update` follows point releases only, so it always trails the packages.
  Taking `linux-virt` from the package repository would close that, but Alpine keeps only
  the current package there, so a pinned one disappears.
- The weekly update workflow runs only from the default branch, so until the program
  reaches main the pins move by hand.
