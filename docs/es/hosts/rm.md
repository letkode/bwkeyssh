[Índice](../README.md) · [Hosts](README.md) · [English](../../en/hosts/rm.md)

# host rm: quitar un host

Borra el bloque de un alias.

```bash
bwkeyssh host rm <alias> [--target windows|local|both]
```

```text
$ bwkeyssh host rm prod
QUITADO      /home/ana/.ssh/bwkeyssh/hosts.conf (prod, local)
La llave prod no se tocó: sigue en Bitwarden y su .pub en ~/.ssh.
```

Deja un respaldo y no toca el resto del archivo. Encuentra el host en cualquier perfil. La línea de `authorized_keys` del servidor la quitas tú.
