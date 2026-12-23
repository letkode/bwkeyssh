[Index](../README.md) · [Profiles (several accounts)](README.md) · [Español](../../es/profiles/use.md)

# profile use: change the default profile

Saves which profile commands use when you name none.

```bash
bwkeyssh profile use <name>
```

```text
$ bwkeyssh profile use company-a
Default profile: company-a. Remember to activate its account in the Bitwarden app to connect.
```

For a single command use `--profile <name>` or `BWKEYSSH_PROFILE`, which take priority. Changing the profile does **not** change the app's active account.
