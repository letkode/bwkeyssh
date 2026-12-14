[Index](../README.md) · [Maintenance](README.md) · [Español](../../es/maintenance/uninstall.md)

# uninstall: uninstall

Removes what `setup` installed.

```bash
bwkeyssh uninstall [--purge] [--remove-hosts]
```

| Option | Effect |
|---|---|
| `--remove-hosts` | Delete managed hosts without asking. |
| `--purge` | Also delete written `.pub` files, the session and the profiles' `bw` logins. |
| `--profile <name>` | Remove only that profile ([`profile rm`](../profiles/rm.md)). |

```text
$ bwkeyssh uninstall --no-input
OK     bloque quitado de /home/ana/.ssh/config
OK     hosts conservados (ya no se incluyen): /home/ana/.ssh/bwkeyssh/hosts.conf
OK     Bitwarden, este programa y su configuración no se tocaron
```

Bitwarden, the program and `config.toml` are untouched. The `.pub` files the tool wrote are listed in `generated-pubs.txt`; `--purge` deletes only those.
