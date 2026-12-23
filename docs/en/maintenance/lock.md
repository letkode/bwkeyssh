[Index](../README.md) · [Maintenance](README.md) · [Español](../../es/maintenance/lock.md)

# lock: lock

Locks Bitwarden in `bw` and deletes the saved session.

```bash
bwkeyssh lock
```

```text
$ bwkeyssh lock
Bitwarden locked and session deleted.
```

Locks every profile (with `--profile`, only that one). The master password is asked next time. It does not lock the desktop app.
