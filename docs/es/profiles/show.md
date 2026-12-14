[Índice](../README.md) · [Perfiles (varias cuentas)](README.md) · [English](../../en/profiles/show.md)

# profile show: ver un perfil

Muestra su configuración, dónde guarda sus datos y el estado de la sesión.

```bash
bwkeyssh profile show <nombre>
```

```text
$ bwkeyssh profile show empresa-a
Perfil             empresa-a
Servidor           https://vault.empresa-a.example
Alcance            personal
Organización       -
Colección          -
Prefijo            "SSH - "
Llave por defecto  web-server
Datos de bw        /home/ana/.config/bwkeyssh/profiles/empresa-a/bw
Sesión de bw       locked
```
