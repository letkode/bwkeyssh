[Index](../README.md) · [Getting started](README.md) · [Español](../../es/getting-started/setup.md)

# setup: prepare the machine

Gets the machine ready to use Bitwarden's SSH agent.

```bash
bwkeyssh setup [--install-missing] [--replace-legacy] [--windows-exe <path>]
```

## What it does

1. Checks `bw` and offers to install it if missing.
2. On Windows and WSL requires the Windows `ssh-agent` service to be disabled; otherwise it prints the command.
3. On WSL installs `bwkeyssh.exe` on Windows and the **bridge** as a user service.
4. Adds a marked block to your shell profile (`SSH_AUTH_SOCK`, `NODE_OPTIONS` and the `sshb` function).
5. Ensures the `Include` in the SSH config and counts the keys the agent offers.

The first time, with a terminal, it asks which language to use (English or Spanish) and saves it as `ui.language`, unless `BWKEYSSH_LANG` or a saved language already says it. See [language](config.md#language).

Anything missing is offered and only done if you say yes (without a terminal, only with `--install-missing`). Safe to repeat: it only changes what is missing and leaves a `.bak-<date>` backup. You run `bw login` yourself.

## Options

| Option | Effect |
|---|---|
| `--install-missing` | Install or enable what is missing without asking. |
| `--replace-legacy` | Replace the previous shell script version without asking. |
| `--windows-exe <path>` | WSL: Windows executable to install. |

## Examples

```bash
bwkeyssh setup
bwkeyssh setup --windows-exe ~/bwkeyssh_windows_amd64.exe
```

## The WSL bridge (`bridge`)

Bitwarden's agent lives on Windows. The bridge listens on `~/.ssh/agent.sock` and carries each connection over. The service installed by `setup` starts it; you do not need to run it. To debug:

```bash
bwkeyssh bridge                              # stop with Ctrl+C
SSH_AUTH_SOCK=~/.ssh/agent.sock ssh-add -l   # in another terminal
```

## Common problems

- **`sshb` does not exist in PowerShell:** the execution policy is `Restricted`; `setup` offers to set `RemoteSigned` for your user.
- **Something fails later:** run [`doctor`](../maintenance/doctor.md).

## If you used the shell script version

If it finds the `bitwarden-ssh-agent` service and its blocks, it asks before disabling and removing them. Its files are not deleted: to go back, restore the backups and run `systemctl --user enable --now bitwarden-ssh-agent`. On WSL without systemd the bridge is started from the shell profile.
