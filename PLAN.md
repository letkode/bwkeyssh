# Plan de implementación — CLI de llaves SSH con Bitwarden

> **Nombre del comando: `bwkeyssh`.** Si cambia, todo el código debe poder renombrarse tocando muy pocos lugares (ver sección 2).

Este plan está escrito para que un agente de código (Claude Code) lo implemente por fases. Cada tarea tiene un identificador, los archivos que toca, el detalle de lo que hay que hacer y sus criterios de aceptación.

---

## 0. Cómo trabajar con este plan

1. Trabaja **una fase a la vez**, en orden: F0 → F1 → F2 → F3.
2. Dentro de una fase, sigue el orden de las tareas salvo que una dependencia indique otra cosa.
3. Al terminar cada tarea: pruebas en verde, `go vet` y el linter sin errores. Marca la casilla `[x]` de la tarea en este archivo.
4. **Al terminar cada fase, detente** y entrega un resumen: qué se hizo, qué pruebas lo respaldan y qué quedó pendiente. No empieces la fase siguiente sin aprobación humana.
5. Si una tarea obliga a cambiar el alcance, una restricción o una decisión de este plan, **pregunta antes**. No lo resuelvas por tu cuenta.
6. Si algo de este plan resulta falso al implementarlo (una ruta, un formato, un comportamiento de `bw`), anótalo en la sección 12 con la evidencia y sigue con lo que sí está claro.

---

## 1. Contexto

La herramienta permite que un equipo cumpla la política de **no tener llaves SSH privadas en los equipos**:

- Las llaves privadas viven solo en **Bitwarden**.
- La **app de escritorio de Bitwarden** es el agente SSH que firma las conexiones.
- `bwkeyssh` **no reemplaza** a Bitwarden ni a su agente: prepara el equipo, migra llaves hacia Bitwarden, exporta cuando una herramienta lo exige, genera los `.pub`, administra la configuración SSH y conecta WSL con el agente de Windows.

Reemplaza a un conjunto de scripts bash ya probados en uso real (sección 10 recoge lo aprendido con ellos).

**Plataformas:** Windows nativo, WSL (Ubuntu), Linux y macOS, con el mismo código.

---

## 2. Nombre y renombrado

- Binario y comando: `bwkeyssh` (en Windows, `bwkeyssh.exe`).
- Módulo Go: `github.com/<owner>/bwkeyssh` (el owner lo define el humano en F0).
- El nombre aparece **solo** en:
  1. `go.mod` (ruta del módulo).
  2. `internal/buildinfo/buildinfo.go`: `const Name = "bwkeyssh"`. Todo texto visible, rutas de configuración, nombres de servicio, marcas en archivos y mensajes usan esta constante.
  3. `cmd/bwkeyssh/` (carpeta del `main`).
  4. `.goreleaser.yaml` y los workflows.
- Prohibido escribir `"bwkeyssh"` como literal en cualquier otro lugar. Una prueba (`TestNoHardcodedName`) recorre el código y falla si encuentra el literal fuera de esos archivos.
- Derivados de `buildinfo.Name` (ejemplos con `bwkeyssh`):
  - Configuración: `~/.config/bwkeyssh/config.toml` · `%APPDATA%\bwkeyssh\config.toml`
  - Archivo de hosts: `~/.ssh/bwkeyssh/hosts.conf`
  - Marcas: `# >>> bwkeyssh >>>` / `# <<< bwkeyssh <<<`
  - Servicio systemd: `bwkeyssh-agent-bridge.service`
  - Variables de entorno: prefijo `BWKEYSSH_` (derivado como `strings.ToUpper(Name) + "_"`)

---

## 3. Restricciones no negociables

1. **Ninguna llave privada se escribe en disco**, salvo en `keys export`, que es explícito. Las conversiones se hacen en memoria. Los buffers con material privado se sobrescriben con ceros después de usarse (`clear(b)`).
2. **La passphrase nunca viaja como argumento** de línea de comandos. Se lee desde la terminal sin eco, o desde un archivo con `--passphrase-file`.
3. **La sesión de `bw` nunca va a disco persistente** ni a un perfil de shell. Ver T1.3 (caché en memoria temporal).
4. **Los logs nunca muestran** el contenido de llaves, passphrases ni la sesión de `bw`. Sí nombres y huellas.
5. **Idempotencia:** repetir un comando no duplica nada (compara por huella en Bitwarden; reemplaza bloques marcados en archivos).
6. **Respaldos:** antes de modificar un archivo del usuario (`~/.ssh/config`, perfil del shell), se guarda una copia `<archivo>.bak-<YYYYMMDD-HHMMSS>`.
7. **Nada de dependencias de sistema** salvo el CLI `bw` de Bitwarden (y `ssh`, que ya existe). Sin `jq`, `puttygen`, `python`, `socat`, `npiperelay` ni `ssh-keygen` en tiempo de ejecución. En las pruebas sí se pueden usar `ssh-keygen` y `puttygen` para validar compatibilidad, saltándose la prueba si no están instalados.
8. **Interactivo o no interactivo:** si falta un dato obligatorio y hay terminal, se pregunta con un menú. Sin terminal (o con `--no-input`), falta un dato → error claro con el flag que falta. Nunca se cuelga esperando entrada.
9. **Mensajes al usuario en español.** Identificadores, comentarios y commits en inglés.

---

## 4. Stack

| Necesidad | Elección |
|---|---|
| Lenguaje | Go 1.24 o superior |
| Comandos y flags | `github.com/spf13/cobra` |
| Menús y preguntas | `github.com/charmbracelet/huh` |
| Configuración | `github.com/BurntSushi/toml` |
| Llaves SSH, `.pub`, huellas, agente | `golang.org/x/crypto/ssh`, `golang.org/x/crypto/ssh/agent` |
| PEM | `crypto/x509`, `encoding/pem` |
| PPK | Implementación propia + `golang.org/x/crypto/argon2` (y `crypto/hmac`, `crypto/aes`) |
| Named pipes de Windows | `github.com/Microsoft/go-winio` |
| Lectura de passphrase sin eco | `golang.org/x/term` |
| Lint | `golangci-lint` |
| Vulnerabilidades | `govulncheck` |
| Releases | GoReleaser |

Agregar otra dependencia requiere justificarla en el resumen de la fase.

---

## 5. Estructura del repositorio

```text
bwkeyssh/
├── cmd/bwkeyssh/main.go
├── internal/
│   ├── buildinfo/      # Name, Version, Commit (inyectados con -ldflags)
│   ├── cli/            # un archivo por comando; solo parsea flags, pregunta y llama a los paquetes
│   ├── config/         # TOML + variables BWKEYSSH_* + flags; precedencia y "config show"
│   ├── keys/           # parse/format: OpenSSH, PEM (PKCS#1, PKCS#8, SEC1), PPK v2/v3; huellas; .pub
│   ├── vault/          # interfaz Vault + implementación con el CLI bw; caché de sesión
│   ├── sshconfig/      # archivo de hosts propio, bloque Include marcado, CRLF, respaldos
│   ├── agent/          # descubrir y probar el agente; bridge (Unix) y relay (Windows)
│   ├── platform/       # detección de SO/WSL, rutas, servicios; build tags por sistema
│   ├── shellprofile/   # bloques marcados en .bashrc/.zshrc/.profile y perfil de PowerShell
│   └── ui/             # preguntas, menús, salida con colores, modo --no-input
├── testdata/keys/      # llaves de prueba en todos los formatos (ver T1.1)
├── scripts/            # gen-testdata.sh (regenera testdata con ssh-keygen/puttygen)
├── .github/workflows/  # ci.yml, release.yml
├── .goreleaser.yaml
├── Makefile            # build, test, lint, vuln, testdata
├── PLAN.md
└── CLAUDE.md
```

Reglas de dependencia entre paquetes: `cli` puede usar todos; `vault` puede usar `keys`; `agent`, `sshconfig` y `shellprofile` pueden usar `platform`; nadie importa `cli`. Ningún paquete fuera de `cli` y `ui` escribe en la terminal.

---

## 6. Convenciones

