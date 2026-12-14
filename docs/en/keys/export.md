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
Exportada /home/ana/web-server.ppk (ppk, sin passphrase)
Recuerda borrar esta copia cuando la herramienta ya no la necesite: la llave privada no debe quedar en el disco.
```

```bash
bwkeyssh keys export web-server -f ppk -o ~/Downloads
bwkeyssh keys export web-server -f ppk --ppk-version 2 --passphrase-file ./pass.txt
```
