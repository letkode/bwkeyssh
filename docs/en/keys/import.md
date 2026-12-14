[Index](../README.md) · [Keys](README.md) · [Español](../../es/keys/import.md)

# keys import: import keys

Reads private keys from files or folders and creates in Bitwarden the ones that are missing.

```bash
bwkeyssh keys import [paths...] [options]
```

Reads OpenSSH, PEM, PKCS#8 and PuTTY (PPK v2/v3). Without paths it uses `keys.import_dir`.

## Options

| Option | Effect |
|---|---|
| `--dry-run` | Show what would happen, create nothing. |
| `--passphrase-file <file>` | Passphrase of encrypted keys (needed without a terminal). |
| `--org`, `--collection` | Import into an organization collection. |
| `--remove-originals` | Delete files whose key was **confirmed** in Bitwarden. |

## Example

Simulate first:

```text
$ bwkeyssh keys import old-keys --dry-run
IMPORTARÍA old-keys/id_ed25519 — como SSH - id_ed25519
OMITIDA    old-keys/id_ed25519.pub — es una llave pública
IMPORTARÍA old-keys/web-server.pem — como SSH - web-server
DUPLICADA  old-keys/web-server.ppk — de web-server

Totales: 2 IMPORTARÍA, 0 YA EXISTE, 1 DUPLICADA, 1 OMITIDA, 0 FALLÓ
(simulación: no se creó nada en Bitwarden)
```

Then import:

```bash
bwkeyssh keys import old-keys
bwkeyssh keys import old-keys --remove-originals
```

## How it decides

- Syncs before creating; if it cannot, it stops.
- Compares by **fingerprint**: the same key in several formats is grouped and the first file names it.
- Saved as `SSH - <name>`, without passphrase (the vault protects it).
- Running it again creates no duplicates.
