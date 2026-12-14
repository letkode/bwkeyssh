[Index](../README.md) · [Getting started](README.md) · [Español](../../es/getting-started/config.md)

# config: configuration

Where the file is, which keys it has and where each value comes from.

`bwkeyssh` works without a file: create it only to change something.

| System | Path |
|---|---|
| Linux, WSL, macOS | `~/.config/bwkeyssh/config.toml` (or `$XDG_CONFIG_HOME/bwkeyssh/`) |
| Windows | `%APPDATA%\bwkeyssh\config.toml` |

Another path: `--config <path>` or `BWKEYSSH_CONFIG`.

## Commands

```bash
bwkeyssh config path          # path in use
bwkeyssh config show          # each value and its origin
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

## Every key (default values)

```toml
[bitwarden]
server       = ""           # empty = bitwarden.com
item_prefix  = "SSH - "     # prefix of the SSH items in the vault
scope        = "personal"   # personal | org | all
organization = ""           # only with scope org or all
collection   = ""

[keys]
default_key = "id_ed25519"  # key used by connect and host add
pub_dirs    = ["auto"]      # auto = ~/.ssh (+ Windows .ssh from WSL)
import_dir  = ""            # default folder of keys import

[export]
format      = "openssh"     # openssh | pem | ppk
ppk_version = 3             # 2 | 3

[session]
cache = true                # keeps the bw session in temporary memory

[ssh]
pubkey_unbound = false      # true breaks JetBrains Gateway

[agent]
socket = "auto"
```

An unknown key or a value that is not allowed is an error naming the line or the key.

## Precedence

Command line options > environment variables > file > defaults. See [environment variables](../reference/environment.md) and [profiles](../profiles/README.md).

## Organization keys

Only personal keys are used by default. To use the keys of a collection:

```toml
[bitwarden]
scope        = "org"        # "all" = personal and organization
organization = "My Company"
collection   = "Servers"
```

## The Bitwarden session

Commands that read the vault unlock it with `bw`: the master password is asked only when there is no valid session, which is kept in your user's temporary memory (`$XDG_RUNTIME_DIR/bwkeyssh/session` on Linux/WSL, `$TMPDIR` on macOS, `%LOCALAPPDATA%\Temp\bwkeyssh\session` on Windows), never in a shell profile. Disable it with `session.cache = false`; [`lock`](../maintenance/lock.md) deletes it. `bw` runs with `NODE_OPTIONS` to avoid Node's `ETIMEDOUT`, unless you already set it, and network operations are retried.

An organization key needs a collection. The file accepts CRLF line endings and BOM.
