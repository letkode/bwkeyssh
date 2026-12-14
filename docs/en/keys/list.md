[Index](../README.md) · [Keys](README.md) · [Español](../../es/keys/list.md)

# keys list: list keys

Shows the SSH keys stored in Bitwarden.

```bash
bwkeyssh keys list [--scope personal|org|all] [--json]
```

Syncs first; if it cannot, it warns and uses local data. Asks for the master password when there is no valid session.

## Options

| Option | Effect |
|---|---|
| `--scope` | Which keys to show (default `bitwarden.scope`). |
| `--json` | JSON output. |

## Examples

```text
$ bwkeyssh keys list
NOMBRE      TIPO     HUELLA                                              ALCANCE
id_ed25519  ed25519  SHA256:50Tnnkp/mx6KRyedobGQ6c6Wcohj9+iNfxxVvVo2DO0  personal
web-server  rsa      SHA256:3GtCwE44+rceJzahsfa11luehib5Iu/2MWEORGGZKaA  personal
```

```bash
bwkeyssh keys list --scope all --json
bwkeyssh --profile company-a keys list      # another account's keys
```

Next: [write their `.pub` files](pub.md).
