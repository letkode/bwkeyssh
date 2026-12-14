[Índice](../README.md) · [Llaves](README.md) · [English](../../en/keys/default.md)

# keys default: llave por defecto

Muestra o cambia la llave que usan `connect` y `host add` cuando no indicas otra.

```bash
bwkeyssh keys default [nombre]
```

```text
$ bwkeyssh keys default
id_ed25519 (por defecto)

$ bwkeyssh keys default web-server
Llave por defecto: web-server (guardada en /home/ana/.config/bwkeyssh/config.toml)
```

Solo cambia esa línea del archivo (conserva comentarios) y deja un respaldo. Con `--profile`, cambia la del perfil.
