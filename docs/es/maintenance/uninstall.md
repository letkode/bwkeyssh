[Índice](../README.md) · [Mantenimiento](README.md) · [English](../../en/maintenance/uninstall.md)

# uninstall: desinstalar

Quita lo que instaló `setup`.

```bash
bwkeyssh uninstall [--purge] [--remove-hosts]
```

| Opción | Efecto |
|---|---|
| `--remove-hosts` | Borra los hosts administrados sin preguntar. |
| `--purge` | Borra además los `.pub` escritos, la sesión y el inicio de sesión de `bw` de los perfiles. |
| `--profile <nombre>` | Quita solo ese perfil ([`profile rm`](../profiles/rm.md)). |

```text
$ bwkeyssh uninstall --no-input
OK     bloque quitado de /home/ana/.ssh/config
OK     hosts conservados (ya no se incluyen): /home/ana/.ssh/bwkeyssh/hosts.conf
OK     Bitwarden, este programa y su configuración no se tocaron
```

No toca Bitwarden, ni el programa, ni `config.toml`. Los `.pub` que escribió la herramienta se anotan en `generated-pubs.txt`; `--purge` borra solo esos.
