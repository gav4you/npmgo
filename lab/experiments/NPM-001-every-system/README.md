# NPM-001 Do all ports pass their tests on every system?

| | |
|---|---|
| **Question** | Do all ports pass their tests on Linux, Windows, a Mac and a computer with an ARM processor, and do the tests notice a mistake there? |
| **Answer** | Open |
| **Evidence** | … Level 0 to 5 as in the lab's README, such as "Level 2: one run on Linux" |
| **Decision** | … What do we keep, change or drop because of it? |
| **Repeat it** | `go run .` on Linux, Windows, Mac and ARM, every week |
| **Date** | 25 December 2026 |
| **Next** | … The questions on the board that this leads to, such as Q-01 |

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
