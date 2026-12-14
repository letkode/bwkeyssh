[Índice](../README.md) · [Perfiles (varias cuentas)](README.md) · [English](../../en/profiles/list.md)

# profile list: listar perfiles

Muestra los perfiles; `*` marca el que se usa por defecto.

```bash
bwkeyssh profile list [--json]
```

```text
$ bwkeyssh profile list
PERFIL      SERVIDOR                         ORGANIZACIÓN  COLECCIÓN  LLAVE POR DEFECTO
personal *  bitwarden.com                    -             -          web-server
empresa-a   https://vault.empresa-a.example  -             -          web-server
```

`personal` es la cuenta que ya usabas (`[bitwarden]`).
