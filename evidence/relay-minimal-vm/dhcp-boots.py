"""Which of an appliance's 10 DHCP DISCOVERs goes missing, and where.

Boots the x86_64 appliance with no DHCP server, as `appliance check` does, and
counts its upstream frames twice: in qemu's filter-dump, which the check reads,
and at a UDP socket that qemu's dgram netdev sends each frame to.
Fewer at both: the guest did not send it. Fewer in the dump alone: the capture.

    python3 boots.py target/appliance/x86_64 [BOOTS] [AT_ONCE] [kvm|tcg]
"""
import os, socket, struct, subprocess, sys, tempfile, threading, time
from concurrent.futures import ThreadPoolExecutor

image = os.path.abspath(sys.argv[1])
boots, at_once = (int(a) for a in (sys.argv[2:4] + ["100", "10"][len(sys.argv[2:4]):]))
accel = sys.argv[4] if len(sys.argv) > 4 else "kvm"
cpu = "host" if accel == "kvm" else "max"


def dumped(path):
    data, times = open(path, "rb").read()[24:], []
    while data:
        sec, usec, kept, _ = struct.unpack("=IIII", data[:16])
        times.append(sec + usec / 1e6)
        data = data[16 + kept:]
    return times


def boot(n):
    with tempfile.TemporaryDirectory() as work:
        sock = socket.socket(socket.AF_UNIX, socket.SOCK_DGRAM)
        sock.bind(f"{work}/rx")
        sock.settimeout(0.5)
        seen, done = [], threading.Event()

        def receive():
            while not done.is_set():
                try:
                    sock.recv(65536)
                    seen.append(time.time())
                except TimeoutError:
                    pass

        thread = threading.Thread(target=receive)
        thread.start()
        try:
            out = subprocess.run(
                ["qemu-system-x86_64", "-machine", "q35", "-accel", accel, "-cpu", cpu, "-m", "512",
                 "-kernel", f"{image}/vmlinuz", "-initrd", f"{image}/initramfs",
                 "-append", "console=ttyS0 quiet panic=-1 warden.net=dhcp warden.claim_token=x",
                 "-nodefaults", "-no-user-config", "-display", "none", "-serial", "stdio", "-no-reboot",
                 "-device", "virtio-rng-pci,disable-legacy=on",
                 "-netdev", "hubport,id=sink,hubid=0", "-netdev", "hubport,id=build,hubid=0",
                 "-device", "virtio-net-pci,netdev=build,romfile=,disable-legacy=on",
                 "-netdev", f"dgram,id=up,local.type=unix,local.path={work}/tx,remote.type=unix,remote.path={work}/rx",
                 "-device", "virtio-net-pci,netdev=up,romfile=,disable-legacy=on",
                 "-object", f"filter-dump,id=d,netdev=up,file={work}/up.pcap"],
                stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=120)
        finally:
            done.set()
            thread.join()
        times = dumped(f"{work}/up.pcap")
        stopped = "no DHCP lease" in out.stdout
        gaps = " ".join(f"{b - a:.1f}" for a, b in zip(seen, seen[1:]))
        odd = not (len(times) == len(seen) == 10 and stopped)
        if odd:
            print(f"boot {n}: dump {len(times)}, socket {len(seen)}, stopped as it should: {stopped}, "
                  f"gaps at the socket: {gaps}\n{out.stdout[-600:]}{out.stderr[-600:]}", flush=True)
        return odd


with ThreadPoolExecutor(at_once) as pool:
    odd = sum(pool.map(boot, range(boots)))
print(f"{boots} boots, {odd} without 10 frames at both")
