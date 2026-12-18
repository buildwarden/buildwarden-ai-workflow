# go-budget-red

## What and why

main's `TestGo` failed: 6,265 non-test Go lines over the 6,250 budget after
PRs 27 and 28. The budget is raised to 6,500 where it is stated (budget test,
`LOOP.md`, `DESIGN.md`, `AGENTS.md`), as Jeff approved in the design review:
tools add cost to the development setup, not to the application.

## Decided without Jeff

- `DESIGN.md`'s reason for the raise names Jeff's decision and its why,
  replacing the earlier wording that tied it to PRs 27 and 28.
