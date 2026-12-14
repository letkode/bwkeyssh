[Índice](../README.md) · [Perfiles (varias cuentas)](README.md) · [English](../../en/profiles/rm.md)

# profile rm: quitar un perfil

Borra de este equipo lo que es de ese perfil.

```bash
bwkeyssh profile rm <nombre> [--remove-hosts]
```

Quita sus hosts, los `.pub` que escribió, su sesión, su inicio de sesión de `bw` y su bloque en la configuración. Los demás perfiles y **tu cuenta de Bitwarden no se tocan**. Pide confirmación; sin terminal, usa `--remove-hosts`.

```text
$ bwkeyssh profile rm empresa-a --remove-hosts
OK     perfil empresa-a quitado de /home/ana/.config/bwkeyssh/config.toml
OK     la cuenta en Bitwarden no se tocó
```

`bwkeyssh --profile <nombre> uninstall` hace lo mismo.
