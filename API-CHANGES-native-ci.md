# API changes: native-ci

`API.md` is unchanged. It gives the `wf` commands the native scripts call but not what they
print, so the scripts fix the following. Whoever writes `cmd/wf` and the `native` skill builds to
this list, or changes the script named and its test (`native/tick_test.go`'s `fakeWF` is the
list as code).

## What the scripts need of `wf`

| Call | Needed | Read by |
|---|---|---|
| global flags | They come before the command: `dist/wf -state DIR -checkouts DIR native ...`. Only the installers pass them; everything else runs from the checkout's root on the defaults. | `install-macos.sh`, `install-windows.ps1` |
| `native -machine M -clones` | One line for each repository the machine lists: `<owner>/<name>`, a tab, then the repository's trunks, tab-separated, its first trunk first. | `native-tick.sh` (`reset_clones`, `clean_worktrees`) |
| `native -machine M -prepare` | As the old tool: `prepared<tab><host><tab><what>` or `stale<tab><host><tab><cause>` a line; non-zero only when it cannot run at all. | `native-tick.sh` |
| `native -machine M -check` | As the old tool: prints its findings and exits non-zero on a failure. It also fails when `config.yaml` has no machine `M`: the installers no longer read the machine's hosts themselves. | the installers |
| `release -stale -machine M -session S`, `release -session S -why T` | Prints one line for each lease it released and nothing else on stdout; exits 0, or 3 when there was none; commits and pushes itself. | `native-tick.sh` (`wf_release`); a line from `-session` after a session marks the run failed |
| `gate -machine M` | Exit 0 or 3; on 3 the first line of stdout is the reason, which becomes the run's `idle:` reason. | `native-tick.sh` |
| `commit -worker W -m MSG PATH` | `PATH` is relative to the state directory. It must accept `machines/<machine>.yaml`, a file `wf` does not read, and the worker `host:native-tick/<machine>.<run>`, which is the wrapper, not a session. | `native-tick.sh` (`record_status`) |

## What the scripts read of the state branch

- `items/<item>.yaml` as `item.Bytes()` writes it: `work:` as a block list whose entries start
  `- repository:` and carry `branch:` on a line of its own. `native-push.sh` refuses an item
  whose work is written any other way (a hand-written flow list), and a branch that is not
  `feat/<...>`.
- `items/done/<item>.yaml` existing means the item is merged (`native-tick.sh`, `item_done`).
- `config.yaml`: each repository entry at two spaces, `  - name: <owner>/<name>`, its trunks one
  a line as `- {name: T, ...}` or `- name: T` (`native-tag.sh`, which refuses when it finds none).
- A new directory, `machines/`, holding each machine's last run (`machines/<machine>.yaml`).
  `DESIGN.md` allows it ("a wrapper that writes one commits it with `wf commit`") without
  naming the path.

## What the `native` skill is given

`native-tick.sh` starts claude with: `Invoke the native skill with the arguments "unattended
<machine>" and follow it exactly. Worker session id: <machine>.<run>.`, then `Stale hosts
(native.prepare failed): ...` and `Leftovers: ...` when there are any. The session's worker is
`host:<host>/<machine>.<run>`. Its settings are `native/settings.native.json`: it reaches a
branch's script through `native/native-run.sh`, pushes through `native/native-push.sh
<owner>/<name> <item>`, and cannot run `native/native-tag.sh`.

## Outside this part

- `.gitattributes` at the root (new): `*.sh` and the converter's test data keep LF on a Windows
  checkout, or the scripts and the byte comparison fail there.
- `tools/convert` is test code only and mirrors `item.Item`'s fields locally instead of
  importing the package, which this branch does not have. After the merge its `item` type can
  be replaced by the real one, and `TestConvertNine` can call `Validate`.
- `tools/budget.sh` holds non-test Go to 6,500 lines, as CI was asked to; `budget/`'s test holds
  it to 6,000. Both run in CI (`make test` and the `budget` job).
