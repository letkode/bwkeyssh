[Index](../README.md) · [Maintenance](README.md) · [Español](../../es/maintenance/doctor.md)

# doctor: diagnose

Checks the installation **without changing anything** and says how to fix each problem.

```bash
bwkeyssh doctor [--json]
```

Checks `bw` and its session, the agent and its keys, the bridge (WSL), the shell profile, the `Include`, the `.pub` files, the profiles and whether there are **private keys on disk**.

```text
$ bwkeyssh doctor
ERROR  no agent answers (Error connecting to agent)
       Cause: Bitwarden is closed or has the SSH agent turned off
       Fix:   open Bitwarden and turn on the SSH agent; bwkeyssh setup
WARN   the shell profile is not set up
       Cause: without NODE_OPTIONS, bw may fail on WSL with ETIMEDOUT or Syncing failed
       Fix:   bwkeyssh setup
OK     the .pub of the default key is in /home/ana/.ssh
```

Exits with `4` when there is no agent and `1` on other errors. See also [troubleshooting](../reference/troubleshooting.md).