- **Errores:** `fmt.Errorf("contexto: %w", err)`. Los errores visibles al usuario tienen un mensaje en español y, si aplica, una sugerencia (`Sugerencia: ejecuta bwkeyssh doctor`). Tipo `ui.UserError{Msg, Hint}`.
- **Códigos de salida:** `0` ok · `1` error general · `2` uso incorrecto (flags) · `3` Bitwarden bloqueado o sin sesión · `4` agente no disponible.
- **Salida:** texto para personas por defecto; `--json` en `keys list`, `host list`, `doctor` y `config show` para scripts.
- **Flags globales:** `--config`, `--no-input`, `--json`, `--verbose`, `--yes` (asume "sí" en confirmaciones no destructivas).
- **Pruebas:** tabla de casos (`[]struct{...}`), `t.TempDir()` para archivos, sin red, sin `bw` real.
- **Commits:** Conventional Commits (`feat(keys): ...`). Un commit por tarea como mínimo.

---

## 7. Estrategia de pruebas

- **`vault` con interfaz:** `type Vault interface { Unlock(ctx) error; Sync(ctx) error; ListSSHKeys(ctx, Scope) ([]Item, error); GetSSHKey(ctx, id) (Item, error); CreateSSHKey(ctx, NewItem) (Item, error); UpdateNotes(ctx, id, notes) error; Lock(ctx) error }`. En pruebas se usa una implementación en memoria (`vault/fake`).
- **`bw` simulado:** para probar la implementación real, un binario de prueba (`internal/vault/testdata/fakebw/`) compilado en `TestMain` que imita `unlock --raw`, `sync`, `list items`, `get item`, `get template item`, `encode`, `create item`, `edit item`, `lock` y `status`, guardando en un JSON temporal. Debe poder simular fallos de red intermitentes (variable de entorno) para probar los reintentos.
- **`platform` con interfaz:** las pruebas de `setup`, `doctor` y `agent` usan una plataforma falsa.
- **Agente:** pruebas con `agent.NewKeyring()` de `x/crypto/ssh/agent` sirviendo en un socket temporal.
- **Compatibilidad real:** pruebas marcadas que, si están instalados, validan con `ssh-keygen` (OpenSSH y PEM) y `puttygen` (PPK) que lo exportado se puede leer y da la misma huella.
- **CI:** matriz `ubuntu-latest` y `windows-latest`; en Ubuntu además `go vet` para `GOOS=darwin` (compila el código y las pruebas, no las ejecuta). En Windows corren las pruebas de named pipes. macOS se quitó de la matriz por decisión del usuario (2026-12-10): GitHub a menudo no asignaba runner.

---

## 8. Fases y tareas

### F0 — Base del proyecto

- [x] **T0.1 Esqueleto.** `go mod init`, `cmd/bwkeyssh/main.go`, `internal/buildinfo` (Name, Version, Commit con `-ldflags`), comando raíz de cobra con los flags globales, `bwkeyssh version`, `Makefile`.
  - Acepta: `bwkeyssh version` imprime nombre, versión y commit; `make build test lint` funciona.
- [x] **T0.2 Prueba de nombre.** `TestNoHardcodedName` según la sección 2.
- [x] **T0.3 Configuración.** Paquete `config`: estructura (sección 9.5), carga TOML, variables `BWKEYSSH_*`, flags; precedencia flags > entorno > archivo > defaults. `bwkeyssh config show [--json]` (valor efectivo y su origen) y `bwkeyssh config path`.
  - Acepta: pruebas de precedencia por cada clave; archivo inexistente = defaults sin error; TOML inválido = error con línea.
- [x] **T0.4 UI.** Paquete `ui`: preguntas (texto, sí/no, selección de lista con búsqueda, contraseña sin eco), `--no-input`, `UserError` y códigos de salida.
  - Acepta: sin terminal y con dato faltante → error con el flag requerido, código 2.
- [x] **T0.5 Plataforma.** Paquete `platform`: detectar Windows, WSL (`/proc/version` contiene `microsoft`), Linux, macOS; rutas de `~/.ssh`, configuración y caché; en WSL, la carpeta de usuario de Windows (`cmd.exe /c echo %USERPROFILE%` + `wslpath`, ejecutado desde `/mnt/c`).
  - Acepta: pruebas con plataforma falsa; en WSL real, la ruta de Windows se detecta.
- [x] **T0.6 CI y release.** `ci.yml` (build, test, vet, golangci-lint, govulncheck en los tres SO) y `release.yml` con GoReleaser para `windows/{amd64,arm64}`, `linux/{amd64,arm64}`, `darwin/{amd64,arm64}` y checksums.
  - Acepta: CI en verde; un tag `v0.0.1` de prueba produce los binarios.

**Fin de F0:** detenerse y resumir.

### F1 — Llaves

