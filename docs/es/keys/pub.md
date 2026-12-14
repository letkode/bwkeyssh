[Índice](../README.md) · [Llaves](README.md) · [English](../../en/keys/pub.md)

# keys pub: escribir los .pub

Escribe la llave **pública** en un archivo, para que `ssh` sepa qué llave del agente usar.

```bash
bwkeyssh keys pub [nombres...] [-a] [-d <carpeta>]
```

El nombre no distingue mayúsculas y `.pub` es opcional. Un archivo idéntico no se reescribe; uno distinto se respalda como `.bak-<fecha>`.

## Opciones

| Opción | Efecto |
|---|---|
| `-a`, `--all` | Todas las llaves. |
| `-d`, `--dir` | Carpeta de destino (se puede repetir). Por defecto `keys.pub_dirs`. |

## Ejemplos

```text
$ bwkeyssh keys pub -a
ESCRITA      /home/ana/.ssh/id_ed25519.pub
ESCRITA      /home/ana/.ssh/web-server.pub
```

```bash
bwkeyssh keys pub web-server
bwkeyssh keys pub -a -d ./pubs
```

En WSL escribe también en la `.ssh` de Windows. Los de un [perfil](../profiles/README.md) van en `~/.ssh/bwkeyssh/<perfil>/`.
