[Index](../README.md) · [Profiles (several accounts)](README.md) · [Español](../../es/profiles/show.md)

# profile show: see a profile

Shows its settings, where it keeps its data and the session status.

```bash
bwkeyssh profile show <name>
```

```text
$ bwkeyssh profile show company-a
Profile       company-a
Server        https://vault.company-a.example
Scope         personal
Organization  -
Collection    -
Prefix        "SSH - "
Default key   web-server
bw data       /home/ana/.config/bwkeyssh/profiles/company-a/bw
bw session    locked
```
