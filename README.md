[Español](README.es.md)

# bwkeyssh

SSH keys in Bitwarden, with no private keys on disk.

`bwkeyssh` sets up your machine so **Bitwarden** stores your SSH keys and its desktop app signs connections as the SSH agent. It works on Windows, WSL, Linux and macOS. It does not replace Bitwarden: it migrates keys into the vault, writes `.pub` files, manages the SSH config and connects WSL to the Windows agent.

> **Status:** tested on WSL and Windows; not yet on Linux or macOS desktops. The program speaks English and Spanish ([choose the language](docs/en/getting-started/config.md#language)). Progress is in [`PLAN.md`](PLAN.md) and changes in [`CHANGELOG.md`](CHANGELOG.md) (both in Spanish).

## Requirements

Bitwarden desktop 2025.1.2 or later with the SSH agent enabled, the `bw` CLI and `ssh`. Nothing else.

## Quick start

Install the program ([instructions per system](docs/en/getting-started/install.md)), then:

```bash
bwkeyssh setup                                  # prepare the machine
bwkeyssh keys import ~/.ssh --dry-run           # which keys would be imported
bwkeyssh keys pub -a                            # write the .pub files
bwkeyssh host add web web.example.com deploy    # create the host
bwkeyssh host authorize web                     # authorize the key on the server
ssh web
```

## Documentation

The [full guide](docs/en/README.md) has one page per feature:

| Topic | Contents |
|---|---|
| [Getting started](docs/en/getting-started/README.md) | Install, `setup`, configuration. |
| [Keys](docs/en/keys/README.md) | List, `.pub`, import, export. |
| [Hosts](docs/en/hosts/README.md) | Add, authorize, remove, connect. |
| [Profiles](docs/en/profiles/README.md) | Several Bitwarden accounts. |
| [Maintenance](docs/en/maintenance/README.md) | Diagnose, update, uninstall. |
| [Reference](docs/en/reference/README.md) | Options, variables, exit codes, troubleshooting. |

## Development

The development environment runs in Docker (Go, golangci-lint, govulncheck, `ssh-keygen` and `puttygen`); Go does not need to be installed.

```bash
DEV_UID=$(id -u) DEV_GID=$(id -g) docker compose build   # once
make docker T="build test lint vuln"                     # build, test, lint, vulnerabilities
docker compose run --rm dev                              # shell in the container
```

CI builds, tests, lints and runs govulncheck on Ubuntu and Windows. A `vX.Y.Z` tag publishes the binaries with GoReleaser; move `[Unreleased]` in `CHANGELOG.md` to the new version first. Project rules are in [`CLAUDE.md`](CLAUDE.md) and section 3 of [`PLAN.md`](PLAN.md).

## License

[MIT](LICENSE) © 2026 Letkode. Independent project, not affiliated with Bitwarden, Inc.
