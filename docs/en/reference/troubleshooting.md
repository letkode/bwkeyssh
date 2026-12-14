[Index](../README.md) · [Reference](README.md) · [Español](../../es/reference/troubleshooting.md)

# Troubleshooting

Symptoms, causes and fixes. Start with [`doctor`](../maintenance/doctor.md).

| Symptom | Cause | Fix |
|---|---|---|
| `Permission denied (publickey)` | Key not authorized, wrong user, or another account is active. | [`host authorize`](../hosts/authorize.md); activate the right account. |
| `Too many authentication failures` | The client offers every key. | [`host add --key`](../hosts/add.md) or [`connect`](../hosts/connect.md). |
| `agent refused operation` | The app is locked or you did not approve the key use (the window may be behind). | Unlock and approve. If it persists: `ssh.pubkey_unbound = true` and run `host add` again. |
| `Load key "...pub": invalid format` | Shows up next to another failure, when the agent did not sign. | Fix the previous error. |
| `No provider available` (JetBrains) | The client cannot read a `.pub`. | `host add --agent`. |
| `ETIMEDOUT` running `bw` by hand | Node's short timeout. | `bwkeyssh` already avoids it; by hand use `NODE_OPTIONS="--dns-result-order=ipv4first --no-network-family-autoselection"`. |
| `unknown configuration key` after going back to an older version | Versions before 0.4.0 do not know profiles. | Update, or remove the profiles first. |
