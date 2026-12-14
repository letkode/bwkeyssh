[Índice](../README.md) · [Perfiles (varias cuentas)](README.md) · [English](../../en/profiles/add.md)

# profile add: crear un perfil

Añade otra cuenta de Bitwarden e inicia sesión en ella.

```bash
bwkeyssh profile add [nombre] [opciones]
```

El nombre admite `a-z`, `0-9` y `-`. En una terminal pregunta el servidor, inicia sesión (con segundo factor si lo tienes) y deja elegir organización y colección de una lista; ambas son opcionales.

## Opciones

| Opción | Efecto |
|---|---|
| `--server <url>` | Servidor propio (vacío = bitwarden.com). |
| `--org`, `--collection` | Dónde están sus llaves. |
| `--scope` | `personal`, `org` o `all` (con organización, `all`). |
| `--default-key` | Llave por defecto del perfil. |
| `--no-login` | No inicia sesión ahora. |

## Ejemplos

```bash
bwkeyssh profile add empresa-a
```

Sin preguntas:

```text
$ bwkeyssh profile add empresa-a --server https://vault.empresa-a.example --no-login
PERFIL       empresa-a creado en /home/ana/.config/bwkeyssh/config.toml
Falta iniciar sesión: bwkeyssh profile login empresa-a
Úsalo con: bwkeyssh --profile empresa-a keys list
```

En el archivo queda un bloque así:

```toml
[profiles.empresa-a]
server       = "https://vault.empresa-a.example"
scope        = "org"
organization = "Empresa A"
collection   = "Servidores"
default_key  = "empresa-a"     # si falta, se usa keys.default_key
```

## Qué comparte un perfil

No hereda nada de `[bitwarden]`: lo que no escribas toma el valor por defecto (salvo `default_key`, que usa `keys.default_key`). Tiene su propio inicio de sesión de `bw`, en `profiles/<nombre>/bw` junto a la configuración; `personal` sigue usando el de siempre. Sin terminal, créalo con opciones e inicia sesión después con [`profile login`](login.md).