- [x] **T1.1 Datos de prueba.** `scripts/gen-testdata.sh` genera en `testdata/keys/`: Ed25519, RSA 2048, ECDSA P-256; cada una en OpenSSH (sin y con passphrase), PEM PKCS#1 (RSA) / SEC1 (ECDSA), PKCS#8 (sin y con cifrado), PPK v2 y v3 (sin y con passphrase), sus `.pub`, un certificado X.509 (`.crt`) y un `.csr` para los casos "no es llave"; archivos con CRLF y con BOM UTF-8. Un `manifest.json` con la huella esperada de cada llave y la passphrase de prueba. Se versionan (son llaves de prueba, no reales).
- [x] **T1.2 Paquete `keys`.**
  - `Detect(data []byte) (Format, error)`: OpenSSH, PEM-PKCS1, PEM-SEC1, PKCS8, PKCS8-encrypted, PPKv2, PPKv3, PublicOpenSSH, PublicSSH2 (RFC 4716, `---- BEGIN SSH2 PUBLIC KEY ----`), Certificate, Unknown. Tolera CRLF y BOM.
  - `Parse(data, passphraseFunc) (crypto.Signer, comment, error)`: pide la passphrase solo si hace falta.
  - `Format(key, Format, opts{Passphrase, PPKVersion, Comment}) ([]byte, error)` para OpenSSH, PEM (RSA → PKCS#1, ECDSA → SEC1, **Ed25519 → PKCS#8**) y PPK v2/v3.
  - `Fingerprint(pub) string` (`SHA256:...`), `AuthorizedKey(pub, comment) string`.
  - PPK: seguir la especificación de PuTTY (formato de archivo PPK, apéndice de la documentación de PuTTY). v3 usa Argon2 para derivar la clave cuando hay passphrase y HMAC-SHA-256 para el MAC; v2 usa SHA-1. Validar contra los archivos de `puttygen` de T1.1 en vez de asumir parámetros.
  - Acepta: para cada archivo de `testdata`, `Detect` acierta, `Parse` da la huella del manifiesto y `Format → Parse` vuelve a dar la misma huella en todos los formatos de salida. Si `ssh-keygen` y `puttygen` existen, leen lo exportado.
- [x] **T1.3 Paquete `vault`.** Implementación con el CLI `bw` (proceso hijo, nunca shell):
  - Siempre con `NODE_OPTIONS="--dns-result-order=ipv4first --no-network-family-autoselection"` (ver sección 10) salvo que el usuario ya defina `NODE_OPTIONS`.
  - `BW_SESSION` se pasa por variable de entorno al proceso hijo, nunca como argumento.
  - Reintentos: hasta 4 intentos con espera de 3, 6, 9 y 12 s en `sync`, `create`, `edit`. Si `sync` falla tras los reintentos, el comando se detiene **sin modificar nada** (sin sincronizar no se sabe qué existe).
  - Elementos SSH: `type == 5`, campo `sshKey{privateKey, publicKey, keyFingerprint}`. Crear: `bw get template item` → completar → `bw encode` → `bw create item`. Para organización: `organizationId` y `collectionIds`.
  - Alcance (`personal | org | all`) filtrando por `organizationId`.
  - **Caché de sesión:** guardar `BW_SESSION` en memoria temporal (Linux/WSL: `$XDG_RUNTIME_DIR/bwkeyssh/session`, o `/run/user/<uid>`; macOS: `$TMPDIR` del usuario; Windows: `%LOCALAPPDATA%\Temp\bwkeyssh\session` con ACL solo para el usuario) con permisos `0600`. Antes de usarla, validar con `bw status`; si está bloqueada o no es válida, borrarla y pedir la contraseña. `bwkeyssh lock` borra la caché y ejecuta `bw lock`. Desactivable con `session.cache = false` o `BWKEYSSH_NO_SESSION_CACHE=1`.
  - Acepta: pruebas con `fakebw` para cada operación, reintentos con fallos simulados, detención si `sync` falla, caché válida/inválida/desactivada.
- [x] **T1.4 `bwkeyssh keys list`.** Columnas: nombre (sin prefijo), tipo, huella, alcance. `--scope`, `--json`.
- [x] **T1.5 `bwkeyssh keys pub [nombres...] [-a] [-d carpeta...]`.** Sin argumentos ni `-a`: muestra la ayuda. Destino por defecto: `~/.ssh` y, en WSL, también la `.ssh` de Windows. No reescribe un `.pub` idéntico (ignora CRLF al comparar). Nombres sin distinguir mayúsculas; `.pub` opcional en el argumento.
- [x] **T1.6 `bwkeyssh keys import [rutas...]`.** Rutas = archivos o carpetas (por defecto `keys.import_dir` de la configuración). Para cada archivo: detectar, omitir públicas/certificados/desconocidos con su motivo, parsear (pidiendo passphrase si hace falta), calcular huella, **agrupar duplicados por huella** (el primero da el nombre; quitar `.pem`, `.ppk`, `.key` del nombre), y crear en Bitwarden si la huella no existe. Muestra un resumen por archivo (`IMPORTADA`, `YA EXISTE`, `DUPLICADA de X`, `OMITIDA`, `FALLÓ`) y totales. `--dry-run` no crea nada. `--org`/`--collection`. `--remove-originals` borra los archivos solo si su huella quedó confirmada en Bitwarden tras un `sync`. Notas del elemento: `Importada el <fecha>` + `Config: IdentityFile ~/.ssh/<nombre>.pub`.
  - Acepta: con la carpeta `testdata` y `fakebw`: los duplicados se agrupan, una segunda ejecución da todo `YA EXISTE`, `--dry-run` no llama a `create`, ninguna llave privada aparece en disco (la prueba revisa `t.TempDir()` y el directorio temporal del sistema).
- [x] **T1.7 `bwkeyssh keys export <nombre> -f openssh|pem|ppk [-o carpeta] [--no-passphrase] [--ppk-version 2|3] [--passphrase-file f]`.** Interactivo si faltan nombre o formato. Archivo `0600`; aviso si la carpeta está bajo `/mnt/` (Windows desde WSL); confirma antes de sobrescribir; mensaje final recordando borrar la copia.
- [x] **T1.8 `bwkeyssh keys default [nombre]`.** Muestra o cambia `keys.default_key` en el archivo de configuración.
- [x] **T1.9 `bwkeyssh lock`.** Ver T1.3.

**Fin de F1:** detenerse y resumir.

### F2 — Configuración SSH y conexión

- [x] **T2.1 Paquete `sshconfig`.**
  - Archivo propio: `~/.ssh/bwkeyssh/hosts.conf` (Windows: `%USERPROFILE%\.ssh\bwkeyssh\hosts.conf`).
  - Asegura **al inicio** de `~/.ssh/config` un bloque marcado `Include ~/.ssh/bwkeyssh/hosts.conf`. Va al inicio porque en `ssh_config` gana el primer valor que coincide.
  - Agregar, reemplazar y quitar bloques `Host` por alias dentro del archivo propio, conservando comentarios y bloques ajenos; sin líneas vacías dobles.
  - Respeta el formato de línea existente (CRLF en Windows), crea respaldo antes de escribir y deja `0600` en Unix.
  - Acepta: pruebas de agregar, reemplazar, quitar y repetir (idempotente); un archivo CRLF sigue siendo CRLF; los comentarios del host siguiente sobreviven al reemplazar uno anterior; `ssh -G <alias>` (si existe `ssh`) refleja los valores.
- [x] **T2.2 `bwkeyssh host add [alias] [host] [usuario] [puerto]`.** Pregunta lo que falte. Modos:
  - `--key <nombre>`: `IdentityFile ~/.ssh/<nombre>.pub` + `IdentitiesOnly yes`.
  - Sin `--key`: usa `keys.default_key`.
  - `--new-key`: crea en Bitwarden una llave Ed25519 nueva para ese host (generada en memoria con `crypto/ed25519`), genera su `.pub` y la usa.
  - `--agent` (para JetBrains Gateway y clientes que no aceptan `.pub` en `IdentityFile`): sin `IdentityFile`; en Windows escribe `IdentityAgent \\.\pipe\openssh-ssh-agent`.
  - Si `ssh.pubkey_unbound = true` (por defecto `false` desde 2026-12-11, ver sección 12): escribe `PubkeyAuthentication unbound`.
  - `--target windows|local|both` (en WSL, por defecto `both` para `--key`, `windows` para `--agent`).
  - Aviso al usar la llave por defecto: da acceso a todos los servidores que la aceptan; sugiere `--new-key` para producción o clientes.
  - Al final muestra el comando para autorizar la llave en el servidor (ver T2.4).
- [x] **T2.3 `bwkeyssh host list [--json]` y `bwkeyssh host rm <alias>`.**
- [x] **T2.4 `bwkeyssh host authorize <alias> [--with <llave-con-acceso>]`.** Equivalente a `ssh-copy-id`: conecta con `ssh` usando la llave que ya tiene acceso y agrega la `.pub` del host (o la por defecto) a `~/.ssh/authorized_keys` del servidor si no está, con permisos correctos. Si no puede, imprime el comando `ssh-copy-id` exacto.
- [x] **T2.5 `bwkeyssh connect [-i llave] destino [opciones ssh...]`.** Ejecuta `ssh -i ~/.ssh/<llave>.pub -o IdentitiesOnly=yes <resto>`; si no hay `-i`, la llave del host cuando el destino es un host administrado con `IdentityFile` (cambio aprobado el 2026-12-10) y si no la llave por defecto. `-i` recibe solo el nombre (sin ruta ni `.pub`) y puede ir en cualquier posición; el resto de argumentos pasa tal cual a `ssh`. Error claro si falta el `.pub`, sugiriendo `bwkeyssh keys pub <llave>`.

**Fin de F2:** detenerse y resumir.

### F3 — Agente, puente, setup y diagnóstico

- [x] **T3.1 Descubrimiento del agente (`agent`).** Por plataforma: Windows → pipe `\\.\pipe\openssh-ssh-agent`; WSL → socket del puente; Linux/macOS → candidatos de socket de Bitwarden (verificarlos contra la documentación de Bitwarden y registrar las rutas confirmadas en la sección 12), más `SSH_AUTH_SOCK`. Función `Probe()` que conecta y lista llaves con `x/crypto/ssh/agent` y distingue: sin agente, agente sin llaves (Bitwarden bloqueado), agente con llaves.
- [x] **T3.2 `bwkeyssh relay` (solo Windows).** Conecta stdin/stdout con el pipe del agente (`go-winio`), copia en ambos sentidos y termina limpio al cerrarse cualquiera. Comando oculto en la ayuda.
- [x] **T3.3 `bwkeyssh bridge` (solo WSL).** Escucha en `~/.ssh/agent.sock` (socket `0600`, carpeta `0700`); por cada conexión lanza `bwkeyssh.exe relay` (ruta de Windows resuelta en el setup) y copia datos en ambos sentidos. Borra un socket viejo al arrancar. Termina limpio con SIGTERM.
  - Acepta: prueba de integración en WSL (manual o en un runner con WSL): `SSH_AUTH_SOCK=~/.ssh/agent.sock ssh-add -l` lista las llaves de Bitwarden.
- [x] **T3.4 `bwkeyssh setup`.** Idempotente. Pasos con su resultado (`OK`, `AVISO`, `ERROR`):
  1. Verificar `bw` instalado; si falta, decir cómo instalarlo (no instalarlo en silencio).
  2. Windows/WSL: verificar que el servicio `ssh-agent` de Windows esté deshabilitado; si no, mostrar el comando de PowerShell (requiere administrador) y no continuar con el agente.
  3. WSL: copiar `bwkeyssh.exe` a `%LOCALAPPDATA%\bwkeyssh\bin\` (misma versión), instalar `bwkeyssh-agent-bridge.service` como servicio de usuario systemd (`Restart=always`, `RestartSec=2`), `loginctl enable-linger` si es posible. Si systemd no está activo: explicar cómo activarlo (`/etc/wsl.conf` → `[boot] systemd=true` y `wsl --shutdown`) y usar el modo de respaldo desde el perfil del shell.
  4. Perfil del shell (bloques marcados, sin duplicar, con respaldo): `SSH_AUTH_SOCK` (WSL/Linux/macOS), `NODE_OPTIONS` para `bw`, y la función/alias `sshb` → `bwkeyssh connect`. En Windows, perfil de PowerShell con la función `sshb`.
  5. Asegurar el `Include` de T2.1.
  6. Verificar con `agent.Probe()` y mostrar cuántas llaves se ven.
  7. Verificar sesión de `bw` (`bw status`); si no hay, indicar `bw login` (y `bw config server` si `bitwarden.server` está definido).
- [x] **T3.5 `bwkeyssh doctor [--json]`.** Revisa todo lo anterior y además: `.pub` de la llave por defecto presente (en WSL, también en Windows), hosts de `hosts.conf` cuyo `.pub` falta, `PubkeyAuthentication unbound` ausente en hosts administrados. Para cada problema muestra causa y arreglo según la tabla de la sección 10.2.
- [x] **T3.6 `bwkeyssh uninstall [--purge]`.** Revierte `setup`: quita bloques marcados de perfiles y `~/.ssh/config`, detiene y elimina el servicio del puente y su socket, elimina `bwkeyssh.exe` en Windows. Pregunta antes de borrar `hosts.conf`. No toca Bitwarden. Con `--purge`, borra también los `.pub` generados y la caché de sesión.
- [x] **T3.7 `bwkeyssh update`.** Consulta el último release, compara versiones, descarga el binario de su plataforma, verifica el checksum y se reemplaza (en Windows, renombrando el ejecutable en uso). En WSL actualiza también `bwkeyssh.exe`.

**Fin de F3:** detenerse y resumir. Criterio global: en un WSL limpio con Bitwarden configurado, `bwkeyssh setup` deja `ssh-add -l` mostrando las llaves sin `socat` ni `npiperelay`; `doctor` detecta cada falla de la sección 10.2; `uninstall` deja el equipo como estaba.

### F4 — Varias cuentas de Bitwarden (perfiles)

Contexto y decisión (2026-12-11): el usuario tiene una cuenta personal y tendrá una o más de empresa (posiblemente de dos empresas distintas). Está medido que el agente SSH de la app de Bitwarden **sirve solo las llaves de la cuenta activa** (sección 12), así que los perfiles se apoyan en ese agente: cambiar de cuenta en la app decide qué llaves hay. Un agente propio que junte las llaves de varias cuentas **queda fuera de esta fase** (idea futura).

Requisitos del usuario: número de perfiles abierto; al crear uno se pide un identificador; servidor configurable por perfil; organización y colección configurables, opcionales, y si falta la colección se elige de una lista; datos separados por cuenta para poder desinstalar una sola; el perfil actual sigue funcionando sin migrar nada.

- [x] **T4.1 Perfiles en la configuración.** `[profiles.<nombre>]` con las mismas claves que `[bitwarden]` (`server`, `item_prefix`, `scope`, `organization`, `collection`) y `default_key`. El bloque `[bitwarden]` actual es el perfil `personal` (implícito, sin migración). Selección: `--profile`, `BWKEYSSH_PROFILE`, `profile.default`. Nombres validados (`[a-z0-9-]`, sin colisión).
- [x] **T4.2 Bitwarden por perfil.** Cada perfil no personal usa su propio `BITWARDENCLI_APPDATA_DIR` (`<config>/profiles/<nombre>/bw`), su `bw config server` y su caché de sesión. El perfil `personal` conserva el directorio por defecto de `bw` (su inicio de sesión actual sigue vigente).
- [x] **T4.3 Comando `profile`.** `add <nombre>` (pregunta servidor, si usa organización y qué colección: la elige de una lista tras iniciar sesión; todo opcional y con flags para el modo sin terminal), `list`, `show`, `login`, `use` (cambia el predeterminado), `rm`.
- [x] **T4.4 `keys` y `host` con perfil.** Los comandos respetan el perfil. Los hosts de un perfil no personal van en `~/.ssh/bwkeyssh/hosts.<nombre>.conf` y sus `.pub` en `~/.ssh/bwkeyssh/<nombre>/`; el bloque `Include` pasa a cubrir todos los `hosts*.conf` (el archivo del perfil `personal` no cambia de sitio). Cada host guarda su perfil. `host add --multiplex` (opcional, apagado por defecto) añade `ControlMaster auto`/`ControlPersist` para reutilizar la conexión mientras se cambia de cuenta.
- [x] **T4.5 `connect` y `doctor` conscientes del perfil.** Si la llave del host no está en el agente, `connect` y `doctor` dicen qué cuenta activar en la app (y no un `Permission denied` sin explicación). `doctor` revisa cada perfil (sesión de `bw`, servidor, `.pub` de sus hosts).
- [x] **T4.6 `uninstall --profile <nombre>`.** Quita solo los hosts, `.pub`, caché de sesión y datos de `bw` de ese perfil (con confirmación). Sin `--profile`, el comportamiento actual (todo). No toca Bitwarden.
- [x] **T4.7 Documentación.** README (perfiles, límite de la cuenta activa, `ControlMaster`), CHANGELOG, esta sección 12.
- [x] **T4.8 Prueba real** con la cuenta personal y una de prueba o de empresa: crear el perfil, importar o crear una llave, `host add`, conectar con cada cuenta activa y comprobar el aviso cuando es la otra; `uninstall --profile`.

**Fin de F4:** detenerse y resumir. Criterio global: con dos perfiles, cada host conecta cuando su cuenta está activa en la app y explica qué activar cuando no; el perfil `personal` de una instalación existente funciona sin cambios; `uninstall --profile X` deja intacto el resto.

---

## 9. Especificaciones de referencia

### 9.1 Elemento SSH en Bitwarden

```json
{
  "type": 5,
  "name": "SSH - mi-servidor",
  "notes": "Importada el 2026-12-08\n\nConfig: IdentityFile ~/.ssh/mi-servidor.pub",
  "organizationId": null,
  "collectionIds": [],
  "sshKey": {
    "privateKey": "-----BEGIN OPENSSH PRIVATE KEY-----\n...",
    "publicKey": "ssh-ed25519 AAAA... ",
    "keyFingerprint": "SHA256:..."
  }
}
```

- El prefijo `SSH - ` es configurable (`bitwarden.item_prefix`).
- `privateKey` en formato OpenSSH **sin passphrase** (la protección es la bóveda).
- Campos personalizados opcionales `Host`, `HostName`, `User`, `Port`: si existen, `host add --from <llave>` puede usarlos (mejora futura, no obligatoria).

### 9.2 Ubicación del agente

| Plataforma | Agente |
|---|---|
| Windows | `\\.\pipe\openssh-ssh-agent` (requiere el servicio `ssh-agent` de Windows deshabilitado) |
| WSL | Socket del puente `~/.ssh/agent.sock` |
| Linux | Socket de Bitwarden escritorio (ruta a confirmar; varía con snap/flatpak) |
| macOS | Socket de Bitwarden escritorio (ruta a confirmar; varía entre `.dmg` y App Store) |

### 9.3 Bloque de un host administrado

```text
# mi-servidor - administrado por bwkeyssh (2026-12-08)
Host mi-servidor
    HostName servidor.ejemplo.com
    User usuario
    Port 2222
    IdentityFile ~/.ssh/mi-servidor.pub
    IdentitiesOnly yes
    PubkeyAuthentication unbound
```

Modo agente (Gateway), en el config de Windows:

```text
Host mi-servidor-gw
    HostName servidor.ejemplo.com
    User usuario
    IdentityAgent \\.\pipe\openssh-ssh-agent
    PubkeyAuthentication unbound
```

### 9.4 Bloque en el perfil del shell

```bash
# >>> bwkeyssh >>>
export SSH_AUTH_SOCK="$HOME/.ssh/agent.sock"
export NODE_OPTIONS="--dns-result-order=ipv4first --no-network-family-autoselection"
sshb() { bwkeyssh connect "$@"; }
# <<< bwkeyssh <<<
```

### 9.5 Configuración (`config.toml`)

```toml
[bitwarden]
server       = ""           # vacío = bitwarden.com
item_prefix  = "SSH - "
scope        = "personal"   # personal | org | all
organization = ""
collection   = ""

[keys]
default_key = "id_ed25519"
pub_dirs    = ["auto"]      # auto = ~/.ssh (+ .ssh de Windows desde WSL)
import_dir  = ""

[export]
format      = "openssh"     # openssh | pem | ppk
ppk_version = 3

[session]
cache = true

[ssh]
pubkey_unbound = false

[agent]
socket = "auto"

# Otras cuentas (F4): mismas claves que [bitwarden], más default_key.
# [bitwarden] es el perfil "personal"; un perfil no hereda nada de él.
[profiles.empresa-a]
server       = ""
scope        = "all"
organization = ""
collection   = ""
default_key  = ""           # vacío = keys.default_key

[profile]
default = "personal"
```

---

## 10. Lecciones de la versión bash (obligatorio respetarlas)

### 10.1 Comportamientos

1. **Servicio `ssh-agent` de Windows:** compite con Bitwarden por el pipe; el que arranca primero gana. Debe estar deshabilitado.
2. **Bitwarden con el agente SSH desactivado** produce el mismo síntoma que Bitwarden cerrado (`Error connecting to agent`). `doctor` debe sugerir revisar ambas cosas.
3. **`bw` en WSL falla de forma intermitente** (`ETIMEDOUT`, `Syncing failed`, `error sending request`) aunque `curl` funcione: es el tiempo límite corto de conexión de Node. Se resuelve con `NODE_OPTIONS="--dns-result-order=ipv4first --no-network-family-autoselection"`.
4. **Sin `sync` exitoso no se puede deduplicar:** importar con la caché local desactualizada creó duplicados en la versión bash. Por eso la importación se detiene si `sync` falla.
5. **Más de 6 llaves en el agente** → `Too many authentication failures` en clientes que no filtran. Por eso existe `IdentityFile <llave>.pub` + `IdentitiesOnly yes` y la llave por defecto.
6. **JetBrains Gateway:** no acepta `.pub` en `IdentityFile` (`No provider available for Unknown key file`); ignora la ruta de `IdentityAgent` en Windows, pero **la línea es necesaria** (sin ella no usa el agente de OpenSSH para Windows); da prioridad a la llave del agente cuyo `.pub` está en una ruta estándar (`~/.ssh/id_ed25519.pub`). De ahí el modo `--agent` y la llave por defecto `id_ed25519`.
7. **El `ssh` de WSL lee el `config` de WSL**, no el de Windows: los hosts deben escribirse en el que corresponda (`--target`).
8. **Archivos de Windows con CRLF** rompen la lectura de llaves PEM y el `config`; normalizar al leer y respetar el formato al escribir.
9. **`.pem` puede no ser una llave** (certificados, `.csr`) y un archivo sin extensión puede ser una llave pública SSH2 (`---- BEGIN SSH2 PUBLIC KEY ----`).
10. **Los mensajes de OpenSSH 10.1** sobre intercambio de claves no post-cuántico son advertencias del servidor, no fallas de `bwkeyssh`.

### 10.2 Tabla de diagnóstico para `doctor`

| Mensaje o síntoma | Causa | Arreglo |
|---|---|---|
| `Error connecting to agent` / `Could not open a connection` | Bitwarden cerrado, agente SSH desactivado o puente caído | Abrir Bitwarden y activar el agente; `bwkeyssh setup` |
| `The agent has no identities` | Bóveda bloqueada | Desbloquear Bitwarden |
| Llaves ausentes con Bitwarden abierto | Servicio `ssh-agent` de Windows activo | Comando de PowerShell para deshabilitarlo |
| `Too many authentication failures` | El cliente ofrece todas las llaves | `bwkeyssh host add --key`, o autorizar la llave por defecto |
| `Permission denied (publickey)` | Llave no autorizada o usuario incorrecto | `bwkeyssh host authorize` |
| `agent refused operation` | El agente puede necesitar `PubkeyAuthentication unbound` | `ssh.pubkey_unbound = true` y `bwkeyssh host add` |
| `No provider available for Unknown key file` | JetBrains con `.pub` en `IdentityFile` | Alias con `bwkeyssh host add --agent` |
| `ETIMEDOUT` / `Syncing failed` en `bw` | Red de Node en WSL | `NODE_OPTIONS` (lo aplica `bwkeyssh`) |

---

## 11. Definición de terminado (cada tarea)

- Código con pruebas que cubren los criterios de aceptación de la tarea.
- `go test ./...`, `go vet ./...`, `golangci-lint run` y `govulncheck ./...` sin errores.
- CI en verde (Linux y Windows; macOS solo se comprueba que compile).
- Ayuda del comando (`-h`) en español, con al menos un ejemplo.
- Casilla de la tarea marcada en este archivo.
- `README.md` actualizado si la tarea cambia cómo se instala, configura o usa la herramienta, y entrada en `CHANGELOG.md` (sección `[Unreleased]`).

---

## 12. Decisiones abiertas y hallazgos

**Para el humano:**

- [x] Nombre del comando: `bwkeyssh` (libre en GitHub al 2026-12-08).
- [x] Owner y visibilidad del repositorio: `github.com/letkode/bwkeyssh`, **público** desde el 2026-12-10 (licencia MIT), con el historial reescrito para quitar datos personales; los releases anteriores a la 0.3.0 se borraron.
- [x] Llaves en colecciones de organización: **sí, pero solo si se activa** (2026-12-09). Por defecto `bitwarden.scope = "personal"`; usar la organización exige `--org`/`--collection` o configurarlo explícitamente.
- [x] Versión mínima: **Bitwarden escritorio 2025.1.2 y CLI `bw` 2025.1.2** (2026-12-09, ver evidencia en hallazgos). Con una versión menor, `setup` y `doctor` muestran un AVISO con la versión encontrada y cómo actualizar; no bloquean.

**Hallazgos del agente durante la implementación** (agregar aquí con evidencia):

- **F0 — entorno.** El equipo de desarrollo no tiene Go: todo se ejecuta en el contenedor de `docker-compose.yml` (Go 1.27, golangci-lint v2, govulncheck, `ssh-keygen`, `puttygen`). Uso: `make docker T="test lint vuln"`. El compose usa `network_mode: bridge` porque el host no tiene pools de red libres para crear una red por proyecto.
- **F0 — `toml`:** los errores de tipo (`ppk_version = "tres"`) no son `toml.ParseError`; la línea solo viene en el texto (`toml: line 3 (last key ...)`). `config` la extrae con una expresión regular (prueba `TestFileErrors/wrong_type`).
- **F0 — CI en Windows:** el checkout convertía a CRLF y `gofmt` fallaba. `.gitattributes` fuerza LF y deja `testdata/**` sin conversión (T1.1 necesita archivos CRLF y con BOM).
- **F0 — decisiones tomadas (revisables):**
  - Orden: T0.4 y T0.5 antes de T0.3, porque `config path` necesita las rutas de `platform` y los errores de `ui`.
  - `TestNoHardcodedName` ignora los `.md` (documentación) y las apariciones de la ruta del módulo (`github.com/letkode/bwkeyssh`, inevitable en los `import`). El `Makefile` deriva el nombre de `go.mod`.
  - Variables de entorno: `BWKEYSSH_<SECCIÓN>_<CLAVE>` (p. ej. `BWKEYSSH_BITWARDEN_SCOPE`); listas separadas por comas; `BWKEYSSH_CONFIG` apunta al archivo; `BWKEYSSH_NO_SESSION_CACHE=1` ya fuerza `session.cache = false`.
  - Una clave desconocida en el TOML es un error (evita erratas silenciosas). Se respeta `XDG_CONFIG_HOME` en Linux/WSL/macOS.
  - El release publica binarios sueltos (`bwkeyssh_<os>_<arch>[.exe]`) y `checksums.txt`, sin archivos comprimidos, para que `update` y el setup de WSL los usen directamente.
  - Verificado en WSL2 real (2026-12-09): `TestWindowsHomeRealWSL` PASS (0.08 s) con el binario de prueba `platform` para linux/amd64; `TestDetect` y `TestDetectErrors` también en verde.
- **Versiones de Bitwarden (2026-12-09).** Escritorio: la documentación oficial del agente SSH exige la versión **2025.1.2 o superior**; las versiones de la Mac App Store no traen el agente (usar el `.dmg`). CLI `bw`: no hay nota de versión oficial; en el código de `bitwarden/clients`, el modelo `libs/common/src/models/export/ssh-key.export.ts` (con el que `bw get item`/`bw create item` leen y escriben `sshKey`) aparece en el tag `cli-v2024.12.0` y no existe en `cli-v2024.11.0`. No hay plantilla `item.sshKey` en `bw get template` (revisado hasta `cli-v2026.11.1`): hay que completar `sshKey` a mano sobre la plantilla `item`, como prevé T1.3. Pendiente: validarlo con un `bw` real al implementar T1.3.
- **Revisión de F0 (2026-12-09, agente revisor aparte).** Sin hallazgos críticos. Corregidos, cada uno con una prueba que primero falló:
  - La contraseña se leía con un formulario de `huh` como `string` (no se puede borrar de memoria). Ahora `ui.Prompter.Password` devuelve `[]byte` leído con `x/term` (prueba `TestTerminalPasswordReadsBytesWithoutEcho`); quien la usa debe hacer `clear()`.
  - `cmd.exe /c echo %USERPROFILE%` escribe en la página de códigos de la consola (CP850/437) y rompía nombres como `José` o `Muñoz`. Ahora se usa `cmd.exe /u` (UTF-16LE) y se decodifica (casos nuevos en `TestWindowsHome`).
  - CI y release: actions fijadas por SHA, versiones fijas de Go (1.27.5), golangci-lint (v2.15.0), govulncheck (v1.10.0) y GoReleaser (v2.20.5), también en `docker/Dockerfile`; el release solo publica si pasan vet, pruebas, lint y govulncheck; Dependabot para actions, módulos Go y la imagen Docker.
- **Pendientes que deja la revisión para F1 o después** (no son defectos de F0, pero no deben olvidarse):
  - T1.8: escribir `keys.default_key` editando solo esa línea del TOML (conservar comentarios, CRLF y BOM, respaldo `.bak-<fecha>`); `BurntSushi/toml` no conserva comentarios al reescribir. Avisar si una variable de entorno u opción tapa el valor escrito.
  - T1.3: antes de guardar `BW_SESSION`, comprobar que la carpeta de `XDG_RUNTIME_DIR` es absoluta, del usuario y `0700`; no reutilizar `platform.runCommand` con `bw` (copia stderr al error).
  - F1: `organization`/`collection` son nombres que hay que resolver a IDs; expandir `~` en `pub_dirs` e `import_dir`; un adaptador de preguntas en `app` que las pruebas puedan reemplazar, con salida a stderr para no ensuciar `--json`.
  - T3.5/T3.6: `doctor`, `setup` y `uninstall` deberían cargar la configuración en modo tolerante (informar claves desconocidas en vez de abortar).
  - T3.7: unificar el formato de versión (`make build` da `v0.0.1-3-gabc`, GoReleaser `0.0.1`) y verificar firma o procedencia del binario, no solo `checksums.txt`.
- **Hallazgos menores de la revisión, sin corregir** (a decidir): `help nope` termina con código 0 y muestra la ayuda general; algunos mensajes de `pflag` y el aviso de cobra al abrir el `.exe` con doble clic siguen en inglés; si WSL no tiene `cmd.exe` en el PATH o C: no está en `/mnt/c`, la detección falla sin alternativa; `WindowsHome` guarda también un error (por ejemplo, un contexto cancelado) y no reintenta; una variable de entorno vacía cuenta como no definida (no permite volver `bitwarden.server` a `""`); las preguntas interactivas no tienen pruebas; la sugerencia "ejecuta el comando en una terminal" no menciona `--no-input`; las sugerencias de error de configuración dependen del texto en inglés del error.
- **F1 — decisiones tomadas (revisables):**
  - `keys.Format(...)` del plan se llama `keys.Marshal(...)`: en Go no pueden coexistir un tipo y una función con el mismo nombre en un paquete. Además hay formatos solo de salida, `keys.PEM` (elige PKCS#1, SEC1 o PKCS#8 según la llave) y `keys.PPK` (según `PPKVersion`).
  - PBKDF2 (PKCS#8 cifrado) se implementó a mano (unas 20 líneas) en vez de usar `x/crypto/pbkdf2` (marcado como obsoleto) o `crypto/pbkdf2` (solo acepta la contraseña como `string`, que no se puede borrar de memoria).
  - Reintentos: 1 intento + 4 reintentos con esperas de 3, 6, 9 y 12 s (hasta 30 s). Solo se reintentan los fallos que pueden ser de red; "bloqueado", "sin sesión", "contraseña inválida" y "no encontrado" se devuelven al instante.
  - `keys list`, `pub` y `export` sincronizan, pero si falla avisan y siguen con los datos locales (son de lectura); `keys import` se detiene (T1.3).
  - `Vault` suma `ResolveOrganization` y `ResolveCollection` (nombre → ID con `bw list organizations` y `bw list org-collections`).
  - `keys import` suma `--passphrase-file` (sin terminal, regla 8 de CLAUDE.md); un nombre ya usado en Bitwarden por otra huella da `FALLÓ` en vez de crear un duplicado de nombre; el `.pub` que reemplaza `keys pub` deja respaldo `.bak-<fecha>`; `--remove-originals` sobrescribe con ceros antes de borrar (mejor esfuerzo en SSD).
  - `keys export` no deja respaldo al sobrescribir (un respaldo sería otra copia de la llave privada en disco); `--force` en vez de `--yes` para sobrescribir, porque `--yes` no vale para confirmaciones destructivas.
  - El comentario de una llave OpenSSH cifrada no se puede leer sin descifrar con bcrypt (`x/crypto` no lo expone): `Parse` devuelve comentario vacío en ese caso. El nombre de la llave sale del nombre del archivo, no del comentario.
  - Nuevos paquetes: `internal/fileutil` (respaldos `.bak-<fecha>` y escritura atómica) y `config.SetKey` (edición de una sola línea del TOML).
  - Hasta T1.9 los comandos nuevos van en un solo commit de CLI porque se llaman entre sí (`findItems`, `openVault`, ...).
- **F1 — límites conocidos:**
  - `bw` real no se probó (solo el `fakebw` de `internal/vault/testdata`). Sin verificar contra un `bw` 2025.1.2 real: la forma exacta de la plantilla `bw get template item` al crear elementos tipo 5, que `bw status` rechace una sesión inválida con `locked`, y los mensajes de error que usa `classify` ("Vault is locked", "Invalid master password", "not logged in"). Hace falta una prueba manual con una bóveda real antes de dar F1 por validada en uso.
  - **Evidencia con `bw` real (WSL del autor, 2026-12-09), parcial:** `bw status` devuelve JSON `{"serverUrl":null,"lastSync":...,"userEmail":...,"status":"locked"}`; `BW_SESSION=basura bw status` también devuelve `locked` (confirma la suposición de la sesión inválida). `bw get template item` devuelve la plantilla genérica tipo 1 sin `login`/`sshKey` (`{"type":1,"favorite":false,"reprompt":0,"name":...,"notes":...,"fields":[],"passwordHistory":[]}`); `CreateSSHKey` ya sobrescribe `type` y agrega `sshKey`, así que no depende de ella. Node emite `DeprecationWarning` de `punycode` por stderr: no afecta porque stdout y stderr se leen por separado. `bw` pregunta por su cuenta la contraseña maestra en una terminal (`? Master password`), incluso para `get template`: se agregó `BW_NOINTERACTION=true` al entorno de `bw`. `bw --version` = 2026.11.1 (cumple el mínimo 2025.1.2). Contraseña incorrecta en `bw unlock --passwordenv`: stderr `ERROR bitwarden_crypto::...` y `Cryptography error, The decryption operation failed` (NO `Invalid master password`): `classify` lo reconoce desde 0.1.1. Sin sesión, `bw list items` pregunta la contraseña en una terminal. Con `BW_NOINTERACTION=true` y sin sesión, `bw list items` dice `Vault is locked.` (lo reconoce `classify`). **Creación real de elementos tipo 5 OK** (`keys import` con ed25519 sin passphrase y RSA con passphrase, luego `YA EXISTE`; la sesión se reutiliza entre ejecuciones; la deduplicación por huella funciona). Hallazgo: una passphrase vacía producía `bcrypt_pbkdf: empty password` y `FALLÓ` sin repreguntar; ahora cuenta como incorrecta. Decisión (cerrada): una llave OpenSSH cifrada se identifica por la parte pública que va en claro en el archivo, así que `YA EXISTE`/`DUPLICADA` no piden la passphrase; solo se pide para crear el elemento (`keys.OpenSSHPublicKey`). **Validación F1 con `bw` 2026.11.1 real (WSL), 2026-12-09:** caché de sesión (permisos 0700/0600, reutilización, sesión inválida descartada, `lock`), `keys pub` (incluida la `.ssh` de Windows detectada desde WSL), `keys export` (openssh, pem y ppk; `ssh-keygen` lee las dos primeras; permisos 0600) y `--remove-originals` funcionan. Selección interactiva de `huh` probada en `keys export` (formato y llave; el filtro exige pulsar `/`). Hallazgo: Enter con la contraseña maestra vacía mostraba el error de `bw` en inglés con ruido de Node; corregido. **No probado:** `icacls` en un Windows real y abrir el `.ppk` en PuTTY/WinSCP.
  - Los textos de la llave privada pasan por `string` al decodificar el JSON de `bw` (no se pueden borrar de memoria); los `[]byte` propios sí se borran con `clear()`.
  - La ACL de Windows para la caché de sesión (`icacls`) compila y se revisa en CI, pero no se probó en un Windows real.
  - Las preguntas interactivas de `huh` (selección con búsqueda) no tienen pruebas automáticas; los comandos se probaron con un prompter simulado.

- **F2 — decisiones y límites:**
  - `sshconfig` edita por líneas, sin un parser completo: un bloque es sus comentarios pegados encima + la línea `Host` + sus opciones; los comentarios sueltos y las líneas en blanco entre bloques no pertenecen a ninguno y nunca se tocan. Reemplazar un host conserva las opciones que el usuario añadió a mano (p. ej. `ProxyJump`) y los comentarios propios sobre el bloque; solo cambia la cabecera `# alias - administrado por … (fecha)`. Repetir con los mismos datos no escribe ni respalda aunque cambie la fecha. Un `~/.ssh/config` que es enlace simbólico se edita en su destino. Un bloque marcado sin cerrar es un error: no se toca el archivo.
  - `ssh` expande `~` del `Include` con la base de datos de usuarios, no con `$HOME`: por eso `EnsureInclude` recibe la ruta como parámetro y la prueba con `ssh -G` usa una ruta absoluta. Con `~/.ssh/bwkeyssh/hosts.conf` real y `HOME` propio, `ssh -G` sí refleja el bloque (comprobado con el binario).
  - `host add --key` y el caso por defecto no usan Bitwarden: solo avisan si falta el `.pub` (`keys pub <llave>`). `--new-key` sí: crea el elemento antes de tocar el config, y si ya existe una llave con ese nombre la reutiliza, así que se puede repetir tras un fallo a medias. Las notas del elemento dicen «Generada el …».
  - `--agent`: sin `IdentityFile` ni `IdentitiesOnly`; el pipe `\\.\pipe\openssh-ssh-agent` solo se escribe en configs de Windows. Fuera de WSL/Windows el destino por defecto de `--agent` es el local (un `--target windows` explícito allí es error).
  - `host authorize` usa el config del sistema donde corre (el `ssh` que ejecuta lee ese). Envía el script por stdin (`ssh <alias> sh -s`), sin depender del shell remoto; compara por el cuerpo base64 de la llave (otro comentario cuenta como presente); `BatchMode=yes` sin terminal. Sin `--with` usa `keys.default_key`; si no tiene acceso, `ssh` pregunta la contraseña.
  - `connect` desactiva el análisis de opciones de cobra para que `-p`, `-L`, `-v`… lleguen a `ssh`; solo aplica las opciones globales largas (`--config`, `--no-input`…) que van primero. `-i` se busca hasta un `--`. Devuelve el código de `ssh` (`ui.SilentExit`, sin mensaje extra).
  - **Validación real (WSL + Windows, 2026-12-10):** `host add --new-key` y `--agent`, `host list`, `host rm`, `host authorize` contra un servidor real, `ssh <alias>` desde WSL y desde el OpenSSH de Windows (PowerShell), con los hosts previos del usuario intactos bajo el `Include`.
  - **No probado:** `connect` contra un servidor real tras la corrección de las 70 columnas, el host `--agent` conectando (con muchas llaves en el agente) ni JetBrains Gateway.
  - **Hallazgo (WSL real, 2026-12-10):** una llave creada con `host add --new-key` (`bw` aceptó el elemento y la app la muestra) no aparecía en `ssh-add -l`: el agente ofrecía solo las 26 llaves anteriores y `ssh` fallaba con `UNPROTECTED PRIVATE KEY FILE` sobre el `.pub`. La única diferencia con un elemento que sí carga (`SSH - id_ed25519`) era el ancho de línea del PEM: 64 (`encoding/pem`) frente a 70 (`ssh-keygen`). Afecta también a `keys import` desde F1, cuya validación no comprobó el agente. Corregido en `keys.Marshal`. El código público de `ssh-encoding` autodetecta el ancho, así que no sabemos en qué parte del agente falla; **Confirmado (2026-12-10):** con el binario corregido la llave nueva sale en `ssh-add -l`, `host authorize` la agrega y `ssh <alias> uptime` entra al servidor real con ella. Regla para las próximas validaciones: comprobar siempre `ssh-add -l`.
- **F3 — decisiones y evidencia:**
  - **Sockets de Bitwarden escritorio** (https://bitwarden.com/help/ssh-agent/, consultado 2026-12-10): Linux `~/.bitwarden-ssh-agent.sock`, snap `~/snap/bitwarden/current/.bitwarden-ssh-agent.sock`, flatpak `~/.var/app/com.bitwarden.desktop/data/.bitwarden-ssh-agent.sock`, macOS `.dmg` `~/.bitwarden-ssh-agent.sock`, App Store `~/Library/Containers/com.bitwarden.desktop/Data/.bitwarden-ssh-agent.sock`. La página no documenta el nombre del pipe de Windows ni una versión mínima de la app. Sin probar en un Linux o macOS de escritorio.
  - `agent.socket` distinto de `auto` es el único candidato. `Probe` limita cada intento a 15 s.
  - **Puente validado en WSL real (2026-12-10):** `bwkeyssh bridge --socket ~/.ssh/agent-prueba.sock` + `bwkeyssh.exe` en `%LOCALAPPDATA%\bwkeyssh\bin`: `ssh-add -l` lista las 26 llaves, `ssh` firma y entra a un servidor real, socket `srw-------`. Probado en primer plano; falta como servicio systemd (la interoperabilidad de WSL desde un servicio se comprueba con T3.4).
  - **`setup` (decisiones):** reemplazar la versión bash (servicio `bitwarden-ssh-agent.service`; bloques `bitwarden-cli`, `bitwarden-ssh-agent`, `ssh-helpers` en `~/.bashrc` y `bitwarden-ssh-agent-env` en `~/.profile`) fue aprobado por el usuario el 2026-12-10: pregunta (confirmación destructiva, `--yes` no la responde) o `--replace-legacy`; no borra la unidad ni el script viejos; no toca nada viejo hasta tener el ejecutable de Windows correcto. El ejecutable de Windows no va embebido: se toma de `--windows-exe` o de la carpeta del programa (`bwkeyssh.exe` o `bwkeyssh_windows_<arch>.exe`) y se verifica su versión y commit ejecutándolo (el repo es privado, así que `setup` no descarga). El servicio de Windows se revisa con `sc.exe qc ssh-agent`. Con bash, además de `.bashrc`, `SSH_AUTH_SOCK` va en `.profile`/`.bash_profile` para shells de login no interactivos.
  - **`setup` validado en WSL real (2026-12-10):** reemplazó la versión bash, instaló el servicio (activo, 26 llaves), `sshb` conectó a un servidor real y la segunda ejecución no cambió nada. Hallazgo: `loginctl enable-linger` se deniega aunque `Linger=yes`; ahora se consulta antes.
  - **`doctor` validado en WSL real (2026-12-10):** todo OK en el equipo sano; con el servicio detenido marcó puente y agente, con arreglo, y salió con 4. Tras `systemctl start` el socket tarda un instante en aparecer (`Type=simple`): normal.
  - **`uninstall`:** «los `.pub` generados» se resuelve con un registro (`generated-pubs.txt` en la carpeta de configuración) de los que la herramienta escribe; los anteriores a ese registro se conservan. No restaura la versión bash: explica cómo. Probado con el sistema simulado (los archivos del usuario quedan byte a byte como antes de `setup`); **Validado en WSL real (2026-12-10):** ciclo `uninstall` → `setup` completo; tras desinstalar no quedaron bloques, servicio, socket ni ejecutable de Windows, y `hosts.conf` se conservó; tras reinstalar, `doctor` todo OK y 26 llaves.
  - **`update` (decisiones, 2026-12-10):** el usuario decidió licencia MIT, releases firmados y repositorio público (el cambio de visibilidad, con historial limpio en un repositorio nuevo, queda al final y con confirmación). Firma Ed25519 propia sobre `"release <versión>\n" + checksums.txt` (sin cosign ni dependencias): el secreto `RELEASE_SIGNING_KEY` guarda la semilla y `internal/update/release.pub` la clave pública; `internal/tools/relsign` genera y firma (GoReleaser `signs`) (desde la migración a go-cli-kit, 2026-12-23, lo hace `go.letkode.cl/cli-kit/cmd/relsign` y esa carpeta ya no existe). La versión va firmada para que no se pueda republicar un release antiguo como nuevo. Con el repositorio privado, `update` acepta `BWKEYSSH_GITHUB_TOKEN`.
  - **`v0.3.0` publicada y firmada (2026-12-10).** Comprobado de punta a punta en Linux arm64 contra el release público, sin token: un binario 0.2.9 hizo `update` a 0.3.0 verificando la firma de producción. Pendiente de probar en un equipo real: la actualización en WSL con el ejecutable de Windows (llega con la siguiente versión).
- **F3 — no probado:** escritorios Linux y macOS (rutas del socket solo según la documentación), `setup` en Windows nativo (perfil de PowerShell), un host `--agent` conectando, JetBrains Gateway.
  - **Cambio de T3.4 aprobado por el usuario (2026-12-10):** además de decir cómo instalar lo que falta, `setup` lo ofrece e instala solo con consentimiento (respuesta o `--install-missing`; `--yes` no basta). `bw` se toma del último release `cli-v*` de `bitwarden/clients`, la variante `bw-bit-*` que sirve el enlace oficial de descarga, verificando el `digest` SHA-256 que publica GitHub (misma fuente que el archivo: protege contra descargas corruptas, no contra un release alterado). `linger` vía `sudo` (`-n` sin terminal). El servicio de Windows se deshabilita con un PowerShell elevado (aviso UAC), solo con terminal. systemd en `/etc/wsl.conf` sigue siendo manual. Probado `bw` contra el release real en un contenedor Linux arm64.
  - **Instalación desde el release público en un segundo equipo (WSL, 2026-12-10):** `setup` descargó y verificó el ejecutable de Windows, instaló el puente y vio 26 llaves; solo faltaba `bw`.
  - **Corrige la sección 9.3 (evidencia, 2026-12-10, Windows real):** `IdentityAgent \\.\pipe\openssh-ssh-agent` en el config hace que `ssh.exe` falle con `get_agent_identities: ssh_get_authentication_socket: No such file or directory` y `Permission denied (publickey)`; con `-o IdentityAgent=//./pipe/openssh-ssh-agent` la misma conexión entra, y sin el bloque también. Causa probable: OpenSSH interpreta `\\` como `\` al leer el config. Ahora se escribe con `/`. Pendiente: confirmar que JetBrains Gateway funciona con esa línea. Gateway con 26 llaves puede dar `Too many authentication failures` (`MaxAuthTries 6`) si no prueba primero la llave del `.pub` estándar.
  - **Gateway reproducido y resuelto en Windows real (2026-12-10), cambiando una cosa cada vez, con 26 llaves en el agente y `MaxAuthTries 6`:** solo `id_ed25519.pub` en `.ssh` → conecta; bloque en `config` o en el archivo incluido → no influye; **con `PubkeyAuthentication unbound` → `Too many authentication failures`**; sin ella → conecta, con la ruta con `\` o con `/`. Los hosts `--agent` ya no la llevan (corrige las secciones 9.3 y T2.2). `id_ed25519` estaba en la posición 10 del agente: Gateway la prueba antes por tener su `.pub` en la ruta estándar, como decía la lección 10.1.6. Sin explicar: en un segundo equipo siguió fallando tras quitar la línea; revisar allí.
  - **Cambio aprobado por el usuario (2026-12-11): `ssh.pubkey_unbound` pasa a `false`.** Evidencia en el segundo equipo (Gateway 2026.3, 26 llaves): el registro de Gateway muestra que sin `IdentityFile` recorre el agente en su orden y no prioriza `id_ed25519` (posición 10), a diferencia de lo que decía la lección 10.1.6; con `IdentityFile ~/.ssh/id_ed25519.pub` + `IdentitiesOnly yes` y sin `unbound` conecta a la primera; con la línea falla otra vez. Gateway sí acepta un `.pub` en `IdentityFile`, así que `--agent` queda para clientes antiguos. No se reprodujo el `agent refused operation` que motivaba la línea. Sin explicar: por qué en el primer equipo el modo `--agent` sí funciona.
  - **Gateway, explicación de la diferencia entre equipos (2026-12-11).** Corrige la lección 10.1.6. El equipo donde el modo agente funcionaba tenía en `.ssh` de Windows un archivo **privado** llamado `id_ed25519` (de otra llave, sin passphrase). Su registro mostraba `publickey from the SSH agent, comment: SSH - id_ed25519 (success)` como primer intento; al apartar el archivo, falló. Sin ese archivo, Gateway recorre el agente en su orden. Suposición no verificada: al existir el archivo con nombre estándar, toma el `.pub` de al lado para priorizar. Con `host add --key` (sin `unbound`) ambos equipos conectan sin ningún archivo privado. La llave del archivo no estaba en Bitwarden; se importó y se borró.
  - **Añadido a T3.5 (aprobado por el usuario, 2026-12-11):** `doctor` avisa de llaves privadas en las carpetas `.ssh`.
  - **`setup` y `doctor` en Windows nativo (2026-12-11):** probados `doctor`, `keys list` y `host list`. Hallazgo: con la política de PowerShell por defecto (`Restricted`) el perfil con `sshb` no se carga; `setup` lo detecta y ofrece `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned` con consentimiento; `AllSigned` solo se avisa.
- **F4 — evidencia del agente con varias cuentas (2026-12-11, app de Bitwarden en Windows, 3 cuentas iniciadas):** con la personal activa el agente ofrece sus 27 llaves; con una cuenta de prueba activa (2 llaves) solo ofrece esas 2, aunque la personal siga desbloqueada; con otra activa (1 llave) ofrece solo esa; con la personal bloqueada ofrece 0. **El agente sirve únicamente las llaves de la cuenta activa.** Una sesión SSH ya establecida no depende del agente: cambiar de cuenta no la corta, pero las conexiones nuevas (reconexión, otra pestaña, `scp`, Gateway) necesitan la llave en ese momento. Decisión del usuario: opción A (perfiles sobre el agente de la app); un agente propio queda como idea futura.
- **F4 — decisiones de implementación (2026-12-13):** el perfil activo sustituye a `[bitwarden]` y `keys.default_key` al cargar la configuración, así que los comandos existentes lo respetan sin cambios; variables y opciones siguen teniendo prioridad. `personal` conserva la carpeta de `bw`, la caché de sesión, `hosts.conf` y los `.pub` de siempre: quien no crea perfiles no ve ningún cambio. El segundo `Include` (`hosts.*.conf`) solo se escribe si hay perfiles. `profile rm` y `uninstall --profile` son la misma operación.
- **F4 — `bw` real 2026.11.2 (Linux arm64, sin cuenta, 2026-12-13):** `bw login --raw` escribe las preguntas en stderr y deja stdout vacío; `bw config server` funciona con `BW_NOINTERACTION` en una carpeta propia (`BITWARDENCLI_APPDATA_DIR`). El inicio de sesión completo se probó después en Windows (ver la prueba real más abajo).
- **F4 — sin probar:** JetBrains Gateway con el `Include` de `hosts.*.conf` o con un `IdentityFile` en `~/.ssh/bwkeyssh/<perfil>/`; `ControlMaster` contra un servidor real.
- **F4 — prueba real en Windows nativo (2026-12-14):** inicio de sesión de un perfil de prueba, `keys pub -a` (solo su llave), `host add` en `hosts.<perfil>.conf`, `connect` con la cuenta del perfil activa (entra) y con `personal` activa (aviso y `Permission denied`), y `profile rm --remove-hosts`. Con la app bloqueada, `ssh` responde `agent refused operation`. No se ejercitó importar ni crear una llave en el perfil.
  - `host authorize` no servía entre cuentas (`--with` solo miraba la carpeta del perfil) y sugería `ssh-copy-id` en Windows. Corregido.
  - Enviar un `.pub` al servidor con una tubería de PowerShell puede anteponer un BOM y `sshd` ignora esa línea: no sugerir nunca ese método.
- **`setup` en Windows nativo, equipo 2 (2026-12-13):** el usuario confirmó `setup`, `doctor` y `sshb` funcionando con la v0.3.5.
