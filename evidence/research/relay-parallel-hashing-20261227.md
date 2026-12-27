# Hashing in parallel in the Rust relay: a spike

2026-12-27, relay `1f8432f` (`program/componentization`), scratch code only, not pushed. The
relay's own `bench/` workload, with a 32-connection case added and three timed runs. The relay
ran as a process in vm mode, not in a VM, on a four-CPU cloud machine (Xeon at 2.10 GHz, SHA
instructions). `taskset` pinned the relay and the load to separate CPUs, but shared all four in
the last group. MiB/s, median; small requests are 1 KiB each, one connection, per second.

Variants, each starting once a body passes 256 KiB:

- **today**: the four hashes one after another, on the body's task;
- **tasks**: md5 and blake2b each on a tokio task of its own;
- **threads**: the same two, each on a thread of the runtime's blocking pool;
- **capped**: threads, but only for as many bodies at once as half the relay's CPUs, so none on
  one CPU; any other body is hashed as today.

| Relay's CPUs | Variant | HTTP | HTTPS | HTTPS x 8 | HTTPS x 32 | Small, per second |
|---|---|---|---|---|---|---|
| 1 | today (two runs) | 159, 161 | 145, 146 | 142, 141 | 148, 143 | 2982, 3000 |
| 1 | tasks | 150 | 134 | 139 | 139 | 2881 |
| 1 | threads | 145 | 135 | 132 | 143 | 2979 |
| 1 | capped | 160 | 145 | 143 | 149 | 3071 |
| 2 | today | 158 | 143 | 257 | 274 | 2852 |
| 2 | tasks | 241 | 221 | 255 | 267 | 2972 |
| 2 | threads | 227 | 223 | 218 | 269 | 2972 |
| 2 | capped | 229 | 218 | 245 | 281 | 2929 |
| 3 | today | 160 | 143 | 345 | 407 | 2885 |
| 3 | tasks | 234 | 214 | 345 | 399 | 2864 |
| 3 | threads | 249 | 228 | 284 | 396 | 2957 |
| 3 | capped | 249 | 226 | 341 | 407 | 2982 |
| 4, shared with the load | today (two runs) | 158, 157 | 142, 141 | 365, 356 | 440, 442 | 2508, 2560 |
| 4, shared with the load | tasks | 232 | 215 | 423 | 433 | 2445 |
| 4, shared with the load | threads | 249 | 230 | 285 | 436 | 2501 |
| 4, shared with the load | capped | 244 | 229 | 353 | 442 | 2526 |

- md5 alone on a task gained little (HTTPS 141, 144 and 130 on 2, 3 and 4 CPUs), and alone on
  a thread less than two lanes did (189 and 188 on 2 and 3).
- The likely reason for the first is tokio's LIFO slot: a woken task waits on its waker's
  worker and cannot be stolen. That is a reading of the numbers, not a test.
- The bench checks that each ledger verifies and holds every byte. The relay's 185 unit tests,
  which compare hashes, passed with md5, and md5 and blake2b, on tasks from the first byte. The
  thread variants ran only in the bench, which does not compare a body's hashes.
- Not measured: ARM, a CPU without SHA instructions, the relay in a VM, other thresholds.

The patch is in the project's files, `spikes/relay-parallel-hashing/spike.patch`; its variants
are chosen by the variable `RELAY_HASH` (1 today, 3 tasks, 5 threads, 6 capped).
