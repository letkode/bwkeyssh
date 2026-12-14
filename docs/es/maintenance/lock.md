[Índice](../README.md) · [Mantenimiento](README.md) · [English](../../en/maintenance/lock.md)

# lock: bloquear

Bloquea Bitwarden en `bw` y borra la sesión guardada.

```bash
bwkeyssh lock
```

```text
$ bwkeyssh lock
Bitwarden bloqueado y sesión borrada.
```

Bloquea todos los perfiles (con `--profile`, solo ese). La próxima vez se pedirá la contraseña maestra. No bloquea la app de escritorio.
