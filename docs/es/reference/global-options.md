[Índice](../README.md) · [Referencia](README.md) · [English](../../en/reference/global-options.md)

# Opciones globales

Funcionan en todos los comandos.

| Opción | Efecto |
|---|---|
| `--config <ruta>` | Usa otro archivo de configuración. |
| `--profile <nombre>` | Cuenta de Bitwarden a usar. |
| `--no-input` | Nunca pregunta; si falta un dato, falla diciendo qué opción lo da. |
| `--json` | Salida en JSON, donde se admite. |
| `-v`, `--verbose` | Más detalle. |
| `-y`, `--yes` | Asume "sí" en confirmaciones no destructivas. |
| `-h`, `--help` | Ayuda del comando, con ejemplos. |

```bash
bwkeyssh --no-input --json keys list
bwkeyssh host add --help
```
