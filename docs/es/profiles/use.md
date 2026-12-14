[Índice](../README.md) · [Perfiles (varias cuentas)](README.md) · [English](../../en/profiles/use.md)

# profile use: cambiar el perfil por defecto

Guarda qué perfil usan los comandos cuando no indicas ninguno.

```bash
bwkeyssh profile use <nombre>
```

```text
$ bwkeyssh profile use empresa-a
Perfil por defecto: empresa-a. Recuerda activar su cuenta en la app de Bitwarden para conectar.
```

Para un solo comando usa `--profile <nombre>` o la variable `BWKEYSSH_PROFILE`, que tienen prioridad. Cambiar el perfil **no** cambia la cuenta activa de la app.
