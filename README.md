# bwkeyssh

Llaves SSH en Bitwarden, sin llaves privadas en el disco.

`bwkeyssh` prepara el equipo para que **Bitwarden** guarde las llaves SSH y su **app de escritorio** actúe como agente que firma las conexiones. Funciona igual en Windows, WSL (Ubuntu), Linux y macOS. No reemplaza a Bitwarden: migra llaves hacia la bóveda, genera los `.pub`, administra la configuración SSH y conecta WSL con el agente de Windows.

> **Estado:** fases F0 a F4 implementadas (F4, varias cuentas, pendiente de prueba en equipos reales). Probado en WSL y Windows; falta probarlo en escritorios Linux y macOS. El avance está en [`PLAN.md`](PLAN.md) y los cambios en [`CHANGELOG.md`](CHANGELOG.md).

---

## Requisitos

| Componente | Versión mínima | Notas |
|---|---|---|
| Bitwarden escritorio | **2025.1.2** | Con el agente SSH activado (Ajustes → *Habilitar agente SSH*). En macOS, la versión de la App Store no trae el agente: instala el `.dmg` del sitio de Bitwarden. |
| CLI de Bitwarden (`bw`) | **2025.1.2** | Con la sesión iniciada (`bw login`). |
| `ssh` | la del sistema | OpenSSH. |

Con un `bw` anterior, `bwkeyssh setup` y `bwkeyssh doctor` muestran un aviso (la versión de la app de escritorio no la pueden comprobar). No hace falta nada más: ni `jq`, ni `puttygen`, ni `socat`, ni `npiperelay`.

## Instalación

