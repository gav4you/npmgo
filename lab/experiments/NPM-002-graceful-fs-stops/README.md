# NPM-002 How often do the tests of graceful-fs stop in the middle, and why?

| | |
|---|---|
| **Question** | How often do the tests of graceful-fs stop in the middle, and why? |
| **Answer** | They did it once, on one of GitHub's Windows computers, and never again in 2,700 runs on five others. Why isn't known. A known mistake of Go would fit, but it didn't show up either |
| **Evidence** | Level 3: 2,700 runs on Windows, and 900 on each of the other systems, on GitHub |
| **Decision** | The port and its tests stay as they are. NPM-001 now shows what a program says when it stops, and GitHub repeats it every week, so the next time shows the reason |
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

On 25 December 2026 with Go 1.27.5, on GitHub's computers. Every run passed, and the timer that panics was
noticed every time.

| | From one file | From a new copy | Calls of a missing function in 20 seconds, all caught |
|---|---|---|---|
| Linux | 600 of 600 | 300 of 300 | 13 million |
| ARM | 600 of 600 | 300 of 300 | 13 million |
| Mac | 600 of 600 | 300 of 300 | 3 million |
| Windows, AMD family 25, model 1 | 300 of 300 | | |
| Windows, AMD family 26, model 2 | 300 of 300 | 300 of 300 | 35 million |
| Windows, AMD family 26, model 2, another computer | 300 of 300 | 300 of 300 | 35 million |
| Windows, AMD family 25, model 17 | 300 of 300 | 300 of 300 | 25 million |
| Windows, AMD family 25, model 1, another computer | 300 of 300 | 300 of 300 | 19 million |

The numbers of calls are those with Go's interruptions. Without them they are about the same.

[result.txt](result.txt) has the output of the last run on Windows.

**What the predictions were worth**

- *It depends on the computer, not on luck.* It looks like that: both builds stopped on one computer, and
  nothing stopped in 2,700 runs on five others. But the first computer isn't there any more, and nobody wrote
  down its processor.
- *A few of 300 new copies stop on Windows:* wrong. None did.
- *The small program stops within 20 seconds on Windows:* wrong, on AMD's processors from 2021 on. People saw
  Go's mistake mostly on those of 2019, and GitHub didn't give us one here. So this neither proves nor rules
  out that it was the reason.

## What this doesn't show

- Why the tests stopped the first time. What that program printed is lost.
- What happens when other programs run at the same time. In NPM-001 the tests of other packages ran next to
  these, and Go was compiling.
- Processors that GitHub didn't give us, such as those of Intel and AMD's older ones.
