[Índice](../README.md) · [Primeros pasos](README.md) · [English](../../en/getting-started/config.md)

# config: configuración

Dónde está el archivo, qué claves tiene y de dónde sale cada valor.

`bwkeyssh` funciona sin archivo: solo créalo para cambiar algo.

| Sistema | Ruta |
|---|---|
| Linux, WSL, macOS | `~/.config/bwkeyssh/config.toml` (o `$XDG_CONFIG_HOME/bwkeyssh/`) |
| Windows | `%APPDATA%\bwkeyssh\config.toml` |

Otra ruta: `--config <ruta>` o `BWKEYSSH_CONFIG`.

## Comandos

```bash
bwkeyssh config path          # ruta que se está usando
bwkeyssh config show          # valor de cada clave y su origen
bwkeyssh config show --json
```

```text
$ bwkeyssh config show
Archivo: /home/ana/.config/bwkeyssh/config.toml
Perfil: personal

bitwarden.server        = ""            por defecto
bitwarden.scope         = "personal"    por defecto
keys.default_key        = "web-server"  archivo /home/ana/.config/bwkeyssh/config.toml
...
```

## Todas las claves (valores por defecto)

```toml
[bitwarden]
server       = ""           # vacío = bitwarden.com
item_prefix  = "SSH - "     # prefijo de los elementos SSH en la bóveda
scope        = "personal"   # personal | org | all
organization = ""           # solo con scope org o all
collection   = ""

[keys]
default_key = "id_ed25519"  # llave de connect y host add
pub_dirs    = ["auto"]      # auto = ~/.ssh (+ .ssh de Windows desde WSL)
import_dir  = ""            # carpeta por defecto de keys import

[export]
format      = "openssh"     # openssh | pem | ppk
ppk_version = 3             # 2 | 3

[session]
cache = true                # guarda la sesión de bw en memoria temporal

[ssh]
pubkey_unbound = false      # true rompe JetBrains Gateway

[agent]
socket = "auto"
```

Una clave desconocida o un valor no permitido es un error que indica la línea o la clave.

## Precedencia

Opciones de la línea de comandos > variables de entorno > archivo > valores por defecto. Ver [variables de entorno](../reference/environment.md) y [perfiles](../profiles/README.md).

## Llaves de organización

Por defecto solo se usan las llaves personales. Para usar las de una colección:

```toml
[bitwarden]
scope        = "org"        # "all" = personales y de organización
organization = "Mi Empresa"
collection   = "Servidores"
```

## La sesión de Bitwarden

Los comandos que leen la bóveda desbloquean con `bw`: piden la contraseña maestra solo si no hay una sesión válida y la guardan en memoria temporal de tu usuario (`$XDG_RUNTIME_DIR/bwkeyssh/session` en Linux/WSL, `$TMPDIR` en macOS, `%LOCALAPPDATA%\Temp\bwkeyssh\session` en Windows), nunca en un perfil de shell. Se desactiva con `session.cache = false`; [`lock`](../maintenance/lock.md) la borra. `bw` se ejecuta con `NODE_OPTIONS` para evitar los `ETIMEDOUT` de Node, salvo que ya la tengas definida, y las operaciones de red se reintentan.

Una llave de organización necesita una colección. El archivo acepta finales de línea CRLF y BOM.
