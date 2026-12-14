[Index](../README.md) · [Reference](README.md) · [Español](../../es/reference/exit-codes.md)

# Exit codes

For using `bwkeyssh` in scripts.

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | General error |
| 2 | Wrong usage, or missing data without a terminal |
| 3 | Bitwarden locked or logged out |
| 4 | SSH agent unavailable |

```bash
bwkeyssh doctor >/dev/null || echo "check: code $?"
```

`connect` returns `ssh`'s code.
