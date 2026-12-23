[Index](../README.md) · [Profiles (several accounts)](README.md) · [Español](../../es/profiles/rm.md)

# profile rm: remove a profile

Deletes from this machine what belongs to that profile.

```bash
bwkeyssh profile rm <name> [--remove-hosts]
```

Removes its hosts, the `.pub` files it wrote, its session, its `bw` login and its block in the configuration. Other profiles and **your Bitwarden account are untouched**. It asks for confirmation; without a terminal use `--remove-hosts`.

```text
$ bwkeyssh profile rm company-a --remove-hosts
OK     profile company-a removed from /home/ana/.config/bwkeyssh/config.toml
OK     the account in Bitwarden was not touched
```

`bwkeyssh --profile <name> uninstall` does the same.
