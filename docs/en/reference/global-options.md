[Index](../README.md) · [Reference](README.md) · [Español](../../es/reference/global-options.md)

# Global options

They work in every command.

| Option | Effect |
|---|---|
| `--config <path>` | Use another configuration file. |
| `--profile <name>` | Bitwarden account to use. |
| `--no-input` | Never ask; if something is missing, fail naming the option. |
| `--json` | JSON output, where supported. |
| `-v`, `--verbose` | More detail. |
| `-y`, `--yes` | Assume "yes" for non destructive confirmations. |
| `-h`, `--help` | Command help, with examples. |

```bash
bwkeyssh --no-input --json keys list
bwkeyssh host add --help
```
