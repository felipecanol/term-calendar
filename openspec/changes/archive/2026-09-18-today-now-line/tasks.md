# Tasks

## 1. Placement logic

- [x] 1.1 Add a pure helper that, given sorted events and `now`, returns where to place the NOW marker (before index / after last / omit) and whether it is anchored to an in-progress timed event; verify unit tests for gap, in-progress, before-first, after-last, and empty list
- [x] 1.2 Document in helper comments that overlapping in-progress events pick the first match and all-day events do not take the in-progress anchor; verify tests cover an all-day + timed mix if practical

## 2. TODAY tab rendering

- [x] 2.1 Render an eye-catching NOW marker line (vivid red/coral, English time + "NOW") fitted to panel width; verify a unit/view test asserts distinctive styling tokens or substring content including "NOW" and the clock time
- [x] 2.2 Interleave the marker into `renderTodayTab` only (never on NEXT); verify TODAY view includes the marker in gap/in-progress fixtures and NEXT view does not
- [x] 2.3 Ensure the marker updates when the 1s tick advances without calling Google; verify a tick-driven test or that placement uses `m.now` only

## 3. Polish

- [x] 3.1 Avoid noisy double-dividers adjacent to the NOW line; verify TODAY layout with multiple events still remains readable in a narrow-width fixture
- [x] 3.2 Run `go test ./internal/ui/...` (and related packages if helpers live elsewhere) and rebuild the binary; verify tests pass
