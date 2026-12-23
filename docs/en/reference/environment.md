[Index](../README.md) · [Reference](README.md) · [Español](../../es/reference/environment.md)

# Environment variables

Every configuration key has its variable: `BWKEYSSH_<SECTION>_<KEY>`.

| Variable | Key |
|---|---|
| `BWKEYSSH_BITWARDEN_SERVER` | `bitwarden.server` |
| `BWKEYSSH_BITWARDEN_ITEM_PREFIX` | `bitwarden.item_prefix` |
| `BWKEYSSH_BITWARDEN_SCOPE` | `bitwarden.scope` |
| `BWKEYSSH_BITWARDEN_ORGANIZATION` | `bitwarden.organization` |
| `BWKEYSSH_BITWARDEN_COLLECTION` | `bitwarden.collection` |
| `BWKEYSSH_KEYS_DEFAULT_KEY` | `keys.default_key` |
| `BWKEYSSH_KEYS_PUB_DIRS` | `keys.pub_dirs` (comma separated) |
| `BWKEYSSH_KEYS_IMPORT_DIR` | `keys.import_dir` |
| `BWKEYSSH_EXPORT_FORMAT` | `export.format` |
| `BWKEYSSH_EXPORT_PPK_VERSION` | `export.ppk_version` |
| `BWKEYSSH_SESSION_CACHE` | `session.cache` |
| `BWKEYSSH_SSH_PUBKEY_UNBOUND` | `ssh.pubkey_unbound` |
| `BWKEYSSH_AGENT_SOCKET` | `agent.socket` |
| `BWKEYSSH_UI_LANGUAGE` | `ui.language` (`en` or `es`) |

Also: `BWKEYSSH_LANG` (`en` or `es`: the language, above `ui.language`; see [language](../getting-started/config.md#language)), `BWKEYSSH_CONFIG` (file path), `BWKEYSSH_PROFILE` (profile) and `BWKEYSSH_NO_SESSION_CACHE=1`.

```bash
BWKEYSSH_EXPORT_FORMAT=pem bwkeyssh config show
```

Without a terminal the master password cannot be asked: use `bw unlock` and export `BW_SESSION`.
