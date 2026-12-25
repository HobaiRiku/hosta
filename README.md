# Hosta

Hosta is a fast, interactive SSH host launcher built on top of OpenSSH.

It discovers hosts from your existing SSH config, provides fuzzy search and shell completion, and delegates every connection to the system `ssh` client.

![Hosta launcher searching for "prod", with one host selected and its details expanded](docs/images/launcher.png)

## Features

- Fuzzy search across aliases, names, groups, addresses, and descriptions
- Reads your existing SSH config, including `Include` files
- Optional display names, groups, and descriptions stored as SSH config comments
- Shell completion for Bash, Zsh, Fish, and PowerShell
- Runs on Linux, macOS, and Windows (x64 and ARM64)

## Install

Hosta requires the OpenSSH client (`ssh`) on your `PATH`.

### macOS (Homebrew)

```bash
brew install HobaiRiku/tap/hosta
```

### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/HobaiRiku/hosta/main/install.ps1 | iex
```

This installs the latest release to `%LOCALAPPDATA%\Programs\hosta` and adds it to your user `PATH`; no administrator rights are needed. Run it again to upgrade, after closing any running Hosta sessions. See [install.ps1](install.ps1) for what it does.

### Linux and manual downloads

Download the archive for your OS and architecture from the [latest release](https://github.com/HobaiRiku/hosta/releases/latest), extract it, and put `hosta` on your `PATH`. For example, on Linux:

```bash
tar -xzf hosta_*_linux_*.tar.gz hosta
sudo install -m 755 hosta /usr/local/bin/hosta
```

### From source

With Go 1.25 or later, and `$(go env GOPATH)/bin` on your `PATH`:

```bash
go install github.com/HobaiRiku/hosta/cmd/hosta@latest
```

## Usage

```bash
hosta                  # Open the interactive launcher
hosta connect <host>   # Connect directly (alias: c)
hosta list             # List discovered hosts (alias: ls; --json for JSON)
hosta show <host>      # Show metadata and the config resolved by OpenSSH
hosta doctor           # Check the OpenSSH client and SSH config
hosta config           # Print the SSH config path in use
hosta version          # Print build information
```

Hosta reads `~/.ssh/config` by default. Use `--config <path>` with any command to read another file.

### Launcher keys

Type to search. The other keys are:

| Key | Action |
| --- | --- |
| `↑` / `↓` or `Ctrl+P` / `Ctrl+N` | Move the selection |
| `Enter` | Connect to the selected host |
| `Tab` | Show or hide the description and config location |
| `Ctrl+]` | Filter by group: type a name, then press `Enter` to return to the hosts |
| `Ctrl+Y` | Copy the resolved `ssh -p <port> <user>@<host>` command |
| `Esc` | Clear the current input; if it is empty, leave the group filter or quit |
| `Ctrl+C` | Quit |

### Names, groups, and descriptions

Add `# @hosta.*` comments inside a `Host` block. OpenSSH ignores them:

```sshconfig
Host prod-api
    # @hosta.display-name Orders API
    # @hosta.group Production
    # @hosta.description Order service
    HostName 192.0.2.20
    User deploy
```

Wildcard patterns such as `Host *` still apply when connecting but are not listed.

### Shell completion

```bash
hosta completion zsh   # or bash, fish, powershell (after v0.0.3)
```

This writes `~/.hosta_completion_zsh` and loads it from `~/.zshrc`; running it again updates both. Add `--stdout` to print the script instead.

For PowerShell, this updates the profiles of both Windows PowerShell 5.1 and PowerShell 7 if they are installed. If the execution policy blocks profiles, as it does by default in Windows PowerShell on Windows desktops, Hosta skips that shell and prints the command that allows them.

PowerShell installation does not work in v0.0.3 or earlier (check with `hosta version`). With those versions, add this line to your `$PROFILE` instead:

```powershell
hosta completion powershell --stdout | Out-String | Invoke-Expression
```

## Development

```bash
git clone https://github.com/HobaiRiku/hosta.git
cd hosta
make run     # Run from source
make check   # Check formatting, vet, test, and build to build/bin/hosta
```

The screenshot is generated from fictional hosts by [docs/demo/render.sh](docs/demo/render.sh), which needs Docker.

## License

[MIT](LICENSE)
