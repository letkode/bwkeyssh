# Changelog

Todos los cambios relevantes de este proyecto se documentan en este archivo.

El formato sigue [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/) y el proyecto usa [Versionado Semántico](https://semver.org/lang/es/).

## [Unreleased]

### Agregado

- `README.md` con instalación, configuración (archivo, variables de entorno, precedencia, llaves de organización) y desarrollo.
- Este `CHANGELOG.md`.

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

[Unreleased]: https://github.com/letkode/bwkeyssh/compare/v0.0.1...HEAD
[0.0.1]: https://github.com/letkode/bwkeyssh/releases/tag/v0.0.1
