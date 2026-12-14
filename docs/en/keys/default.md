[Index](../README.md) · [Keys](README.md) · [Español](../../es/keys/default.md)

# keys default: default key

Shows or changes the key `connect` and `host add` use when you name none.

```bash
bwkeyssh keys default [name]
```

```text
$ bwkeyssh keys default
id_ed25519 (por defecto)

$ bwkeyssh keys default web-server
Llave por defecto: web-server (guardada en /home/ana/.config/bwkeyssh/config.toml)
```

Only that line of the file changes (comments are kept) and a backup is left. With `--profile` it changes the profile's.
