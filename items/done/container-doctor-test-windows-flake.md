# container-doctor-test-windows-flake

## What and why

`TestDoctorChoosesTheRuntimeTheBuildDoes` failed twice on CI's
`windows-latest` (jobs 160221403056 and 160264650469). The fake docker took
over the 1 s it had to answer, once in run's probe and once in doctor's.
Making the fake answer after 1.5 s gives both failures word for word.

The test now gives docker 30 s and the slow podman the same 1 s as before, by
setting the timeout as detection looks each runtime up (`waitOutOnly`). The
wait is only used up by a runtime that is slow, so the test still takes 4 s.
With the fake docker 1.5 s late it passes. `slowTimeouts` also gives doctor's
own ask 30 s instead of 5 s, which costs nothing either.

Only `runtime_answers_test.go` changes, the same way in both repositories.
buildwarden's copy of the driver is frozen; Jeff allows this one change there.

## Decided without Jeff

- The longer wait is docker's alone. One longer wait for both runtimes would
  add twice its extra length to the test on every platform, as run and doctor
  each wait the slow podman out.