Cada [release](https://github.com/letkode/bwkeyssh/releases) publica un binario por plataforma, `checksums.txt` y su firma.

| Sistema | Archivo |
|---|---|
| Linux / WSL (Intel/AMD) | `bwkeyssh_linux_amd64` |
| Linux / WSL (ARM) | `bwkeyssh_linux_arm64` |
| macOS (Intel) | `bwkeyssh_darwin_amd64` |
| macOS (Apple Silicon) | `bwkeyssh_darwin_arm64` |
| Windows (Intel/AMD) | `bwkeyssh_windows_amd64.exe` |
| Windows (ARM) | `bwkeyssh_windows_arm64.exe` |

**Linux y WSL** (en macOS cambia el nombre del archivo y usa `shasum -a 256`):

```bash
cd "$(mktemp -d)"
base=https://github.com/letkode/bwkeyssh/releases/latest/download
curl -fLO "$base/bwkeyssh_linux_amd64" && curl -fLO "$base/checksums.txt"
sha256sum -c --ignore-missing checksums.txt
mkdir -p ~/.local/bin && install -m 0755 bwkeyssh_linux_amd64 ~/.local/bin/bwkeyssh
bwkeyssh setup
```

Si `bwkeyssh` no se encuentra, agrega `~/.local/bin` al `PATH` y abre una terminal nueva. En WSL, `setup` descarga y verifica solo el ejecutable de Windows.

**Windows (PowerShell):**

```powershell
$dir = "$env:LOCALAPPDATA\bwkeyssh\bin"
New-Item -ItemType Directory -Force $dir | Out-Null
curl.exe -fL -o "$dir\bwkeyssh.exe" https://github.com/letkode/bwkeyssh/releases/latest/download/bwkeyssh_windows_amd64.exe
[Environment]::SetEnvironmentVariable("Path", [Environment]::GetEnvironmentVariable("Path","User") + ";$dir", "User")
# abre una terminal nueva
bwkeyssh setup
```

Antes de `setup`: la app de Bitwarden abierta y con el agente SSH activado. Si falta `bw`, `setup` ofrece instalarlo; después ejecuta `bw login`. En Windows y WSL, el servicio `ssh-agent` de Windows debe estar deshabilitado (`setup` te muestra el comando). En Windows, PowerShell no ejecuta tu perfil con su política por defecto (`Restricted`) y la función `sshb` no existiría: `setup` te lo dice y ofrece cambiarla a `RemoteSigned` solo para tu usuario.

Después se actualiza con `bwkeyssh update`.

---

## Configuración

`bwkeyssh` funciona sin archivo de configuración: si no existe, usa los valores por defecto. Solo hace falta crearlo para cambiar algo.

### Dónde está el archivo

| Sistema | Ruta |
|---|---|
| Linux, WSL, macOS | `~/.config/bwkeyssh/config.toml` (o `$XDG_CONFIG_HOME/bwkeyssh/config.toml` si está definida) |
| Windows | `%APPDATA%\bwkeyssh\config.toml` |

Para otra ruta: la opción `--config <ruta>` o la variable `BWKEYSSH_CONFIG`.

```bash
bwkeyssh config path         # muestra la ruta que se está usando
bwkeyssh config show         # valor efectivo de cada clave y de dónde sale
bwkeyssh config show --json  # lo mismo, para scripts
```

### Crear el archivo

```bash
mkdir -p ~/.config/bwkeyssh
$EDITOR "$(bwkeyssh config path)"
```

Ejemplo con todos los valores por defecto (copia solo las claves que quieras cambiar):

```toml
[bitwarden]
server       = ""           # vacío = bitwarden.com; para un servidor propio, su URL
item_prefix  = "SSH - "     # prefijo del nombre de los elementos SSH en la bóveda
scope        = "personal"   # personal | org | all
organization = ""           # organización (solo con scope org o all)
collection   = ""           # colección dentro de la organización

[keys]
default_key = "id_ed25519"  # llave por defecto para connect y host add
pub_dirs    = ["auto"]      # dónde escribir los .pub; auto = ~/.ssh (+ .ssh de Windows desde WSL)
import_dir  = ""            # carpeta por defecto de keys import

[export]
format      = "openssh"     # openssh | pem | ppk
ppk_version = 3             # 2 | 3

[session]
cache = true                # guarda la sesión de bw en memoria temporal (nunca en el perfil ni en disco persistente)

[ssh]
pubkey_unbound = false      # true: escribe "PubkeyAuthentication unbound" (rompe JetBrains Gateway)

[agent]
socket = "auto"             # auto = el socket o pipe del agente de cada plataforma
```

El archivo acepta finales de línea CRLF y BOM (archivos editados en Windows). Una clave desconocida o un valor no permitido es un error que indica la línea o la clave. Así una errata no pasa en silencio.

### Llaves de organización (opcional)

Por defecto `bwkeyssh` trabaja **solo con las llaves personales** de la bóveda. Para usar llaves compartidas en una colección de organización hay que activarlo explícitamente:

```toml
[bitwarden]
scope        = "org"        # o "all" para personales y de organización
organization = "Mi Empresa"
collection   = "Servidores"
```

También se puede activar para un solo comando con `--org` / `--collection` (en `keys import`). Los nombres de organización y colección se resuelven a su ID con `bw`; una llave de organización necesita una colección.

### Variables de entorno

Cada clave tiene su variable: `BWKEYSSH_<SECCIÓN>_<CLAVE>` en mayúsculas.

| Variable | Clave |
|---|---|
| `BWKEYSSH_BITWARDEN_SERVER` | `bitwarden.server` |
| `BWKEYSSH_BITWARDEN_ITEM_PREFIX` | `bitwarden.item_prefix` |
| `BWKEYSSH_BITWARDEN_SCOPE` | `bitwarden.scope` |
| `BWKEYSSH_BITWARDEN_ORGANIZATION` | `bitwarden.organization` |
| `BWKEYSSH_BITWARDEN_COLLECTION` | `bitwarden.collection` |
| `BWKEYSSH_KEYS_DEFAULT_KEY` | `keys.default_key` |
| `BWKEYSSH_KEYS_PUB_DIRS` | `keys.pub_dirs` (separadas por comas: `~/.ssh,/mnt/c/Users/ana/.ssh`) |
| `BWKEYSSH_KEYS_IMPORT_DIR` | `keys.import_dir` |
| `BWKEYSSH_EXPORT_FORMAT` | `export.format` |
| `BWKEYSSH_EXPORT_PPK_VERSION` | `export.ppk_version` |
| `BWKEYSSH_SESSION_CACHE` | `session.cache` (`true`/`false`) |
| `BWKEYSSH_SSH_PUBKEY_UNBOUND` | `ssh.pubkey_unbound` (`true`/`false`) |
| `BWKEYSSH_AGENT_SOCKET` | `agent.socket` |
| `BWKEYSSH_CONFIG` | ruta del archivo de configuración |
| `BWKEYSSH_NO_SESSION_CACHE=1` | fuerza `session.cache = false` |
| `BWKEYSSH_PROFILE` | perfil a usar (como `--profile`) |

### Varias cuentas (perfiles)

La cuenta que ya usas es el perfil `personal` (`[bitwarden]`). Cada cuenta adicional es un bloque `[profiles.<nombre>]`, con las mismas claves de `[bitwarden]` y `default_key`. Un perfil no hereda nada de `[bitwarden]`: lo que no escribas toma el valor por defecto.

```toml
[profiles.empresa-a]
server       = "https://vault.empresa-a.example"  # vacío = bitwarden.com
scope        = "org"
organization = "Empresa A"
collection   = "Servidores"
default_key  = "empresa-a"

[profile]
default = "personal"
```

El perfil se elige con `--profile <nombre>`, con `BWKEYSSH_PROFILE` o con `profile.default`, en ese orden.

Cada perfil adicional tiene su propio inicio de sesión de `bw` (en `profiles/<nombre>/bw`, junto a la configuración) y su propia sesión guardada; `personal` sigue usando la carpeta de siempre de `bw`, así que no tienes que volver a iniciar sesión. `lock` bloquea todos los perfiles (con `--profile`, solo ese).

**Crear un perfil** (inicia sesión con `bw` y deja elegir organización y colección de una lista; ambas son opcionales):

```bash
bwkeyssh profile add empresa-a
bwkeyssh profile list                 # * marca el que se usa por defecto
bwkeyssh profile show empresa-a
bwkeyssh profile use empresa-a        # cambia el predeterminado
bwkeyssh --profile empresa-a keys list
```

**Llaves y hosts de un perfil.** `keys` y `host` actúan sobre el perfil elegido. Sus `.pub` van en `~/.ssh/bwkeyssh/<perfil>/` y sus hosts en `~/.ssh/bwkeyssh/hosts.<perfil>.conf`; los de `personal` siguen donde estaban. Un alias pertenece a un solo perfil, y `connect`, `host authorize` y `host rm` saben cuál es sin que lo indiques. `host list` muestra todos (con `--profile`, solo uno).

```bash
bwkeyssh --profile empresa-a keys pub -a
bwkeyssh --profile empresa-a host add trabajo servidor.empresa-a.example deploy --key empresa-a
bwkeyssh connect trabajo
```

`host add --multiplex` añade `ControlMaster`, para que las conexiones nuevas a ese servidor reutilicen la que ya está abierta, sin volver a autenticar, mientras dure (10 minutos tras cerrar la última). No existe en el `ssh` de Windows.

**La cuenta activa manda.** El agente SSH de la app de Bitwarden solo ofrece las llaves de la cuenta activa: antes de conectar a un host de `empresa-a`, activa esa cuenta en la app (las demás siguen con su sesión iniciada). Si no, `connect` y `doctor` te dicen cuál activar; con `ssh` a secas solo verás `Permission denied (publickey)`. Las sesiones que ya están abiertas no se cortan al cambiar de cuenta.

**Quitar un perfil.** `bwkeyssh profile rm empresa-a` (o `bwkeyssh --profile empresa-a uninstall`) borra de este equipo sus hosts, sus `.pub`, su sesión, su inicio de sesión de `bw` y su bloque en la configuración. Pide confirmación (sin terminal, `--remove-hosts`). Los demás perfiles y Bitwarden no se tocan. `uninstall` sin `--profile` incluye los hosts de todos los perfiles.

Sin terminal se crea con opciones (`--server`, `--org`, `--collection`, `--scope`, `--default-key`, `--no-login`) y se inicia sesión después con `bwkeyssh profile login empresa-a`.

### Precedencia

De mayor a menor: **opciones de la línea de comandos > variables de entorno > archivo > valores por defecto**. `bwkeyssh config show` indica el origen de cada valor:

```text
$ BWKEYSSH_EXPORT_FORMAT=pem bwkeyssh config show
Archivo: /home/ana/.config/bwkeyssh/config.toml (no existe: se usan los valores por defecto)

bitwarden.scope         = "personal"    por defecto
export.format           = "pem"         variable BWKEYSSH_EXPORT_FORMAT
...
```

---

## Uso

### Opciones globales

| Opción | Efecto |
|---|---|
| `--config <ruta>` | Usa otro archivo de configuración. |
| `--no-input` | Nunca pregunta: si falta un dato, falla indicando la opción que lo da. Sin terminal se comporta igual. |
| `--json` | Salida en JSON en los comandos que lo admiten. |
| `-v`, `--verbose` | Más detalle (en los errores, también la causa técnica). |
| `--profile <nombre>` | Perfil (cuenta de Bitwarden) a usar. |
| `-y`, `--yes` | Asume "sí" en confirmaciones **no destructivas**. |

`bwkeyssh <comando> --help` muestra la ayuda de cada comando con ejemplos.

### Comandos disponibles

| Comando | Qué hace |
|---|---|
| `bwkeyssh version [--json]` | Nombre, versión y commit. |
| `bwkeyssh config show [--json]` | Configuración efectiva y origen de cada valor. |
| `bwkeyssh config path` | Ruta del archivo de configuración. |
| `bwkeyssh keys list [--scope] [--json]` | Llaves SSH de Bitwarden: nombre, tipo, huella y alcance. |
| `bwkeyssh keys pub [nombres...] [-a] [-d carpeta...]` | Escribe los `.pub` de las llaves. |
| `bwkeyssh keys import [rutas...]` | Importa llaves privadas de archivos o carpetas a Bitwarden. |
| `bwkeyssh keys export <nombre> -f openssh\|pem\|ppk` | Exporta una llave a un archivo (único comando que escribe una llave privada en disco). |
| `bwkeyssh keys default [nombre]` | Muestra o cambia `keys.default_key`. |
| `bwkeyssh profile add\|list\|show\|login\|use\|rm` | Varias cuentas de Bitwarden, una por perfil. |
| `bwkeyssh host add [alias] [host] [usuario] [puerto]` | Agrega o actualiza un host en la configuración SSH (`--key`, `--new-key`, `--agent`, `--target`, `--multiplex`). |
| `bwkeyssh host list [--json]` | Lista los hosts administrados (alias, servidor, usuario, puerto, llave). |
| `bwkeyssh host rm <alias>` | Quita un host; la llave y su `.pub` no se tocan. |
| `bwkeyssh host authorize <alias> [--with <llave>]` | Agrega la llave del host a `authorized_keys` del servidor (como `ssh-copy-id`). `--with` acepta llaves de cualquier perfil. |
| `bwkeyssh connect [-i llave] destino [opciones de ssh...]` | Conecta por `ssh` ofreciendo solo esa llave del agente. |
| `bwkeyssh setup [--replace-legacy] [--windows-exe ruta]` | Deja el equipo listo: puente en WSL, perfil del shell, `Include` y comprobaciones. |
| `bwkeyssh doctor [--json]` | Revisa la instalación sin cambiar nada y explica cómo arreglar cada problema. |
| `bwkeyssh uninstall [--purge] [--remove-hosts]` | Quita lo que instaló `setup` (con `--profile`, solo ese perfil). |
| `bwkeyssh update [--check]` | Actualiza el programa (en WSL, también el de Windows) tras verificar la firma. |
| `bwkeyssh bridge` | Solo WSL: pone el agente de Bitwarden de Windows en `~/.ssh/agent.sock`. |
| `bwkeyssh lock` | Bloquea Bitwarden y borra la sesión guardada (de todos los perfiles). |

### Trabajar con las llaves

**Sesión de Bitwarden.** Los comandos de `keys` desbloquean la bóveda con el CLI `bw`: piden la contraseña maestra solo si no hay una sesión válida y la guardan en memoria temporal del usuario (`$XDG_RUNTIME_DIR/bwkeyssh/session` en Linux/WSL, `$TMPDIR` en macOS, `%LOCALAPPDATA%\Temp\bwkeyssh\session` en Windows; carpeta `0700`, archivo `0600`; nunca en un perfil de shell). Se desactiva con `session.cache = false` o `BWKEYSSH_NO_SESSION_CACHE=1`. `bwkeyssh lock` la borra. Sin terminal (o con `--no-input`) no se puede pedir la contraseña: usa `bw unlock` y exporta `BW_SESSION`. `bw` se ejecuta siempre con `NODE_OPTIONS="--dns-result-order=ipv4first --no-network-family-autoselection"` (evita los `ETIMEDOUT` de Node en WSL) salvo que ya tengas `NODE_OPTIONS` definida; `sync`, `create` y `edit` se reintentan hasta 4 veces ante fallos de red.

**Importar llaves a Bitwarden**

```bash
bwkeyssh keys import ~/.ssh --dry-run        # ver qué haría, sin crear nada
bwkeyssh keys import ~/.ssh                  # importar (pide passphrase si una llave la tiene)
bwkeyssh keys import ~/respaldo --remove-originals
```

- Lee OpenSSH, PEM (PKCS#1, SEC1, PKCS#8, también cifrado) y PuTTY PPK v2/v3, con finales de línea CRLF y BOM.
- Antes de crear nada **sincroniza**; si no puede, se detiene sin modificar nada (sin sincronizar no se sabe qué existe y se crearían duplicados).
- Compara por **huella**: la misma llave en varios formatos se agrupa (el primer archivo, en orden alfabético, da el nombre; se quitan `.pem`, `.ppk` y `.key`). Cada archivo termina como `IMPORTADA`, `YA EXISTE`, `DUPLICADA de X`, `OMITIDA` (llave pública, certificado, no es una llave) o `FALLÓ`, y se muestran los totales. Repetir el comando no crea nada nuevo.
- En Bitwarden la llave se guarda como elemento «llave SSH» llamado `<bitwarden.item_prefix><nombre>` (por defecto `SSH - nombre`), en formato OpenSSH **sin passphrase** (la protección es la bóveda), con las notas `Importada el <fecha>` y `Config: IdentityFile ~/.ssh/<nombre>.pub`.
- Sin terminal, las llaves cifradas necesitan `--passphrase-file <archivo>`.
- `--org <nombre|id> --collection <nombre|id>` importan a una colección de la organización (ver «Llaves de organización»).
- `--remove-originals` borra (sobrescribiendo con ceros antes) solo los archivos cuya llave quedó **confirmada en Bitwarden tras un nuevo `sync`**; los `.pub`, certificados y archivos omitidos no se tocan. Con `--dry-run` no borra nada.

**Escribir los `.pub`**

```bash
bwkeyssh keys pub mi-servidor        # un archivo ~/.ssh/mi-servidor.pub (el nombre no distingue mayúsculas; ".pub" es opcional)
bwkeyssh keys pub -a                 # todas
bwkeyssh keys pub -a -d ./pubs       # en otra carpeta (se puede repetir -d)
```

Destino por defecto (`keys.pub_dirs = ["auto"]`): `~/.ssh` y, en WSL, también la `.ssh` de Windows. Un `.pub` idéntico (ignorando CRLF) no se reescribe; uno distinto se respalda como `<archivo>.bak-<fecha>` antes de reemplazarlo.

**Exportar una llave (solo cuando una herramienta lo exige)**

```bash
bwkeyssh keys export mi-servidor -f ppk -o ~/Descargas                  # pide una passphrase para cifrar el archivo
bwkeyssh keys export mi-servidor -f pem --no-passphrase
bwkeyssh keys export mi-servidor -f ppk --ppk-version 2 --passphrase-file ./pass.txt
```

Formatos: `openssh`; `pem` (RSA → PKCS#1, ECDSA → SEC1, Ed25519 → PKCS#8); `ppk` (PuTTY/WinSCP/FileZilla, versión 3 por defecto, 2 con `--ppk-version 2`). El archivo queda con permisos `0600`, pregunta antes de sobrescribir (`--force` para no preguntar) y avisa si la carpeta está en el disco de Windows desde WSL. **Borra la copia cuando la herramienta ya no la necesite.**

**Llave por defecto**

```bash
bwkeyssh keys default                # muestra la llave por defecto y su origen
bwkeyssh keys default id_ed25519     # la guarda en config.toml, cambiando solo esa línea (respaldo .bak-<fecha>)
```

### Hosts

`host add` escribe un bloque `Host` en un archivo propio, `~/.ssh/bwkeyssh/hosts.conf`, y deja al inicio de `~/.ssh/config` un bloque marcado con `Include ~/.ssh/bwkeyssh/hosts.conf` (va al inicio porque `ssh` usa el primer valor que encuentra). Lo que ya tenías en `~/.ssh/config` no se toca: antes de escribir se deja un respaldo `.bak-<fecha>`, se respetan comentarios, bloques ajenos y saltos de línea (CRLF), y repetir el comando no cambia nada.

```bash
# con una llave que ya está en Bitwarden
bwkeyssh keys pub mi-servidor
bwkeyssh host add mi-servidor servidor.ejemplo.com deploy 2222 --key mi-servidor

# una llave Ed25519 nueva solo para este host (recomendado en producción o con clientes)
bwkeyssh host add produccion prod.ejemplo.com ubuntu --new-key

# solo para clientes que no aceptan un .pub: sin IdentityFile, usan el agente.
# JetBrains Gateway (probado con 2026.3) funciona con --key: usa el host de arriba
bwkeyssh host add mi-servidor-gw servidor.ejemplo.com deploy --agent
```

| Forma de dar la llave | Resultado en el bloque |
|---|---|
| `--key <nombre>` | `IdentityFile ~/.ssh/<nombre>.pub` + `IdentitiesOnly yes` |
| (nada) | igual, con `keys.default_key`. Da acceso a todos los servidores que la acepten: el comando avisa y sugiere `--new-key` |
| `--new-key` | crea la llave con el nombre del alias en Bitwarden, escribe su `.pub` y la usa. Si se repite, reutiliza la que ya existe |
| `--agent` | sin `IdentityFile`; en Windows añade `IdentityAgent //./pipe/openssh-ssh-agent` (con barras normales: con `\` el `ssh` de Windows no encuentra el agente) |

No se escribe `PubkeyAuthentication unbound`: con esa línea JetBrains Gateway ignora la llave indicada y ofrece todas las del agente. Si algún agente responde `agent refused operation`, actívala con `ssh.pubkey_unbound = true` y vuelve a escribir el host. Lo que falte (alias, servidor, usuario, puerto) se pregunta en la terminal; sin terminal o con `--no-input`, el alias y el servidor son obligatorios.

**En WSL** el `ssh` de WSL lee la configuración de WSL y los clientes de Windows la de Windows, así que `--target` elige dónde escribir: `both` (por defecto con llave), `windows` (por defecto con `--agent`) o `local`. Al terminar, el comando muestra cómo autorizar la llave en el servidor.

`host list` muestra los bloques del archivo (también los que escribiste a mano ahí) y `host rm <alias>` quita uno con los comentarios pegados encima, dejando un respaldo. Ambos aceptan `--target` en WSL.

`host authorize <alias>` conecta al servidor con una llave que ya tenga acceso (`--with`, por defecto `keys.default_key`; si no hay ninguna, `ssh` pregunta la contraseña) y agrega al `~/.ssh/authorized_keys` del servidor la llave del host, creando la carpeta y dejando los permisos en `700`/`600`. No duplica la línea si ya está, aunque tenga otro comentario. Si no puede, muestra cómo hacerlo a mano (el comando `ssh-copy-id` exacto; en Windows, que no lo tiene, qué pegar y dónde). Necesita el `.pub` del host en `~/.ssh` (`keys pub <llave>`).

Con varios perfiles, la llave que ya entra al servidor suele ser de otra cuenta: `--with` la busca en todos, y sin `--with` se prueban las llaves por defecto del perfil del host y de `personal`. Activa en la app la cuenta que tiene esa llave (no la del host): aquí solo se necesita el `.pub` de la llave que se autoriza.

### Conectar

```bash
bwkeyssh connect deploy@servidor.ejemplo.com                    # con la llave por defecto
bwkeyssh connect -i produccion ubuntu@prod.ejemplo.com -p 2222  # con otra llave y opciones de ssh
bwkeyssh connect mi-servidor -L 8080:localhost:80
```

Sin `-i`, si el destino es un host creado con `host add` (también como `usuario@alias`) usa la llave de ese host; si no, la llave por defecto. Ejecuta `ssh -i ~/.ssh/<llave>.pub -o IdentitiesOnly=yes <el resto>`: `ssh` solo ofrece esa llave del agente, lo que evita `Too many authentication failures` cuando el agente tiene muchas. `-i` recibe solo el nombre de la llave (sin ruta ni `.pub`) y puede ir en cualquier posición hasta un `--`; todo lo demás pasa tal cual a `ssh` (incluido `-v`, que es de `ssh`). El código de salida es el de `ssh`. Si falta el `.pub`, indica `bwkeyssh keys pub <llave>`. Para esta forma corta puedes definir en tu shell `sshb() { bwkeyssh connect "$@"; }`.

### Preparar el equipo (`setup`)

Lo que falte (`bw`, `linger`, deshabilitar el servicio `ssh-agent` de Windows) lo **ofrece y solo lo hace si respondes que sí**; sin terminal, solo con `--install-missing` (`--yes` no basta). Iniciar sesión (`bw login`) lo haces tú. `setup` se puede repetir: solo cambia lo que falta y deja un respaldo `.bak-<fecha>` de cada archivo que toca. Cada paso dice `OK`, `AVISO` o `ERROR`.

1. Comprueba `bw`; si falta, pregunta si quiere que lo descargue de Bitwarden (a `~/.local/bin`, verificando el SHA-256 publicado).
2. En Windows y WSL exige que el servicio `ssh-agent` de Windows esté deshabilitado; si no, muestra el comando de PowerShell y no instala nada del agente.
3. En WSL copia `bwkeyssh.exe` a `%LOCALAPPDATA%\bwkeyssh\bin\` e instala el servicio de usuario `bwkeyssh-agent-bridge`. El ejecutable de Windows debe ser de la misma versión: déjalo junto a `bwkeyssh` o indícalo con `--windows-exe`. Sin systemd, el puente se arranca desde el perfil del shell.
4. Agrega al perfil un bloque marcado con `SSH_AUTH_SOCK`, `NODE_OPTIONS` y la función `sshb` (en Windows, en el perfil de PowerShell).
5. Asegura el `Include` de la configuración SSH, comprueba cuántas llaves ofrece el agente y si `bw` tiene sesión.

Si encuentra la versión anterior en shell script (servicio `bitwarden-ssh-agent` y sus bloques), usa el mismo socket: pregunta antes de deshabilitar el servicio y quitar los bloques (sin terminal, `--replace-legacy`). No borra sus archivos; para volver atrás restaura los respaldos y ejecuta `systemctl --user enable --now bitwarden-ssh-agent`.

### Diagnosticar (`doctor`)

`bwkeyssh doctor` no cambia nada. Revisa `bw` y su sesión, el servicio `ssh-agent` de Windows, el ejecutable de Windows y el puente (WSL), el agente y sus llaves, `SSH_AUTH_SOCK`, el perfil, el `Include`, el `.pub` de la llave por defecto y los de cada host, y `PubkeyAuthentication unbound`. También avisa si hay **llaves privadas en disco** en `~/.ssh` (en WSL, también en la carpeta de Windows), indicando si tienen passphrase y cómo guardarlas en Bitwarden; solo las lee, no las toca. Cada problema muestra causa y arreglo; sale con `4` si no hay agente y con `1` ante otro error. `bwkeyssh doctor --help` lista además los síntomas que solo se ven al conectar.

### Desinstalar (`uninstall`)

Detiene y elimina el puente y su socket, quita los bloques marcados de los perfiles y de `~/.ssh/config` (con respaldo `.bak-<fecha>`) y borra el `bwkeyssh.exe` de Windows. Antes de borrar `hosts.conf` pregunta; sin terminal lo conserva, salvo `--remove-hosts`. No toca Bitwarden, ni el programa, ni `config.toml`. Con `--purge` borra además la sesión guardada y los `.pub` que la herramienta escribió (los anota en `generated-pubs.txt`, junto a la configuración; los escritos con versiones anteriores a esta no están anotados y se conservan).

### Actualizar (`update`)

`bwkeyssh update` descarga la última versión publicada, verifica que la lista de checksums esté **firmada** (Ed25519, con la clave pública incluida en el programa y ligada al número de versión) y que cada archivo coincida, y solo entonces reemplaza el programa. En WSL actualiza también `bwkeyssh.exe` y reinicia el puente. Sin firma válida no instala nada y nunca baja de versión (`--force` reinstala la última). `--check` solo informa.

### Códigos de salida

| Código | Significado |
|---|---|
| 0 | Correcto |
| 1 | Error general |
| 2 | Uso incorrecto (opción o argumento inválido, dato faltante sin terminal) |
| 3 | Bitwarden bloqueado o sin sesión |
| 4 | Agente SSH no disponible |

---

## Desarrollo

El entorno de desarrollo corre en Docker (Go, golangci-lint, govulncheck, `ssh-keygen` y `puttygen`); no hace falta instalar Go en el equipo.

```bash
# Una vez: construir la imagen con tu usuario para que los archivos queden a tu nombre
DEV_UID=$(id -u) DEV_GID=$(id -g) docker compose build

make docker T="build test lint vuln"   # compilar, probar, lint y vulnerabilidades
docker compose run --rm dev            # shell dentro del contenedor
```

| Objetivo | Qué hace |
|---|---|
| `make build` | Compila `bin/bwkeyssh` y `bin/bwkeyssh.exe`. |
| `make test` | `go test ./...` |
| `make lint` | `golangci-lint run` |
| `make vuln` | `govulncheck ./...` |
| `make testdata` | Regenera `testdata/keys`: llaves de prueba en todos los formatos y `manifest.json` con la huella esperada (necesita `ssh-keygen`, `puttygen` y `openssl`; ya están en el contenedor). |

La CI (`.github/workflows/ci.yml`) compila, prueba y pasa lint y govulncheck en Ubuntu, Windows y macOS. Un tag `vX.Y.Z` dispara `release.yml`, que publica los binarios con GoReleaser. Antes de crear el tag, pasa la sección `[Unreleased]` de `CHANGELOG.md` a la nueva versión.

Las reglas del proyecto (nada de llaves privadas en disco, mensajes en español, etc.) están en [`CLAUDE.md`](CLAUDE.md) y la sección 3 de [`PLAN.md`](PLAN.md).

## Licencia

[MIT](LICENSE) © 2026 Letkode. Proyecto independiente, sin relación con Bitwarden, Inc.
