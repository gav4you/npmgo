# NPM-002 How often do the tests of graceful-fs stop in the middle, and why?

| | |
|---|---|
| **Question** | How often do the tests of graceful-fs stop in the middle, and why? |
| **Answer** | Never, in 300 runs on each of four systems. Whether a known mistake of Go is the reason is being tested |
| **Evidence** | Level 3: 300 runs on each of four systems, on GitHub |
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

### Before the first run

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

### After 300 runs on each system had passed

Go has [a known mistake on Windows](https://github.com/golang/go/issues/79249) that fits. Go interrupts its
threads now and then. If it does that while Windows is telling a thread about an error, such as the call of a
missing function, the program can stop with a message that has nothing to do with its own code. People saw that
with rclone, kopia and [others](https://github.com/golang/go/issues/67108), mostly on AMD's processors, and
mostly when a program ran for the first time, because Windows still reads it from the disk then. Go 1.28 will
have the repair. Go 1.27 doesn't.

NPM-001 runs every test program once. The 300 runs here were 300 times the same file, so they couldn't show
it. That is why the test has two new parts now:

- **300 more runs, each with a new copy of the file.** On Windows I expect a few of them to stop, and elsewhere
  none.
- **A program that does nothing but call a missing function, on all processors, while Go interrupts it all the
  time.** On Windows I expect it to stop within 20 seconds, and never when Go is told not to interrupt it
  (`GODEBUG=asyncpreemptoff=1`). Elsewhere it never stops.

If the small program doesn't stop on Windows either, this isn't the reason, or it needs a processor that this
computer doesn't have.

## Test

`go run .` runs the tests of `graceful-fs` 300 times from one file, and 300 times from a new copy, as many at
once as the computer has processors. For the runs that don't pass it counts how they ended, and prints the text
of one of each kind.

Then it plants a mistake: a timer that panics. That stops the program in the middle of a test, and the
experiment has to say so.

At last it runs the small program that calls a missing function for 20 seconds, and again without the
interruptions.

It needs Go 1.26.5 or newer.

## Result

All runs with one file, on 25 December 2026 with Go 1.27.5:

| | Runs | Passed | Stopped | The timer that panics |
|---|---|---|---|---|
| Linux | 300, four at a time, in 36 s | 300 | None | Noticed |
| Windows, on an AMD processor (family 25, model 1) | 300, four at a time, in 59 s | 300 | None | Noticed |
| Mac | 300, four at a time, in 1 min 34 s | 300 | None | Noticed |
| ARM | 300, four at a time, in 31 s | 300 | None | Noticed |

With new copies, and with the calls of a missing function, only Linux has run yet: 300 of 300 passed, and the
program went on for 20 seconds in both ways, with 14 million calls each.

## What this doesn't show

- Why the tests stopped the first time. What that program printed is lost, and NPM-001 only shows it since then.
- What happens when other programs run at the same time. In NPM-001 the tests of other packages ran next to
  these, and Go was compiling.
- Other processors. GitHub gives every run another computer.
