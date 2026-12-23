[Index](../README.md) · [Hosts](README.md) · [Español](../../es/hosts/connect.md)

# connect: connect

Runs `ssh` offering a single agent key.

```bash
bwkeyssh connect [-i <key>] <destination> [ssh options...]
```

Avoids `Too many authentication failures` when the agent holds many keys. Without `-i` it uses the host's key, or the default one. Everything else goes to `ssh` untouched, and the exit code is `ssh`'s.

## Examples

```bash
bwkeyssh connect web
bwkeyssh connect deploy@server.example.com
bwkeyssh connect -i web-server ubuntu@prod.example.com -p 2222
bwkeyssh connect web -L 8080:localhost:80
```

`setup` defines the `sshb` shortcut: `sshb web`.

## With several accounts

The agent only offers the keys of the app's **active account**. If it is not the host's:

```text
WARNING: the agent does not offer the key work. It belongs to the profile company-a: activate and unlock that account
         in the Bitwarden app (the app only serves the keys of the active account).
```

Sessions already open are not cut when you switch accounts.
