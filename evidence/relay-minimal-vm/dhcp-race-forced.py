"""Makes an x86_64 appliance lose the race of f8 on every boot.

Writes a copy of the image whose PID 1 first takes SCHED_FIFO and then runs the
image's own init, unchanged. On the VM's one CPU the kernel's worker then runs
only when the init sleeps, so the carrier of eth1, which virtio_net reads in
that worker after the link is up, always comes after an init that does not wait
for it has sent its first DISCOVER. noop_enqueue drops that frame, and the send
returns as if it had gone. Then boot the copy with dhcp-boots.py: at b74f39d
40 of 40 boots had 9 frames, evenly 2 s apart; with the init's wait, 0 of 40.

    python3 -I dhcp-race-forced.py target/appliance/x86_64 OUT_DIR
"""
import gzip, os, shutil, subprocess, sys, tempfile

image, out = sys.argv[1:]
WRAPPER = """
#include <sched.h>
#include <unistd.h>
int main(int c, char **v) {
    struct sched_param p = {50};
    if (sched_setscheduler(0, SCHED_FIFO, &p)) return 1;
    execv("/init.real", v);
    return 1;
}
"""


def entry(name, data, inode):
    fields = (inode, 0o100755, 0, 0, 1, 0, len(data), 0, 0, 0, 0, len(name) + 1, 0)
    head = b"070701" + b"".join(b"%08X" % f for f in fields) + name.encode() + b"\0"
    return head + b"\0" * (-len(head) % 4) + data + b"\0" * (-len(data) % 4)


packed = open(f"{image}/initramfs", "rb").read()
cpio, at, init = gzip.decompress(packed), 0, None
while init is None:
    names, size = int(cpio[at + 94:at + 102], 16), int(cpio[at + 54:at + 62], 16)
    data = at + 110 + names + 3 & ~3
    if cpio[at + 110:at + 109 + names] == b"init":
        init = cpio[data:data + size]
    at = data + size + 3 & ~3
with tempfile.TemporaryDirectory() as work:
    subprocess.run(["cc", "-O2", "-static", "-x", "c", "-", "-o", f"{work}/w"], input=WRAPPER.encode(), check=True)
    wrapper = open(f"{work}/w", "rb").read()
os.makedirs(out, exist_ok=True)
shutil.copy(f"{image}/vmlinuz", out)
# A later archive's files replace an earlier one's.
over = entry("init", wrapper, 1) + entry("init.real", init, 2) + entry("TRAILER!!!", b"", 0)
open(f"{out}/initramfs", "wb").write(packed + gzip.compress(over))
