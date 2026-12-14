[Index](../README.md) · [Hosts](README.md) · [Español](../../es/hosts/authorize.md)

# host authorize: authorize the key on the server

Adds the host's public key to the server's `~/.ssh/authorized_keys`, like `ssh-copy-id`.

```bash
bwkeyssh host authorize <alias> [--with <key>]
```

It logs in with a key that already has access (`--with`, by default the default key); if none, `ssh` asks for the password. It creates the folder, sets the right permissions and never duplicates the line. It needs the host's `.pub` ([`keys pub`](../keys/pub.md)).

## Examples

```bash
bwkeyssh host authorize prod
bwkeyssh host authorize prod --with id_ed25519
```

## With several accounts

The key that already opens the server often belongs to another account. `--with` looks for it in every profile. **Activate in the app the account holding that key** (not the host's):

```bash
# personal account active, authorizing the key of a company-a host
bwkeyssh host authorize work --with id_ed25519
```

## If it fails

It prints how to do it by hand. On Windows: show the key with `Get-Content` and paste it at the end of `authorized_keys`. **Do not send it through a PowerShell pipe:** it may add an invisible mark and the server ignores the line.
