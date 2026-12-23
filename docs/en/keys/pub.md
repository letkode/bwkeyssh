[Index](../README.md) · [Keys](README.md) · [Español](../../es/keys/pub.md)

# keys pub: write .pub files

Writes the **public** key to a file, so `ssh` knows which agent key to use.

```bash
bwkeyssh keys pub [names...] [-a] [-d <folder>]
```

Names are case insensitive and `.pub` is optional. An identical file is not rewritten; a different one is backed up as `.bak-<date>`.

## Options

| Option | Effect |
|---|---|
| `-a`, `--all` | Every key. |
| `-d`, `--dir` | Destination folder (repeatable). Default `keys.pub_dirs`. |

## Examples

```text
$ bwkeyssh keys pub -a
WRITTEN      /home/ana/.ssh/id_ed25519.pub
WRITTEN      /home/ana/.ssh/web-server.pub
```

```bash
bwkeyssh keys pub web-server
bwkeyssh keys pub -a -d ./pubs
```

On WSL they are also written to the Windows `.ssh`. Those of a [profile](../profiles/README.md) go to `~/.ssh/bwkeyssh/<profile>/`.
