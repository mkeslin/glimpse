# Glimpse

A small standalone port of the Glimpse console application. It keeps the same words, prompts, menu, progress marks, and hidden replies. The person who receives an executable does not need Go, .NET, or a network connection.

Nothing typed into the program is saved or sent anywhere. A feedback rating is read and discarded.

## Prerequisites

Building requires Go 1.27.4 or newer. The module asks the `go` command for that toolchain. Cgo is not used.

Running a finished executable has no prerequisites beyond the operating system.

## Local development

From this directory:

```powershell
go run .
```

Response text lives in `content.go`. The C# project in the parent directory is left unchanged.

## Build

From this directory, in PowerShell:

```powershell
.\build.ps1
```

If script execution is disabled:

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1
```

The script sets `CGO_ENABLED=0` and builds with `-trimpath -buildvcs=false -ldflags="-s -w"`. `-buildvcs=false` keeps the binary from recording a git revision. Results go in `dist\`.

| System | Architecture | File |
|---|---|---|
| Windows | AMD64 | `Glimpse-Windows-x64.exe` |
| Windows | ARM64 | `Glimpse-Windows-arm64.exe` |
| macOS | Apple Silicon | `Glimpse-Mac-AppleSilicon` |
| macOS | Intel | `Glimpse-Mac-Intel` |
| Linux | AMD64 | `Glimpse-Linux-x64` |

Each build also gets a zip archive with the same base name. The macOS and Linux archives store Unix mode `0755`, so a normal unzip keeps them executable. Windows archives store mode `0644`.

A single macOS binary that runs on both Intel and Apple Silicon is not produced. Go does not emit a universal Mach-O file, and combining the two builds needs `lipo`, which is a macOS tool. Ship the matching archive instead.

## Recipients

### Windows

Unzip `Glimpse-Windows-x64.zip` on a 64-bit PC, or `Glimpse-Windows-arm64.zip` on a Windows ARM device. Double-click the `.exe`, or run it from PowerShell or Windows Terminal.

The executable is not code-signed. SmartScreen may say Windows protected your PC. Choose **More info**, then **Run anyway**. If the file is blocked after download, open its Properties and select **Unblock**.

### macOS

Unzip `Glimpse-Mac-AppleSilicon.zip` on Apple Silicon, or `Glimpse-Mac-Intel.zip` on an Intel Mac. In Terminal:

```sh
chmod +x Glimpse-Mac-AppleSilicon
./Glimpse-Mac-AppleSilicon
```

Use the Intel filename on an Intel Mac. `chmod` is only needed if the unzip tool dropped the executable bit.

The binaries are not signed or notarized. Gatekeeper may say the developer cannot be verified. Control-click the file, choose **Open**, and confirm, or allow it under **System Settings > Privacy & Security**. For a file that still will not start because it was downloaded:

```sh
xattr -d com.apple.quarantine Glimpse-Mac-AppleSilicon
```

Notarization needs an Apple Developer account and cannot be done from this Windows build.

### Linux

```sh
chmod +x Glimpse-Linux-x64
./Glimpse-Linux-x64
```

## Using it

The opening screen waits for Enter. The menu takes a module number. `0`, `00`, and `exit` leave. Inside a module, type `n`, `m`, or `q` and press Enter. Those letters are not single-key shortcuts.

At the selection prompt, `george`, `oscar`, and `modicum` open the same hidden replies as the original program.

Screen clearing and the cyan heading use ANSI sequences. On Windows the program enables virtual-terminal processing and UTF-8 output while it runs, then restores the previous code page. The original C# program leaves the console on UTF-8. Wrapping is left to the terminal, as it is in the C# program. There is no separate animation: the original console application does not delay between lines.
