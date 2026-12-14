[Índice](../README.md) · [Mantenimiento](README.md) · [English](../../en/maintenance/update.md)

# update: actualizar

Descarga la última versión publicada y reemplaza el programa.

```bash
bwkeyssh update [--check] [--force]
```

| Opción | Efecto |
|---|---|
| `--check` | Solo dice si hay una versión nueva. |
| `--force` | Reinstala la última aunque no sea más nueva. |

```bash
bwkeyssh update --check
bwkeyssh update
```

Verifica la firma y el checksum antes de instalar. En WSL actualiza también `bwkeyssh.exe` y reinicia el puente. Una instalación de Windows nativo se actualiza desde PowerShell.
