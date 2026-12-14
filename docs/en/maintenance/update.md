[Index](../README.md) · [Maintenance](README.md) · [Español](../../es/maintenance/update.md)

# update: update

Downloads the latest release and replaces the program.

```bash
bwkeyssh update [--check] [--force]
```

| Option | Effect |
|---|---|
| `--check` | Only says whether there is a new version. |
| `--force` | Reinstall the latest even if not newer. |

```bash
bwkeyssh update --check
bwkeyssh update
```

Signature and checksum are verified before installing. On WSL it also updates `bwkeyssh.exe` and restarts the bridge. A native Windows installation is updated from PowerShell.
