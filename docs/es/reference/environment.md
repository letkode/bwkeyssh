[Índice](../README.md) · [Referencia](README.md) · [English](../../en/reference/environment.md)

# Variables de entorno

Cada clave de la configuración tiene su variable: `BWKEYSSH_<SECCIÓN>_<CLAVE>`.

| Variable | Clave |
|---|---|
| `BWKEYSSH_BITWARDEN_SERVER` | `bitwarden.server` |
| `BWKEYSSH_BITWARDEN_ITEM_PREFIX` | `bitwarden.item_prefix` |
| `BWKEYSSH_BITWARDEN_SCOPE` | `bitwarden.scope` |
| `BWKEYSSH_BITWARDEN_ORGANIZATION` | `bitwarden.organization` |
| `BWKEYSSH_BITWARDEN_COLLECTION` | `bitwarden.collection` |
| `BWKEYSSH_KEYS_DEFAULT_KEY` | `keys.default_key` |
| `BWKEYSSH_KEYS_PUB_DIRS` | `keys.pub_dirs` (separadas por comas) |
| `BWKEYSSH_KEYS_IMPORT_DIR` | `keys.import_dir` |
| `BWKEYSSH_EXPORT_FORMAT` | `export.format` |
| `BWKEYSSH_EXPORT_PPK_VERSION` | `export.ppk_version` |
| `BWKEYSSH_SESSION_CACHE` | `session.cache` |
| `BWKEYSSH_SSH_PUBKEY_UNBOUND` | `ssh.pubkey_unbound` |
| `BWKEYSSH_AGENT_SOCKET` | `agent.socket` |
| `BWKEYSSH_UI_LANGUAGE` | `ui.language` (`en` o `es`) |

Además: `BWKEYSSH_LANG` (`en` o `es`: el idioma, por encima de `ui.language`; ver [idioma](../getting-started/config.md#idioma)), `BWKEYSSH_CONFIG` (ruta del archivo), `BWKEYSSH_PROFILE` (perfil) y `BWKEYSSH_NO_SESSION_CACHE=1`.

```bash
BWKEYSSH_EXPORT_FORMAT=pem bwkeyssh config show
```

Sin terminal no se puede pedir la contraseña maestra: usa `bw unlock` y exporta `BW_SESSION`.
