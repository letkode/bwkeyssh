[Index](../README.md) · [Keys](README.md) · [Español](../../es/keys/export.md)

# keys export: export a key

Writes the **private** key to a file, for tools that require one.

> This is the **only** command that leaves a private key on disk. Delete the copy when you no longer need it.

```bash
bwkeyssh keys export [name] [options]
```

## Options

| Option | Effect |
|---|---|
| `-f`, `--format` | `openssh`, `pem` or `ppk` (PuTTY, WinSCP, FileZilla). |
| `-o`, `--output` | Destination folder (default: current). |
| `--ppk-version` | 2 or 3 (default 3). |
| `--passphrase-file` | Passphrase to encrypt with. |
| `--no-passphrase` | Not encrypted. |
| `--force` | Overwrite without asking. |

It asks for a passphrase by default. The file gets `0600` permissions.

## Examples

```text
$ bwkeyssh keys export web-server -f ppk --no-passphrase -o .
Exported /home/ana/web-server.ppk (ppk, without a passphrase)
Remember to delete this copy when the tool no longer needs it: the private key must not stay on disk.
```

```bash
bwkeyssh keys export web-server -f ppk -o ~/Downloads
bwkeyssh keys export web-server -f ppk --ppk-version 2 --passphrase-file ./pass.txt
```
