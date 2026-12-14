[Índice](../README.md) · [Primeros pasos](README.md) · [English](../../en/getting-started/install.md)

# Instalar

Requisitos y descarga del programa en cada sistema.

## Requisitos

| Componente | Versión mínima | Notas |
|---|---|---|
| Bitwarden escritorio | 2025.1.2 | Con el agente SSH activado (Ajustes → *Habilitar agente SSH*). En macOS usa el `.dmg` del sitio de Bitwarden: la versión de la App Store no trae el agente. |
| CLI de Bitwarden (`bw`) | 2025.1.2 | Con la sesión iniciada (`bw login`). Si falta, [`setup`](setup.md) ofrece instalarlo. |
| `ssh` | la del sistema | OpenSSH. |

En Windows y WSL, el servicio `ssh-agent` de Windows debe estar deshabilitado.

## Linux y WSL

```bash
cd "$(mktemp -d)"
base=https://github.com/letkode/bwkeyssh/releases/latest/download
curl -fLO "$base/bwkeyssh_linux_amd64" && curl -fLO "$base/checksums.txt"
sha256sum -c --ignore-missing checksums.txt
mkdir -p ~/.local/bin && install -m 0755 bwkeyssh_linux_amd64 ~/.local/bin/bwkeyssh
bwkeyssh setup
```

En ARM usa `bwkeyssh_linux_arm64`. En macOS, `bwkeyssh_darwin_arm64` (Apple Silicon) o `bwkeyssh_darwin_amd64` (Intel) y `shasum -a 256`.

## Windows (PowerShell)

```powershell
$dir = "$env:LOCALAPPDATA\bwkeyssh\bin"
New-Item -ItemType Directory -Force $dir | Out-Null
curl.exe -fL -o "$dir\bwkeyssh.exe" https://github.com/letkode/bwkeyssh/releases/latest/download/bwkeyssh_windows_amd64.exe
[Environment]::SetEnvironmentVariable("Path", [Environment]::GetEnvironmentVariable("Path","User") + ";$dir", "User")
# abre una terminal nueva
bwkeyssh setup
```

## Comprobar

```text
$ bwkeyssh version
bwkeyssh v0.4.0 (commit 217822e)
```

Siguiente paso: [preparar el equipo](setup.md).
