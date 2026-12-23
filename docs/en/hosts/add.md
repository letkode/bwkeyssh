[Index](../README.md) · [Hosts](README.md) · [Español](../../es/hosts/add.md)

# host add: add a host

Creates or updates a `Host` block so you can connect with `ssh <alias>`.

```bash
bwkeyssh host add [alias] [host] [user] [port] [options]
```

Anything missing is asked for. It writes to `~/.ssh/bwkeyssh/hosts.conf`; your `~/.ssh/config` only gains a marked `Include` block, with a backup.

## Choosing the key

| Option | Result |
|---|---|
| `--key <name>` | Use that key. |
| (nothing) | The default key; warns that it opens everything that accepts it. |
| `--new-key` | Create an Ed25519 key in Bitwarden named after the alias. |
| `--agent` | No `IdentityFile`, only for clients that cannot take a `.pub`. |

Other options: `--target windows|local|both` (WSL), `--multiplex` (reuse the open connection; not on Windows), `--org` and `--collection` (for the new key).

## Examples

```bash
bwkeyssh keys pub web-server
bwkeyssh host add web web.example.com deploy 2222 --key web-server
```

```text
INCLUDE      /home/ana/.ssh/config
ADDED        /home/ana/.ssh/bwkeyssh/hosts.conf (web, local)

Next step: authorize the key on the server, with a key that already has access:
  bwkeyssh host authorize web
or, by hand:
  ssh-copy-id -i ~/.ssh/web-server.pub -p 2222 deploy@web.example.com
```

With a new key just for that server (recommended for production):

```text
$ bwkeyssh host add prod prod.example.com ubuntu --new-key
CREATED      key prod in Bitwarden (SHA256:pYshBN4X7LwUM1e9grIokCFNzQh79ExejgOf55sO7s0)
WRITTEN      /home/ana/.ssh/prod.pub
ADDED        /home/ana/.ssh/bwkeyssh/hosts.conf (prod, local)
```

Next: [authorize the key on the server](authorize.md).

## Details

- **WSL:** `--target both` is the usual choice with a key (writes to WSL and Windows); with `--agent`, `windows`.
- **`--multiplex`:** new connections reuse the open one, without authenticating again, until 10 minutes after the last one closes.
- **Without a terminal:** alias and host are required.
- **`agent refused operation`:** try `ssh.pubkey_unbound = true` and run the command again (it breaks JetBrains Gateway).
- Running it again with the same data changes nothing.
