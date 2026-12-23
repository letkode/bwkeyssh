# Changelog

Todos los cambios relevantes de este proyecto se documentan en este archivo.

El formato sigue [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/) y el proyecto usa [Versionado Semántico](https://semver.org/lang/es/).

## [Unreleased]

## [0.5.0] - 2026-12-23

### Agregado

- Todos los textos están en inglés y en español. El idioma sale de `BWKEYSSH_LANG` (`en` o `es`), luego de `[ui] language` en
  `config.toml` (o su variable `BWKEYSSH_UI_LANGUAGE`), luego del idioma del sistema y, si no, inglés. Con `bwkeyssh config set ui.language en|es` se guarda (conserva
  comentarios y deja un respaldo `.bak-<fecha>`), y `setup` lo pregunta la primera vez si hay terminal. `config show` muestra
  `ui.language` con su origen.

### Cambiado

- Documentación: la guía muestra los ejemplos de salida en inglés (guía en inglés) y en español (guía en español); explica el idioma en `config`, `setup` y las variables de entorno.
- Guía completa en `docs/`, en inglés y español, con una página por función. El `README.md` pasa a ser breve y en inglés, con `README.es.md` en español.
- El módulo se llama `go.letkode.cl/bwkeyssh` y se compila con Go 1.27.5. Las versiones instaladas siguen actualizándose
  con `bwkeyssh update`: la clave pública y el formato de la firma no cambian.
- `update`, la firma de los releases (`relsign`), `buildinfo` y el informe de `doctor` vienen ahora de
  `go.letkode.cl/cli-kit` v0.3.0, en lugar de copias propias. No cambia nada de lo que se ve.
- Sin idioma configurado y con un sistema que no está en español, los textos salen en inglés (antes eran siempre en español).
  Para mantener el español: `bwkeyssh config set ui.language es`.
- Las marcas que `host add` escribe en `~/.ssh/config` (`administrado por`) no cambian de idioma: el programa las lee de vuelta.

## [0.4.0] - 2026-12-14

### Agregado

- Perfiles para varias cuentas de Bitwarden: `[profiles.<nombre>]` en la configuración, elegidos con `--profile`, `BWKEYSSH_PROFILE` o `profile.default`. La cuenta actual es el perfil `personal`, sin cambios.
- Cada perfil adicional usa su propio inicio de sesión de `bw`, su servidor y su sesión guardada. `lock` bloquea todos los perfiles.
- Comando `profile` (`add`, `list`, `show`, `login`, `use`): al crear un perfil se elige el servidor y, de una lista, la organización y la colección. Al crear o importar una llave de una organización sin colección indicada, en una terminal se elige de la lista.
- `keys` y `host` actúan sobre el perfil elegido: los `.pub` y los hosts de cada perfil van en archivos separados, y `connect`, `host authorize` y `host rm` reconocen el perfil de cada host. `host list` muestra el perfil.
- `host authorize` busca la llave de acceso (`--with` o la predeterminada) en todos los perfiles, para autorizar una llave con otra cuenta. En Windows, las instrucciones manuales ya no sugieren `ssh-copy-id`.
- `host add --multiplex` reutiliza la conexión abierta (`ControlMaster`), salvo en Windows.
- `connect` y `doctor` dicen qué cuenta activar en la app de Bitwarden cuando el agente no ofrece la llave de un host; `doctor` revisa además la sesión y los hosts de cada perfil.
- `profile rm <nombre>` y `uninstall --profile <nombre>` quitan de este equipo solo lo de ese perfil. `uninstall` incluye los hosts de todos los perfiles y, con `--purge`, su inicio de sesión de `bw`.

## [0.3.5] - 2026-12-13

`sshb` en Windows cuando PowerShell no deja cargar el perfil.

### Agregado

- En Windows, `setup` detecta que la política `Restricted` de PowerShell impide cargar el perfil (y con él `sshb`) y ofrece cambiarla a `RemoteSigned` para el usuario, solo con su confirmación; `doctor` lo avisa con el comando.

## [0.3.4] - 2026-12-11

### Agregado

- `doctor` avisa de las llaves privadas guardadas en `~/.ssh` (en WSL, también en Windows), con o sin passphrase, y cómo llevarlas a Bitwarden. No las modifica.

## [0.3.3] - 2026-12-11

JetBrains Gateway funciona con un host normal creado con `--key`.

### Cambiado

- `ssh.pubkey_unbound` es `false` por defecto: los hosts ya no llevan `PubkeyAuthentication unbound`, con la que JetBrains Gateway fallaba (`Socket closed`). Un host creado con `--key` sirve para `ssh`, VS Code y Gateway. **Vuelve a escribir los hosts existentes** (`doctor` dice cómo).

## [0.3.2] - 2026-12-10

Corrige los hosts `--agent` en Windows y JetBrains Gateway. Si ya creaste alguno, vuelve a escribirlo (`doctor` lo indica).

### Corregido

- `host add --agent` ya no escribe `PubkeyAuthentication unbound`: con esa línea JetBrains Gateway no conectaba (`Socket closed`; en el servidor, `Too many authentication failures`).
- `host add --agent` escribe la ruta del agente de Windows como `//./pipe/openssh-ssh-agent`. Con `\\.\pipe\…`, el `ssh` de Windows no encontraba el agente (`Permission denied (publickey)`). **Los hosts `--agent` ya creados deben volver a escribirse**; `doctor` los detecta.

## [0.3.1] - 2026-12-10

Instalación guiada.

### Agregado

- `setup` ofrece instalar lo que falte y solo actúa con tu confirmación (o `--install-missing`): el CLI `bw` desde los releases de Bitwarden con su SHA-256 verificado, `linger` con `sudo` y deshabilitar el servicio `ssh-agent` de Windows (con el permiso de administrador de Windows).
- El perfil agrega `~/.local/bin` al `PATH` cuando los programas viven ahí y falta.

### Corregido

- `setup` sin agente ya no imprime los errores internos de cada socket (están en `--verbose`).

## [0.3.0] - 2026-12-10

Fase F3: agente, puente de WSL, `setup`, diagnóstico y actualización. Primera versión pública y firmada.

### Agregado

- Licencia MIT.
- `setup` y `doctor` avisan si `bw` es anterior a la 2025.1.2.
- `setup`: prepara el equipo de forma repetible (puente como servicio de usuario en WSL, perfil del shell, `Include`, comprobaciones de `bw` y del agente) y reemplaza, con confirmación, la versión anterior en shell script.
- `doctor [--json]`: diagnóstico sin cambios, con causa y arreglo de cada problema.
- `uninstall [--purge] [--remove-hosts]`: revierte `setup`. Desde ahora se anotan los `.pub` escritos para que `--purge` borre solo esos.
- `update [--check] [--force]`: actualiza desde GitHub verificando la firma y el checksum. Los releases se firman desde ahora, y `setup` en WSL descarga el ejecutable de Windows de su misma versión.
- `bridge` (WSL) y `relay` (Windows, oculto): llevan el agente SSH de Bitwarden de Windows a `~/.ssh/agent.sock` sin `socat` ni `npiperelay`.
- Paquete interno `agent`: encuentra el agente SSH de cada plataforma y distingue sin agente, agente sin llaves (Bitwarden bloqueado) y agente con llaves.

### Cambiado

- `connect` sin `-i` usa la llave propia del host cuando el destino es un host administrado; antes ofrecía la llave por defecto.

## [0.2.0] - 2026-12-10

Fase F2: configuración SSH y conexión. Validada en WSL y en el OpenSSH de Windows contra un servidor real (ver `PLAN.md`, sección 12).

### Agregado

- `host add [alias] [host] [usuario] [puerto]` con `--key`, `--new-key`, `--agent` y `--target`: escribe el bloque en `~/.ssh/bwkeyssh/hosts.conf` y deja el `Include` marcado al inicio de `~/.ssh/config` (en WSL, también el de Windows). `--new-key` crea una llave Ed25519 en Bitwarden y se puede repetir.
- `host list [--json]` y `host rm <alias>`.
- `connect [-i llave] destino [opciones de ssh...]`: ejecuta `ssh -i ~/.ssh/<llave>.pub -o IdentitiesOnly=yes` con el resto de argumentos tal cual; devuelve el código de salida de `ssh`.
- `host authorize <alias> [--with <llave>]`: agrega la llave del host a `~/.ssh/authorized_keys` del servidor, sin duplicar y con permisos correctos; si falla, imprime el `ssh-copy-id` exacto.
- Paquete interno `sshconfig` (base de `host`): edita `~/.ssh/bwkeyssh/hosts.conf` y mantiene un `Include` marcado al inicio de `~/.ssh/config`. Conserva comentarios, bloques ajenos, CRLF/BOM y enlaces simbólicos; respalda antes de escribir; es idempotente.

### Corregido

- Las llaves OpenSSH que escribe la herramienta (`keys import`, `host add --new-key`, `keys export -f openssh`) usan líneas de 70 columnas, como `ssh-keygen`. Con las 64 de Go, el agente SSH de Bitwarden de escritorio no las cargaba. **Las llaves creadas en Bitwarden con la 0.1.x quedan afectadas:** bórralas y vuelve a importarlas.

## [0.1.1] - 2026-12-09

Validación de F1 con `bw` 2026.11.1 real en WSL (ver `PLAN.md`, sección 12); corrige lo que apareció.

### Cambiado

- `keys import`: las llaves OpenSSH cifradas que ya están en Bitwarden (o repetidas) se reconocen por su parte pública y no piden la passphrase; solo se pide cuando hay que crear el elemento.

### Corregido

- Una contraseña maestra vacía se trata como incorrecta y se vuelve a preguntar, en lugar de mostrar el error en inglés de `bw`.
- Los errores de `bw` ya no incluyen el aviso `DeprecationWarning` de Node.
- `keys import`: una passphrase vacía en una llave cifrada se trata como incorrecta y se vuelve a preguntar, en lugar de fallar con `bcrypt_pbkdf: empty password`.
- Una contraseña maestra incorrecta se reconoce también con `bw` 2026.11.1 (`Cryptography error, The decryption operation failed`); antes se reintentaba como si fuera un fallo de red.
- `bw` se ejecuta con `BW_NOINTERACTION=true`: nunca pregunta la contraseña por su cuenta; los secretos solo llegan por entorno o stdin.

## [0.1.0] - 2026-12-09

Fase F1: gestión de llaves. Probada solo con un `bw` simulado; falta la validación con un `bw` real (ver `PLAN.md`, sección 12).

### Agregado

- `keys list [--scope] [--json]`: llaves SSH de Bitwarden (nombre sin prefijo, tipo, huella, alcance).
- `keys pub [nombres...] [-a] [-d carpeta...]`: escribe los `.pub` (en WSL, también en Windows); no reescribe los idénticos y respalda los distintos.
- `keys import [rutas...]`: importa llaves OpenSSH, PEM (PKCS#1, SEC1, PKCS#8 plano y cifrado) y PPK v2/v3 a Bitwarden; sincroniza antes y se detiene si no puede; agrupa duplicados por huella; `--dry-run`, `--org`/`--collection`, `--passphrase-file` y `--remove-originals` (solo borra lo confirmado en Bitwarden tras un nuevo `sync`).
- `keys export <nombre> -f openssh|pem|ppk`: exporta una llave con permisos `0600` (passphrase opcional, PPK v2/v3), con confirmación antes de sobrescribir.
- `keys default [nombre]`: muestra o cambia `keys.default_key` editando solo esa línea del `config.toml`.
- `lock`: bloquea Bitwarden y borra la sesión guardada.
- Sesión de `bw` en memoria temporal del usuario (carpeta `0700`, archivo `0600`; ACL con `icacls` en Windows), validada con `bw status`; reintentos (hasta 4) de `sync`, `create` y `edit`; `NODE_OPTIONS` para `bw`; la contraseña y el JSON de las llaves nunca viajan como argumentos.
- Datos de prueba (`make testdata`) en todos los formatos, con `manifest.json`.

### Cambiado

- Los errores muestran solo el mensaje y la sugerencia; la causa técnica aparece con `--verbose`.

## [0.0.2] - 2026-12-09

Correcciones de la revisión de F0 y documentación. También valida el nuevo flujo de release.

### Agregado

- `README.md` con instalación, configuración (archivo, variables de entorno, precedencia, llaves de organización) y desarrollo.
- Este `CHANGELOG.md`.

### Corregido

- Las contraseñas se leen como bytes con `x/term`, para poder borrarlas de memoria después de usarlas.
- La carpeta de usuario de Windows se detecta bien desde WSL aunque el nombre tenga tildes o eñes (`José`, `Muñoz`).

### Seguridad

- CI y release usan actions fijadas por SHA y versiones fijas de Go y de las herramientas; el release solo publica si pasan vet, pruebas, lint y govulncheck. Dependabot propone las actualizaciones.

### Decidido

- Versión mínima soportada: Bitwarden escritorio **2025.1.2** y CLI `bw` **2025.1.2**. Con versiones menores, `setup` y `doctor` mostrarán un aviso sin bloquear.
- Las llaves en colecciones de organización se permiten, pero solo si se activan (`bitwarden.scope = "org"` o `"all"`, o `--org`/`--collection`). Por defecto se usan solo las personales.

## [0.0.1] - 2026-12-09

Primera versión de prueba: base del proyecto (fase F0). Sirve para validar la CI y el proceso de release; aún no gestiona llaves.

### Agregado

- Comando raíz con las opciones globales `--config`, `--no-input`, `--json`, `--verbose` y `--yes`, y ayuda en español.
- `version [--json]`: nombre, versión y commit.
- `config show [--json]`: configuración efectiva y el origen de cada valor (por defecto, archivo, variable de entorno u opción).
- `config path`: ruta del archivo de configuración.
- Configuración en TOML con variables `BWKEYSSH_*` y precedencia opciones > entorno > archivo > valores por defecto. Acepta CRLF y BOM, e informa la línea de los errores.
- Detección de Windows, WSL, Linux y macOS, y de la carpeta de usuario de Windows desde WSL.
- Preguntas interactivas y modo sin terminal o `--no-input` (error con la opción que falta, código 2).
- Códigos de salida: 0 ok, 1 error, 2 uso incorrecto, 3 Bitwarden bloqueado, 4 agente no disponible.
- Binarios para Windows, Linux y macOS (amd64 y arm64) con `checksums.txt`.
- Entorno de desarrollo con Docker Compose y CI en Ubuntu, Windows y macOS.

[Unreleased]: https://github.com/letkode/bwkeyssh/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/letkode/bwkeyssh/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/letkode/bwkeyssh/compare/v0.3.5...v0.4.0
[0.3.5]: https://github.com/letkode/bwkeyssh/compare/v0.3.4...v0.3.5
[0.3.4]: https://github.com/letkode/bwkeyssh/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/letkode/bwkeyssh/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/letkode/bwkeyssh/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/letkode/bwkeyssh/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/letkode/bwkeyssh/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/letkode/bwkeyssh/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/letkode/bwkeyssh/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/letkode/bwkeyssh/compare/v0.0.2...v0.1.0
[0.0.2]: https://github.com/letkode/bwkeyssh/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/letkode/bwkeyssh/releases/tag/v0.0.1
