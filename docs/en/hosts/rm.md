[Index](../README.md) · [Hosts](README.md) · [Español](../../es/hosts/rm.md)

# host rm: remove a host

Deletes the block of an alias.

```bash
bwkeyssh host rm <alias> [--target windows|local|both]
```

```text
$ bwkeyssh host rm prod
REMOVED      /home/ana/.ssh/bwkeyssh/hosts.conf (prod, local)
The key prod was not touched: it stays in Bitwarden and its .pub in ~/.ssh.
```

It leaves a backup and touches nothing else. It finds the host in any profile. Removing the line from the server's `authorized_keys` is up to you.
