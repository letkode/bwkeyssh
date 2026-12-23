[Index](../README.md) · [Profiles (several accounts)](README.md) · [Español](../../es/profiles/add.md)

# profile add: create a profile

Adds another Bitwarden account and logs into it.

```bash
bwkeyssh profile add [name] [options]
```

Names allow `a-z`, `0-9` and `-`. In a terminal it asks for the server, logs in (with two-step login if you have it) and lets you pick organization and collection from a list; both are optional.

## Options

| Option | Effect |
|---|---|
| `--server <url>` | Self-hosted server (empty = bitwarden.com). |
| `--org`, `--collection` | Where its keys live. |
| `--scope` | `personal`, `org` or `all` (`all` with an organization). |
| `--default-key` | Default key of the profile. |
| `--no-login` | Do not log in now. |

## Examples

```bash
bwkeyssh profile add company-a
```

Without questions:

```text
$ bwkeyssh profile add company-a --server https://vault.company-a.example --no-login
PROFILE      company-a created in /home/ana/.config/bwkeyssh/config.toml
Login is still needed: bwkeyssh profile login company-a
Use it with: bwkeyssh --profile company-a keys list
```

The file gets a block like this:

```toml
[profiles.company-a]
server       = "https://vault.company-a.example"
scope        = "org"
organization = "Company A"
collection   = "Servers"
default_key  = "company-a"     # if missing, keys.default_key is used
```

## What a profile shares

It inherits nothing from `[bitwarden]`: whatever you omit takes the default (except `default_key`, which falls back to `keys.default_key`). It has its own `bw` login, in `profiles/<name>/bw` next to the configuration; `personal` keeps using the usual one. Without a terminal, create it with options and log in later with [`profile login`](login.md).
