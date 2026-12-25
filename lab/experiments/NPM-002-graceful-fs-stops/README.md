# NPM-002 How often do the tests of graceful-fs stop in the middle, and why?

| | |
|---|---|
| **Question** | How often do the tests of graceful-fs stop in the middle, and why? |
| **Answer** | On Linux never, in 300 runs. GitHub is repeating it on the other systems |
| **Evidence** | Level 2: 300 runs on one computer with Linux |
| **Decision** | None yet |
| **Repeat it** | `go run .` on Linux, Windows, Mac and ARM, every week |
| **Date** | 25 December 2026 |
| **Next** | Q-09 |

The first time that GitHub ran all tests, for [NPM-001](../NPM-001-every-system), they stopped on Windows: in
both builds, 736 of 737 tests passed, and the package `graceful-fs` failed without a failed test. NPM-001
didn't show why, because it only printed what failed tests say. The next run, on another Windows computer of
the same kind, passed.

A test program that stops now and then hides what the other tests would say. And if the port is to blame, a
program that uses it can stop, too.

## Prediction

What is known: only the last test of the package is missing, `TestParity`. It compares the port with the
recorded answers of the original, on a clock of its own and with files that don't exist, so it does the same in
every run.

- **It depends on the computer, not on luck.** Both builds stopped on the first computer, and none on the
  second. So of 300 runs on one Windows computer either all pass, or most stop.
- **My guess at the reason:** in 23 places the comparison calls a function that isn't there, on purpose, and
  catches the panic, as the original catches its TypeError. No other tests of npmgo do that. Windows reports
  such a call in its own way, and on some computers Go may not be able to go on after it.
- **Linux, Mac and ARM:** all 300 pass.

Something else that stops the program, such as a timer that an earlier test left behind, would change my mind
about the reason. A few failures among 300 runs would change it about the computer.

Before this, the same tests passed 120 times on Linux with Go's race detector, and 160 times on Linux with
Wine, which runs programs for Windows.

## Test

`go run .` runs the tests of `graceful-fs` 300 times, as many at once as the computer has processors. For the
runs that don't pass it counts how they ended, and prints the text of one of each kind.

Then it plants a mistake: a timer that panics. That stops the program in the middle of a test, and the
experiment has to say so.

It needs Go 1.26.5 or newer.

## Result

| | Runs | Passed | Stopped | The timer that panics |
|---|---|---|---|---|
| Linux | 300, four at a time, in 30 s | 300 | None | Noticed |

## What this doesn't show

It runs the tests of one package. In NPM-001 the tests of other packages ran at the same time, and Go was
compiling. If the reason is something that these take away, such as memory, it won't show here.
