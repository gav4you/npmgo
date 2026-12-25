# NPM-001 Do all ports pass their tests on every system?

| | |
|---|---|
| **Question** | Do all ports pass their tests on Linux, Windows, a Mac and a computer with an ARM processor, and do the tests notice a mistake there? |
| **Answer** | On Linux, a Mac and ARM, yes: all 736 tests pass in both builds. On Windows all 737 passed in two runs, and in the first one the tests of `graceful-fs` stopped. The three mistakes are noticed on every system |
| **Evidence** | Level 3: GitHub's first three runs on each of the four systems |
| **Decision** | From now on, GitHub runs all tests on the four systems every week |
| **Repeat it** | `go run .` on Linux, Windows, Mac and ARM, every week |
| **Date** | 25 December 2026 |
| **Next** | Q-09: why did the tests of `graceful-fs` stop? |

A port counts as done when it gives the same answers as the original package in Node.js. The answers of
the originals are recorded in `parity`, and `go test ./...` compares each port with them. Until now, only
the people who wrote the ports have run that, on their own Windows computer and in a Linux container.
[PROGRESS.md](../../../PROGRESS.md) says that the code for Macs was compiled, but never run.

A program that uses a port can run anywhere. Macs have another file system, and the processors of new
Macs, phones and many servers may multiply and add in one step, which rounds differently.

## Prediction

- **Linux and Windows:** everything passes.
- **Mac:** one or two tests fail, and they are in `graceful-fs`, which works with real files.
- **ARM:** everything passes. PROGRESS.md says that the machine code of two packages was read for
  multiplications that are rounded with an addition, and that the others round first.
- **Skipped tests:** one for a file lock that only Windows has, and perhaps one because Go's table of
  characters isn't the one of the recording. What is skipped isn't checked, so the reasons are printed.
- **The three mistakes** are noticed everywhere.

A failure in another package than `graceful-fs` would change my mind: then the ports depend on the
computer in a way that nobody has written down.

## Test

`go run .` runs all tests again in both builds, and prints which were skipped and why. The second build is
the one for Node's condition `development`.

Then it plants a mistake in three ports, one at a time: a day of 12 hours in `ms`, another way to write an
apostrophe in `escape-html`, and `>=` in place of `>` in `range-parser`. Their tests have to fail. Go
compiles a changed copy of the file, so nothing in the repository changes.

It needs Go 1.26.5 or newer, as the ports do. It doesn't need Node, because the answers of the originals
are recorded.

## Result

GitHub ran it three times on each system, on 25 December 2026.

| | Packages with tests | Tests passed | Skipped | Failed | The three mistakes |
|---|---|---|---|---|---|
| Linux | 158 | 736 | 3 | None | All noticed |
| Linux on ARM | 158 | 736 | 3 | None | All noticed |
| Mac with an Intel processor | 158 | 736 | 3 | None | All noticed |
| Windows, first run | 157 | 736 | 2 | **`graceful-fs` stopped, in both builds** | All noticed |
| Windows, second and third run | 158 | 737 | 2 | None | All noticed |

The numbers are the same in both builds. On Windows one more test runs, for a file lock that only Windows has.
The other two skipped tests are programs that another test starts by itself.

**The prediction was wrong twice.** On the Mac all tests of `graceful-fs` pass, and I expected one or two to
fail there. On Windows I expected none.

**What happened on Windows** isn't clear from these runs. Of 737 tests only the last one of `graceful-fs` is
missing, in both builds, and no test says that it failed. So the program stopped in the middle. This
experiment only printed what failed tests say, and now also prints what a test says that has no end. The next
two runs were on other computers, and passed. [NPM-002](../NPM-002-graceful-fs-stops) looked for the reason in
2,700 more runs on Windows, and it never happened again.

[result.txt](result.txt) has the raw output of the first run on Linux and of the one that failed.

## What this doesn't show

- The answers of the originals were recorded on one computer, with Node 25.9.0. Whether other versions of
  Node give the same ones is Q-05.
- The inputs are always the same, so a mistake that none of them reaches stays hidden. Q-04 is for that.
- Three planted mistakes show that the tests can fail. They don't show how many mistakes the tests miss,
  which is Q-06.
