[English](README.md)

# bwkeyssh

Llaves SSH en Bitwarden, sin llaves privadas en el disco.

`bwkeyssh` prepara el equipo para que **Bitwarden** guarde tus llaves SSH y su app de escritorio firme las conexiones como agente. Funciona en Windows, WSL, Linux y macOS. No reemplaza a Bitwarden: migra llaves a la bóveda, genera los `.pub`, administra la configuración SSH y conecta WSL con el agente de Windows.

> **Estado:** probado en WSL y Windows; falta probarlo en escritorios Linux y macOS. El programa habla inglés y español ([elegir el idioma](docs/es/getting-started/config.md#idioma)). El avance está en [`PLAN.md`](PLAN.md) y los cambios en [`CHANGELOG.md`](CHANGELOG.md).

## Requisitos

Bitwarden escritorio 2025.1.2 o posterior con el agente SSH activado, el CLI `bw` y `ssh`. Nada más.

## Inicio rápido

Instala el programa ([instrucciones por sistema](docs/es/getting-started/install.md)) y:

```bash
bwkeyssh setup                                  # prepara el equipo
bwkeyssh keys import ~/.ssh --dry-run           # qué llaves se importarían
bwkeyssh keys pub -a                            # escribe los .pub
bwkeyssh host add web web.example.com deploy    # crea el host
bwkeyssh host authorize web                     # autoriza la llave en el servidor
ssh web
```

## Documentación

La [guía completa](docs/es/README.md) tiene una página por función:

| Tema | Contenido |
|---|---|
| [Primeros pasos](docs/es/getting-started/README.md) | Instalar, `setup`, configuración. |
| [Llaves](docs/es/keys/README.md) | Listar, `.pub`, importar, exportar. |
| [Hosts](docs/es/hosts/README.md) | Agregar, autorizar, quitar, conectar. |
| [Perfiles](docs/es/profiles/README.md) | Varias cuentas de Bitwarden. |
| [Mantenimiento](docs/es/maintenance/README.md) | Diagnóstico, actualizar, desinstalar. |
| [Referencia](docs/es/reference/README.md) | Opciones, variables, códigos de salida, problemas. |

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

La CI (`.github/workflows/ci.yml`) compila, prueba y pasa lint y govulncheck en Ubuntu y Windows. Un tag `vX.Y.Z` dispara `release.yml`, que publica los binarios con GoReleaser. Antes de crear el tag, pasa la sección `[Unreleased]` de `CHANGELOG.md` a la nueva versión.

Las reglas del proyecto (nada de llaves privadas en disco, mensajes en inglés y español, etc.) están en [`CLAUDE.md`](CLAUDE.md) y la sección 3 de [`PLAN.md`](PLAN.md).


## Licencia

[MIT](LICENSE) © 2026 Letkode. Proyecto independiente, sin relación con Bitwarden, Inc.
