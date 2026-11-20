# Run the Go course

For the [17-chapter Go course](course/README.md), choose a host setup below,
then [open the repository and run the first program](#open-the-repository-and-run-the-first-program).
Follow the calculation in [Chapter 01](course/01-reading-go-expressions.md).

## What the evidence means

- **Locally executed:** representative commands and controlled failures on
  macOS ARM64 with Go 1.27.3. This is evidence from one machine.
- **Officially documented, not locally exercised:** the other host routes
  below are supported by upstream documentation; these course commands
  have not been run here on those hosts.
- **Conditional:** distribution packages and race instrumentation require
  additional version or toolchain checks.
- **Unverified/unsupported:** no course compatibility claim is made for
  unlisted hosts. WSL1 is unsupported by Go; native Windows ARM64 race
  instrumentation is not a supported route in the detector's target list.

## Minimum tools

You need an installed **Go 1.27 or newer**, a terminal with a shell or command
prompt, a text editor, and a copy of this repository. [go.mod](go.mod)
declares `module example.com/go-lab` and `go 1.27.0`, with no third-party
dependencies. Git helps obtain copies and make disposable practice checkouts;
Go does not need Git to execute these examples once the files are present.

The baseline lessons need no `go mod download`, `go get`, or `go mod tidy`;
no Docker, Node, database, cloud credentials, API keys, background service,
deployment tools, or account enrollment. Use the latest compatible
security-patched Go release meeting the module minimum. Go 1.27.3 is the
locally tested version, not a recommendation to pin an older patch: the
[release history](https://go.dev/doc/devel/release) lists 1.27.4 with security
fixes as of 2026-11-17.

## Choose a host and installation route

Installation changes your machine. Choose one route appropriate to your
existing setup, check the current vendor instructions, and verify the
selected executable afterward. The checks in this guide did not install
or upgrade anything.

| Host | Go requirement and route | Evidence |
| --- | --- | --- |
| macOS, Apple Silicon (`darwin/arm64`) | Go 1.27 requires macOS 13 Ventura or newer. Choose the ARM64 `.pkg` from the official downloads. | Locally executed with Go 1.27.3; installer route documented. |
| macOS, Intel (`darwin/amd64`) | Same OS minimum; choose the x86-64 `.pkg`. | Officially documented, not locally exercised. |
| Linux, x86-64 or ARM64 (`linux/amd64`, `linux/arm64`) | Upstream lists Linux kernel 3.2 or later; choose the matching Linux archive and follow the official installation instructions. | Officially documented, not locally exercised. |
| Native Windows | Windows 10+ or Server 2016+; select the matching available Windows installer, normally `.msi`, from the downloads. | Officially documented, not locally exercised; race support is narrower. |
| WSL2 | Treat it as a Linux guest: install Linux Go inside WSL2 and use a Linux checkout/path. | Officially documented Linux route, not locally exercised in WSL. |

Use the Go project's [installation guide](https://go.dev/doc/install),
[downloads](https://go.dev/dl/), and
[minimum requirements](https://go.dev/wiki/MinimumRequirements) together.
Verify the OS, architecture, and selected release; newer releases can change
requirements. Do not treat a package manager's minimum host requirement as
overriding the Go release's own minimum.

On macOS, the official `.pkg` is the primary route. If you already use
**Homebrew**, its independent alternative is `brew install go`; the
[formula](https://formulae.brew.sh/formula/go) listed 1.27.4 on the reference
date. If you already use **MacPorts**, its independent alternative is
`sudo port install go`; the [port page](https://ports.macports.org/port/go/)
listed the 1.27 series. These are alternatives, not sequential steps, and
neither package manager is required. MacPorts also has a
[versioned go-1.27 port](https://ports.macports.org/port/go-1.27/), documented
as installing `go-1.27` and `gofmt-1.27` alongside other versions. Installing
it does not establish which tool runs when you type `go`.

On Linux, inspect your kernel and architecture with `uname -sr` and
`uname -m`. Distribution package managers are **conditional alternatives**:

| Existing distribution | Package metadata to inspect before installing |
| --- | --- |
| Debian/Ubuntu (`apt`) | `golang-go` varies by release. [Debian trixie](https://packages.debian.org/trixie/golang-go) lists a 1.24 default; [Ubuntu noble](https://packages.ubuntu.com/noble/golang-go) lists 1.22. Neither default meets this course's minimum. |
| Fedora (`dnf`) | The [golang package](https://packages.fedoraproject.org/pkgs/golang/golang/) lists 1.26.10 for Fedora 44 and 1.27.4 for Fedora 45. Check your actual release and enabled repositories. |
| Arch (`pacman`) | The [x86-64 extra/go package](https://archlinux.org/packages/extra/x86_64/go/) lists 1.27.4. Verify the current package and your architecture. |

These are reference-date observations, not promises about every release or
mirror. Prefer the official upstream route when the distribution version
is too old. Do not enable backports globally or delete an existing Go tree
as a routine response to a version mismatch. Identify who manages the old
installation before replacing it.

On macOS/Linux, `command -v go` identifies the executable selected by your
shell. On Windows PowerShell, use `Get-Command go`; in cmd, use `where go`.
Reopen a terminal after an installer changes PATH, then check again. In
WSL2, check inside the Linux shell: a Windows `go.exe` inherited through
PATH is not the Linux toolchain.

## Open the repository and run the first program

Use the complete local source folder provided to you. Open a terminal in the
repository root, the directory containing `go.mod`, `README.md`,
`lessons/`, and `course/`. If your provided folder is named `go-lab`, enter
that folder rather than its parent.

For a POSIX shell such as sh, bash, or zsh, run each line from that root:

```sh
GOTOOLCHAIN=local go version
GOTOOLCHAIN=local go env GOOS GOARCH GOMOD GOTOOLCHAIN
GOTOOLCHAIN=local go run ./lessons/001-read-expression/main.go
```

Read the version: `go1.27.0` or later meets the module minimum; `go1.26.x`
does not. `GOMOD` should name this copy's `go.mod`, and `GOTOOLCHAIN` should
be `local`. `GOOS` and `GOARCH` should describe your intended target. The
last command should exit successfully and print exactly:

```text
5
```

There is a newline after `5`. The program compiles and runs its `main`
function, verifying this small expression and output path. It does not
verify every lesson, run tests, or establish race-tool availability.

`GOTOOLCHAIN=local` is shell environment syntax, not Go code. It selects the
installed toolchain and prevents automatic toolchain downloads; an
insufficient local compiler should fail visibly. See the official
[toolchain selection documentation](https://go.dev/doc/toolchain).
The POSIX prefix applies to that command only.

In **Windows PowerShell**, use this equivalent from the same repository root:

```powershell
$env:GOTOOLCHAIN = 'local'
go version
go env GOOS GOARCH GOMOD GOTOOLCHAIN
go run ./lessons/001-read-expression/main.go
$LASTEXITCODE
```

The final value should be `0`. The environment assignment affects the
current PowerShell process and its child commands; close this terminal
when finished to discard that session setting. In **cmd**, use
`set GOTOOLCHAIN=local` first and `echo %ERRORLEVEL%` immediately after the
Go command. Do not paste POSIX prefixes or PowerShell assignments into cmd.

## Run tests that actually check behavior

An explicit filename selects that file. A package path selects the package's
files, so it matters when a lesson spans several files. Follow each chapter's
exact invocation. `go run` does not run `_test.go` files. Some `main`
functions are silent, and a successful benchmark is not a stdout assertion.

From the repository root, in a POSIX shell:

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestFirstMatch$' ./lessons/083-first-match-search
GOTOOLCHAIN=local go test -v -count=1 -timeout=10s -run '^TestCancelResource$' ./lessons/105-cancel-owned-resource
```

For PowerShell or cmd after setting `GOTOOLCHAIN` as above, omit the
`GOTOOLCHAIN=local` prefix. PowerShell accepts these single-quoted test
selectors; in cmd, use double quotes around each selector instead.

Each command should exit `0`. Confirm both `=== RUN   TestFirstMatch` and
`--- PASS: TestFirstMatch`, or the corresponding `TestCancelResource`
markers. Elapsed times vary. An unmatched `-run` selector can exit `0`
without running your intended test; a package summary alone is insufficient.
`-count=1` avoids cached successful test results.

The [first-match search test](lessons/083-first-match-search/main_test.go) checks
first-match and boundary cases. The
[canceled-resource test](lessons/105-cancel-owned-resource/main_test.go) checks
acquisition, receipt, closure, and cleanup. It opens
[fixture.txt](lessons/105-cancel-owned-resource/fixture.txt) relative to the
package directory. `go test` runs the test binary in that directory, even
when you invoke the package from the module root. Running the resource example's
silent `main` from the root does not make that fixture lookup equivalent
or assert its result. The [Go command reference](https://pkg.go.dev/cmd/go)
documents test working directories, selection, and caching.

These focused checks are not a comprehensive whole-course test suite.
Use the [course index](course/README.md) and the commands in each chapter to
observe each lesson's stated behavior.

## Verify race instrumentation before advanced exercises

First inspect the target and toolchain, from the repository root:

```sh
GOTOOLCHAIN=local go env GOOS GOARCH CGO_ENABLED CC
```

The official [race detector requirements](https://go.dev/doc/articles/race_detector)
require CGO enabled. Relevant supported targets include macOS and Linux
on amd64/arm64 and Windows on amd64. Non-Darwin hosts also need an installed
C compiler. On Linux, use a suitable GCC/Clang toolchain. On Windows,
the compiler must incorporate MinGW-w64 runtime libraries version 8 or
later; the official page gives its library-probe command. Native Windows
ARM64 race support is not promised. Inspect the compiler named by `CC`
before assuming availability; `CGO_ENABLED=1` alone proves nothing ran.
On macOS, inspect `command -v cc` and `cc --version` when investigating
C-toolchain issues. Apple command-line developer tools are needed only
when the chosen build needs them, not as a blanket prerequisite for the
opening examples.

Then run these POSIX-shell commands from the repository root:

```sh
GOTOOLCHAIN=local go test -race -v -count=1 -timeout=10s -run '^TestRaceSmoke$' ./lessons/100-race-tool-smoke
GOTOOLCHAIN=local go test -race -v -count=1 -timeout=10s -run '^TestReadySet$' ./lessons/106-simultaneous-readiness
```

Use the earlier shell adaptation for Windows. Require exit `0`, the named
`RUN`/`PASS` markers, and no race report. The first test demonstrates local
instrumented compilation and execution. The second accepts either an empty
result or `[7]`: cancellation has no guaranteed priority over another ready
select case. It does not require both outcomes to appear. A quiet race run
only covers accesses executed in that run; it cannot prove universal race
freedom.

## Recognize intended failures

Keep source changes in a fresh
[disposable practice checkout](course/README.md#create-a-disposable-practice-checkout).
That workflow clones local committed history without a remote server. Run
the unchanged baseline first, make only the stated variation in the copy,
capture its exit status and diagnostic, then recheck the unchanged baseline.

| Observation | What to establish |
| --- | --- |
| Compiler rejection | The requested source change violates a language/type rule; execution never started. |
| Vet failure | A static check rejected a suspicious operation; distinguish it from compiler rejection. |
| Assertion failure | The named test executed and reported a mismatch. |
| Panic | Execution reached a runtime failure; read its cause and stack. |
| Bounded blocking | The specified operation cannot proceed; require the expected blocked stack and termination reason. |
| Race diagnosis | Instrumented execution reported conflicting accesses; an unexpected numeric result is not the oracle. |

For the [bounded rendezvous](lessons/094-bounded-blocking/main.go), removing only `go` from the
worker invocation makes the synchronous unbuffered send block before its
matching receive. In the disposable checkout root, use [`TestRendezvous`](lessons/094-bounded-blocking/main_test.go):

```sh
GOTOOLCHAIN=local go test -v -count=1 -timeout=2s -run '^TestRendezvous$' ./lessons/094-bounded-blocking
```

The unchanged baseline passes. The prescribed variation must fail with
timeout/blocked-send evidence (or a deadlock report establishing the same
cause). `-timeout=2s` bounds test execution, not compilation. The [blocked-rendezvous exercise](course/14-channels-goroutines-and-joins.md#6-a-blocked-rendezvous-is-a-reachability-problem)
allows a separate 60-second command/build bound if needed; reaching that
outer bound does not demonstrate the intended blocking behavior. Never
launch the blocking variation with an unbounded `go run`.

For the [shared-counter experiment](lessons/102-race-negative/main.go), remove only the increment's
mutex guards in a disposable copy, retaining the launch/join protocol.
After the race smoke check succeeds, run [`TestCounterRace`](lessons/102-race-negative/main_test.go) from that copy's root:

```sh
GOTOOLCHAIN=local go test -race -v -count=1 -timeout=10s -run '^TestCounterRace$' ./lessons/102-race-negative
```

The guarded baseline passes; the changed case needs a real conflicting-access
race report and nonzero exit. No final count is promised. Follow the [race diagnostic procedure](course/16-mutexes-races-and-the-detector.md#3-remove-precisely-the-guard-not-the-experiments-meaning).
Start with one bounded attempt. If silent, inspect instrumentation and accesses; permit
at most two additional bounded diagnostic runs, then record that the race
was not demonstrated. Do not retry indefinitely or accept silence as proof.

## Troubleshoot the smallest relevant cause

| Symptom | Check → likely cause → safe next step |
| --- | --- |
| `go` not found | Inspect executable resolution → missing installation/PATH entry → follow your selected installer's instructions and reopen the terminal. |
| Wrong version or toolchain fetch | Use `GOTOOLCHAIN=local` with `go version` → old selected compiler or automatic selection → choose a compatible installed version; do not lower `go.mod`. |
| Missing/wrong module | Inspect the working directory and `go env GOMOD` → wrong folder → enter this copy's root; do not create a replacement module. |
| Undefined helper or unexpected files | Compare explicit filenames with the chapter's package command → wrong file set → use the exact documented invocation. |
| No named `RUN` marker | Compare the selector with the test name → unmatched test or wrong package → correct the selector and rerun with `-v -count=1`. |
| Fixture acquisition failed | Check `fixture.txt` and test working directory → incomplete copy or incorrect invocation → restore the original fixture from your provided copy and use the package test. |
| `-race` unsupported or compiler error | Inspect target, CGO and CC → unsupported target, disabled CGO or incompatible compiler → resolve that prerequisite before proceeding; an uninstrumented pass is not a substitute. |
| Compile/vet/panic/block/race failure | Compare the diagnostic with the chapter's expected category → intended variation or unrelated failure → preserve evidence and return to the clean baseline; investigate unexpected causes. |
| Apparently stale results | Check for cached test output → test caching → use `-count=1`; do not clear all caches. |

Avoid broad permission changes, destructive repository resets, or disabling
security controls as troubleshooting steps. When reporting an unexpected
failure, include the Go version, target, working directory, exact command,
stdout/stderr, and immediate exit status; exclude credentials and private
environment values.

## Reference date

Official Go and package-maintainer pages linked above were checked on
**2026-11-17**. They describe platform/tool behavior, while the locally
executed label describes this project's representative replays. Instructions
and package versions can change. For version-matched local documentation,
run `go env GOROOT` and look under that directory for `doc/go_spec.html`
and `doc/go_mem.html`. Use `go doc fmt.Println` to inspect a library contract
and `go help test` or `go help testflag` for command behavior. The
[module reference](https://go.dev/ref/mod#go-mod-file-go) explains why the
`go` directive is a minimum requirement.
