# The board

What we want to know about npmgo. The question that could stop it comes first, and of these the one with
the cheapest test. The [handbook](README.md) says how a question becomes an experiment. What the project
did before the lab is in [PROGRESS.md](../PROGRESS.md), and its plan is in [ROADMAP.md](../ROADMAP.md).

- [What we trust](#what-we-trust)
- [Where it stands](#where-it-stands)
- [Next](#next)
- [Answered](#answered)

## What we trust

| | |
|---|---|
| **This decides what is right** | The original npm package, in Node.js. Its answers are recorded in [parity](../parity) |
| **This has to fail** | A port with a mistake that we planted. The programs `mutate_*.cjs` in [tools](../tools) plant more than a thousand |
| **This says how good it is** | How many of Postiz's 3,972 packages are done, how many differences from the original we know that come without a message, and the time and the memory for the same work as in Node |

## Where it stands

It is **ready** when it has passed gates 1 to 4, and every question in this table and in the
[next one](#next) is answered. The gates and the thirteen questions are those of the
[handbook](README.md#6-the-order-of-operations).

On 25 December 2026, **none of the thirteen is answered and seven are partly.** The ports have been
compared with their originals very carefully. Whether they are better than what people use today has not
been measured, and no program uses one yet.

| Gate | Question | Answered? | Known so far | What is missing |
|---|---|---|---|---|
| 1. The problem is real | 1. Who has this problem, and what does it cost them? | Partly | 43% of Go developers have TypeScript in the same project ([JetBrains, 2026](https://blog.jetbrains.com/go/2026/11/10/state-of-golang-2026/)) | What it costs to run Node next to a Go program: Q-02 |
| | 2. What do they use today, and how good is that? | No | Node next to the Go program, a JavaScript engine that is written in Go, or a Go library for the same job | The same work done in these ways: Q-03 |
| | 3. What is the smallest thing that would already help? | No | About 120 packages are done, but we know no program that uses one | One real program: Q-07 |
| | 4. Which result would make us stop? | No | | Q-02 has to say it before it starts |
| 2. It is right | 5. Does it give the same answer as something that we trust? | Partly | Every port gives the recorded answers of its original. For most of them a program also plants mistakes, and PROGRESS.md says that the tests notice them all | Inputs that are new every time (Q-04), other versions of Node (Q-05), and mistakes that nobody chose (Q-06). The first ports, such as React and chalk, have no planted mistakes |
| | 6. When it can't give the right answer, does it say so? | Partly | PROGRESS.md lists the known limits of every port. Some of them end in another answer without a message: half of an emoji becomes "�", and `util.inspect` gives some objects another name | A message for each of them, or a reason why nobody will meet it |
| 3. It is reliable | 7. How often does it fail? | Partly | On four systems, one of the first twelve runs failed: on Windows the tests of `graceful-fs` stopped ([NPM-001](experiments/NPM-001-every-system)). They never did again in 2,700 runs there ([NPM-002](experiments/NPM-002-graceful-fs-stops)) | The reason: Q-09. Then many runs in a row, with `go run . run -n 300 NPM-001` |
| | 8. What happens when something around it breaks? | Partly | `graceful-fs` was tested with a file system that fails in many ways, and React's streams with a render that is stopped | A reader that goes away in the middle of a stream, and the other ports that wait for something |
| 4. It is better | 9. Where is it better, and where is it worse? | No | Speed, memory and size have not been measured | Q-02 and Q-03 |
| | 10. How far does it go? | Partly | Several ports say how deep a value may be, such as 25,000 lists inside each other for `clsx`. 168 of Postiz's packages need no port, because they have only types or have nothing to do in Go | How large the inputs can get, and what the packages that are left would cost |
| 5. It works on real devices | | Partly | The tests have run on GitHub's computers with Linux, Windows and ARM, and on a Mac with an Intel processor | A Mac with an Apple processor, and the computers that people have |
| 6. Others can use it | 11. Can a stranger use it? | No | Every port says in its code what it translates and where it differs. Only `chalk` has examples, and there is no version to install | Q-08 |
| | 12. Can a stranger repeat our results? | Partly | `go test ./...` compares every port with the recorded answers. To record them again, one has to fetch each package by hand, and needs Node 25.9.0 | One command that fetches the originals and records their answers |
| 7. It is watched | 13. What will break it next year? | No | Until now, nothing ran by itself | NPM-001 runs every week as soon as it's on `main`. Q-05 for new versions of Node |

## Next

| | Question | How we find out | What it needs |
|---|---|---|---|
| Q-09 | Why did the tests of `graceful-fs` stop on one Windows computer? | [NPM-002](experiments/NPM-002-graceful-fs-stops) tried it 2,700 times on five others, and they never did. NPM-001 runs every week, and shows the output of a program that stops | It has to happen again |
| Q-02 | Is a port better than its original in Node, and which result would make us stop? | micromark, chalk and React's rendering in both, with the same inputs: the time for one call and for the first one, the memory, and the size of what has to be installed | Nothing |
| Q-03 | Is a port better than the other ways to do this from Go? | The same inputs through a JavaScript engine that is written in Go, such as goja, and for Markdown through goldmark. How many answers are right, and how long they take | Nothing |
| Q-04 | Do new inputs find a difference that the recorded ones don't show? | A program makes random inputs, and asks the original in Node and the port at the same time. Every week it takes others | Nothing |
| Q-05 | Do the originals still give the recorded answers in the versions of Node that people use? | Record them again with Node 22, 24 and the newest, and compare | Nothing |
| Q-06 | Do the tests notice mistakes that nobody chose? | A program changes a random comparison or number in a port, hundreds of times, and runs the tests | Nothing |
| Q-07 | Does one real program work with a port in place of the original? | Put a port into it, and compare what the program does before and after | **The owner** chooses the program |
| Q-08 | Can a stranger use a port? | They write a small program with nothing but its documentation, and write down where they got stuck | **A person** who didn't build npmgo, and **the owner** for a first version that can be installed |

Under "What it needs" stands in bold what GitHub's computers can't do: a real device, a person who didn't
build the project, or the owner. Numbers are never used again.

## Answered

| | Question | Answer |
|---|---|---|
| Q-01 | Do all ports pass their tests on Linux, Windows, a Mac and a computer with an ARM processor? | Yes on Linux, a Mac and ARM. On Windows the tests of `graceful-fs` stopped in the first run and passed in the next two: [NPM-001](experiments/NPM-001-every-system), and now Q-09 |
