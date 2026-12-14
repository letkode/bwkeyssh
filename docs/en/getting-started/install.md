[Index](../README.md) · [Getting started](README.md) · [Español](../../es/getting-started/install.md)

# Install

Requirements and download for each system.

## Requirements

| Component | Minimum version | Notes |
|---|---|---|
| Bitwarden desktop | 2025.1.2 | With the SSH agent enabled (Settings → *Enable SSH agent*). On macOS use the `.dmg` from Bitwarden's site: the App Store build has no agent. |
| Bitwarden CLI (`bw`) | 2025.1.2 | Logged in (`bw login`). If missing, [`setup`](setup.md) offers to install it. |
| `ssh` | system's | OpenSSH. |

On Windows and WSL the Windows `ssh-agent` service must be disabled.

## Linux and WSL

```bash
cd "$(mktemp -d)"
base=https://github.com/letkode/bwkeyssh/releases/latest/download
curl -fLO "$base/bwkeyssh_linux_amd64" && curl -fLO "$base/checksums.txt"
sha256sum -c --ignore-missing checksums.txt
mkdir -p ~/.local/bin && install -m 0755 bwkeyssh_linux_amd64 ~/.local/bin/bwkeyssh
bwkeyssh setup
```

On ARM use `bwkeyssh_linux_arm64`. On macOS use `bwkeyssh_darwin_arm64` (Apple Silicon) or `bwkeyssh_darwin_amd64` (Intel) and `shasum -a 256`.

## Windows (PowerShell)

```powershell
$dir = "$env:LOCALAPPDATA\bwkeyssh\bin"
New-Item -ItemType Directory -Force $dir | Out-Null
curl.exe -fL -o "$dir\bwkeyssh.exe" https://github.com/letkode/bwkeyssh/releases/latest/download/bwkeyssh_windows_amd64.exe
[Environment]::SetEnvironmentVariable("Path", [Environment]::GetEnvironmentVariable("Path","User") + ";$dir", "User")
# open a new terminal
bwkeyssh setup
```

## Check

```text
$ bwkeyssh version
bwkeyssh v0.4.0 (commit 217822e)
```

Next: [set up the machine](setup.md).
