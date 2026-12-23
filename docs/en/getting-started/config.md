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
bwkeyssh config set ui.language es    # the language of every text (en | es)
```

```text
$ bwkeyssh config show
File: /home/ana/.config/bwkeyssh/config.toml
Profile: personal

bitwarden.server        = ""            default
bitwarden.scope         = "personal"    default
keys.default_key        = "web-server"  file /home/ana/.config/bwkeyssh/config.toml
...
ui.language             = "en"          file /home/ana/.config/bwkeyssh/config.toml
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

[ui]
language = ""               # en | es; empty follows the system
```

An unknown key or a value that is not allowed is an error naming the line or the key.

## Language

`bwkeyssh` speaks English and Spanish: help, messages, questions and results. The language is chosen in this order, and the first one that exists wins:

1. the `BWKEYSSH_LANG` variable (`en` or `es`);
2. the `BWKEYSSH_UI_LANGUAGE` variable (the variable of `ui.language`);
3. `ui.language` in the configuration file;
4. the language of the system;
5. English.

```bash
bwkeyssh config set ui.language es    # saves it in the file (keeps comments, leaves a .bak-<date> backup)
BWKEYSSH_LANG=en bwkeyssh host list   # just this once
```

[`setup`](setup.md) asks for it the first time when there is a terminal. With `--config <path>` the language is read from, and saved in, that file. `config set` only changes `ui.language` for now. Commands, options, configuration keys, exit codes and JSON are not translated; neither are the messages of `bw`, `ssh` or the system.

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
