# go-budget-red

## What and why

main's `TestGo` failed: 6,265 non-test Go lines over the 6,250 budget after
PRs 27 and 28. The budget is raised where it is stated, leaving room for
wf-clones' 24 lines.

## Decided without Jeff

- Raised the budget to 6,300 rather than cutting code: PRs 27 and 28 added
  process (a PR behind its trunk owing a build; a failed state commit taken
  back), and LOOP.md says new process raises the limit in the same change.
  6,300 holds today's 6,265 plus wf-clones' 24, with 11 to spare, so the
  brake stays tight. Changed in `budget/budget_test.go`, `LOOP.md`,
  `DESIGN.md` (its count and reason updated) and `AGENTS.md`.
