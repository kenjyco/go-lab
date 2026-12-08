# Go Lab operators guide

## What you need

A terminal, a text editor, and **Go 1.27.0 or newer**. The first lesson
uses only Go’s standard library. Already have Go? [Get the course files](#get-go-lab).

## Install Go

Follow the steps for [macOS](#macos), [Linux](#linux),
[Windows](#native-windows), or [Linux on Windows (WSL2)](#wsl2),
then [get Go Lab](#get-go-lab). Choose a supported release with the latest
security fixes. [Go release history](https://go.dev/doc/devel/release)

### macOS

Go 1.27 requires macOS 13 Ventura or later. Use the installer below, or
choose [Homebrew](#homebrew) or [MacPorts](#macports) if you already use one.
[Go platform requirements](https://go.dev/wiki/MinimumRequirements)

#### Official macOS installer

1. In **About This Mac**, look for an Apple chip or an Intel processor.
2. Download the macOS `.pkg` for your Mac. Choose ARM64 for Apple Silicon
   or x86-64 (`amd64`) for Intel. [Go downloads](https://go.dev/dl/)
3. Open the package, follow the prompts, then reopen Terminal and
   [get Go Lab](#get-go-lab). [Installer details](https://go.dev/doc/install)

#### Homebrew

With Homebrew set up, run this in Terminal.

```sh
brew install go
```

The formula listed Go 1.27.4. Homebrew’s supported Apple Silicon setup requires
macOS 15 or newer. Intel is Tier 3. [Go formula](https://formulae.brew.sh/formula/go) ·
[Homebrew installation and shell setup](https://docs.brew.sh/Installation)

#### MacPorts

Install the developer tools and MacPorts package for your macOS version.
Open a new terminal and install the ordinary Go port. [MacPorts setup](https://www.macports.org/install.php)

```sh
sudo port install go
```

The [ordinary port](https://ports.macports.org/port/go/) provides `go` (1.27 series).
If you need the [versioned port](https://ports.macports.org/port/go-1.27/) instead,
install it as follows and use `go-1.27` for the course commands.

```sh
sudo port install go-1.27
go-1.27 version
```

### Linux

Choose [Debian or Ubuntu](#debian-and-ubuntu), [Fedora](#fedora), or
[Arch](#arch-linux). If your package is too old, use the
[official Go archive](#official-upstream-linux-archive).

#### Debian and Ubuntu

Refresh the package list and check the `Candidate` version.

```sh
sudo apt update
apt-cache policy golang-go
```

In a candidate such as `2:1.24~2`, the Go version is 1.24. If there’s no
candidate or it’s below 1.27.0, use the [Linux archive](#official-upstream-linux-archive).
Otherwise install the package.

```sh
sudo apt install golang-go
```

Defaults vary. On amd64 and arm64, [Debian 13](https://packages.debian.org/trixie/golang-go)
offered 1.24 and [Ubuntu 24.04](https://packages.ubuntu.com/noble/golang-go) offered
1.22. [Ubuntu 26.04 on arm64](https://packages.ubuntu.com/resolute/arm64/golang-go) offered 1.26.

#### Fedora

Check the version available for your release.

```sh
dnf info golang
```

Fedora 45 listed 1.27.4. Fedora 43 and 44 listed 1.26.11. If yours offers
less than 1.27.0, use the [Linux archive](#official-upstream-linux-archive).
Otherwise install Go. [Fedora packages](https://packages.fedoraproject.org/pkgs/golang/golang/)

```sh
sudo dnf install golang
```

#### Arch Linux

Install Go as part of the normal full system upgrade.

```sh
sudo pacman -Syu go
```

Extra listed `2:1.27.4-1` for x86-64. [Arch package](https://archlinux.org/packages/extra/x86_64/go/) ·
[pacman manual](https://man.archlinux.org/man/pacman.8)

#### Official upstream Linux archive

Check your CPU and kernel. Go requires Linux 3.2 or newer on x86-64 and ARM64.
[Go platform requirements](https://go.dev/wiki/MinimumRequirements)

```sh
uname -m
uname -r
```

Download the Linux `.tar.gz` for your CPU. Choose `linux-amd64` for
`x86_64` or `linux-arm64` for `aarch64`. [Go downloads](https://go.dev/dl/)

Replace the example filename with your download’s path. This extracts Go
into a fresh folder in your home directory and selects it for this terminal.
[Go installation instructions](https://go.dev/doc/install)

```sh
archive="$HOME/Downloads/go1.27.4.linux-amd64.tar.gz"
go_dir=$(mktemp -d "$HOME/go-sdk.XXXXXX") &&
  tar -xzf "$archive" -C "$go_dir" &&
  export PATH="$go_dir/go/bin:$PATH" &&
  printf 'Go bin directory: %s\n' "$go_dir/go/bin"
```

Keep this terminal open to [get Go Lab](#get-go-lab). For future terminals,
put the printed directory first on PATH in your shell’s startup file.

### Native Windows

Use Windows 10 or newer, or Windows Server 2016 or newer. [Go platform requirements](https://go.dev/wiki/MinimumRequirements)

1. Open **Settings → System → About** and read **System type**.
2. Download the Windows `.msi` for x64 (`amd64`), ARM64 (`arm64`), or
   32-bit x86 (`386`), matching your system. [Go downloads](https://go.dev/dl/)
3. Run the installer. Reopen PowerShell or Command Prompt and
   [get Go Lab](#get-go-lab). [Installer details](https://go.dev/doc/install)

### WSL2

On Windows 10 build 19041 or later, or Windows 11, install Ubuntu from
**PowerShell as Administrator**. If you already have a distribution, skip
to the version check. [Microsoft’s WSL instructions](https://learn.microsoft.com/windows/wsl/install)

```powershell
wsl --install -d Ubuntu
```

Restart if prompted, open Ubuntu, and create your Linux username and password.
Back in **PowerShell**, check that your distribution shows version `2`.

```powershell
wsl --list --verbose
```

If it shows `1`, convert it. Substitute the name in your list for `Ubuntu`.

```powershell
wsl --set-version Ubuntu 2
```

Switch to the **Linux terminal**. Start in your Linux home directory,
then [install Linux Go](#linux) and [get Go Lab](#get-go-lab) there.
[Working with WSL files](https://learn.microsoft.com/windows/wsl/filesystems)

```sh
cd ~
```

## Get Go Lab

Choose one way to get the files, then [check your environment](#check-your-environment).

### With a ZIP

Choose **Code → Download ZIP** on the [Go Lab repository](https://github.com/kenjyco/go-lab).
Extract the ZIP and open a terminal in the extracted folder, usually
`go-lab-main`. The ZIP works without Git and contains no commit history.
[GitHub archive details](https://docs.github.com/en/repositories/working-with-files/using-files/downloading-source-code-archives)

### With Git

Open a terminal where you want to keep the course. Clone it, then enter the folder.

```sh
git clone https://github.com/kenjyco/go-lab.git
cd go-lab
```

## Check your environment

Open the folder containing `go.mod`, `course/`, and `lessons/`. Run these
two commands there.

```sh
go version
go env GOMOD
```

Look for **Go 1.27.0 or newer** and the path to **this folder’s [go.mod](go.mod)**.
In WSL2 the version line should say `linux`. If the module path is wrong,
enter the extracted or cloned folder and try again. If Go is missing or
the version or platform is unexpected, [check which Go you’re using](#check-which-go-you-are-using).

## Open the repository and run the first program

Run Lesson 001 from the folder containing `go.mod`.

```sh
go run ./lessons/001-read-expression/main.go
```

You should see one line.

```text
5
```

Open [Chapter 01](course/01-reading-go-expressions.md) to try changing one
operand. If you still need Go or the course files, [start with setup](#what-you-need).

## Practice, testing and troubleshooting

<a name="create-a-standalone-practice-checkout"></a>

### Try a change

Your cloned or downloaded Go Lab folder is your practice copy. Try changing
one operand in Lesson 001, save the file, and run it again. Use Undo in your
editor and save to try the original version again. No commit is needed.

### Check which Go you are using

Find the executable your terminal uses.

macOS, Linux, or WSL2

```sh
command -v go
```

PowerShell

```powershell
Get-Command go
```

Command Prompt

```bat
where go
```

If Go is missing or the path is wrong, follow your installer’s PATH
instructions, then reopen the terminal. In WSL2, select the Linux executable
if you see a Windows `go.exe`.

Go can select another toolchain on PATH or download one to meet a module
or workspace requirement. To check the bundled toolchain, use local-only
mode. If it is too old, upgrade Go and keep the course’s `go.mod` intact.
[Toolchain selection](https://go.dev/doc/toolchain)

From the course root in sh, bash, or zsh, the prefix applies to each command.
The environment check prints the target OS, CPU, module path, and toolchain setting.

```sh
GOTOOLCHAIN=local go version
GOTOOLCHAIN=local go env GOOS GOARCH GOMOD GOTOOLCHAIN
GOTOOLCHAIN=local go run ./lessons/001-read-expression/main.go
```

On native Windows, open a fresh terminal in the course root and set the
variable once for that session.

PowerShell

```powershell
$env:GOTOOLCHAIN = 'local'
```

Command Prompt

```bat
set "GOTOOLCHAIN=local"
```

Repeat the [environment check](#check-your-environment) and
[first run](#open-the-repository-and-run-the-first-program). For later
examples, omit the POSIX prefix in this shell. Close the shell to discard
the setting.

### Run tests that actually check behavior

Run the chapter’s test command from the folder containing `go.mod`. Look for
the named test in both the `RUN` and `PASS` lines. A command can succeed even
when its selector matches nothing. [Chapter 12 walks through a named test](course/12-testing-vet-and-executable-evidence.md#1-assert-a-value-without-printing-it).

In sh, bash, zsh, or PowerShell, keep the single quotes around a selector
such as `'^TestDouble$'`. In Windows Command Prompt, use `"^TestDouble$"`.

### Verify race instrumentation before advanced exercises

Before Chapter 16, check the target, cgo setting, and configured C compiler.

```sh
go env GOOS GOARCH CGO_ENABLED CC
```

The race detector requires a supported target and `CGO_ENABLED=1`. Course
targets include macOS and Linux on amd64 or arm64, and Windows on amd64.
Linux needs a C compiler. On Windows the compiler must include MinGW-w64
runtime libraries version 8 or later. [Go race detector requirements](https://go.dev/doc/articles/race_detector)

Run [Chapter 16’s race-enabled smoke test](course/16-mutexes-races-and-the-detector.md#1-establish-that-the-race-enabled-test-really-executes).
Continue to the race exercises only after `TestRaceSmoke` runs with `-race`
and passes without a race report.

### Recognize intended failures

Run the original example first. After the chapter’s edit, check that the
failure reports the cause the chapter predicts. [Chapter 12](course/12-testing-vet-and-executable-evidence.md#3-vet-can-reject-the-test-build-before-execution)
shows how a vet diagnostic differs from a failed test assertion.

- In [Chapter 14’s blocking experiment](course/14-channels-goroutines-and-joins.md#6-a-blocked-rendezvous-is-a-reachability-problem),
  use only the specified `TestRendezvous` command with `-timeout=2s`. Never
  use `go run` for the blocking variation. A build timeout alone cannot
  show that the send blocked.
- In [Chapter 16’s shared-counter experiment](course/16-mutexes-races-and-the-detector.md#3-remove-precisely-the-guard-not-the-experiments-meaning),
  keep the bounded `-race` command and stop after at most three attempts.
  A race report identifies the conflicting accesses. A quiet run covers
  only the accesses observed in that run.

### Troubleshoot the smallest relevant cause

For a missing Go command or the wrong module path, repeat the
[environment check](#check-your-environment). For an undefined helper or
missing fixture, check the chapter’s working directory and filenames.
Avoid broad permission changes, repository resets, or disabling security
controls. If you share an error, leave out credentials and private paths.

## Reference date

Package versions and platform requirements were checked on December 8, 2026,
when 1.27.4 was the latest Go 1.27 patch. Local course runs used Go 1.27.3
on macOS ARM64. Installer steps come from the linked maintainers’ instructions.

To find the specification and memory model for your installed Go, locate its directory.

```sh
go env GOROOT
```

Look for `doc/go_spec.html` and `doc/go_mem.html` under that directory.
For library contracts and command behavior, use the built-in help.

```sh
go doc fmt.Println
go help test
go help testflag
```

The [Go module reference](https://go.dev/ref/mod#go-mod-file-go) explains
the minimum toolchain version in `go.mod`.
