# tmux-sessionizer

A lightweight tmux session switcher written in Go. Browse your project directories with [fzf](https://github.com/junegunn/fzf), then create or switch to a tmux session in the selected directory.

## Features

- **Fuzzy project selection** — interactively browse directories using fzf.
- **Automatic session creation** — creates a tmux session when one doesn't already exist.
- **Session reuse** — switches to an existing session when its directory matches the selected project.
- **Session name collision handling** — generates unique session names when different directories share the same basename.
- **Configurable search paths** — specify which directories should be included in project discovery.
- **Recursive directory discovery** — optionally scan child directories.
- **Path expansion** — supports `$HOME`, environment variables, and `~/` in configured paths.

## Requirements

- Go 1.27.4 or later (for building from source).
- [tmux](https://github.com/tmux/tmux).
- [fzf](https://github.com/junegunn/fzf).

If you install through the Nix flake, `fzf` and `tmux` are included in the application's runtime `PATH` automatically.

## Installation

### Nix

This repository provides a Nix flake with a packaged application and a development shell.

Build locally:

```bash
git clone https://github.com/mrbananaaa/tmux-sessionizer.git
cd tmux-sessionizer

nix build
```

Run the resulting executable:

```bash
./result/bin/tmux-sessionizer --help
```

Install into your user profile:

```bash
nix profile install .
```

Alternatively, add it to your NixOS configuration:

```nix
{
  inputs.tmux-sessionizer.url = "github:mrbananaaa/tmux-sessionizer";

  # Inside your NixOS configuration:
  environment.systemPackages = [
    inputs.tmux-sessionizer.packages.${pkgs.system}.default
  ];
}
```

Then rebuild your system:

```bash
sudo nixos-rebuild switch --flake .#your-hostname
```

You can now run:

```bash
tmux-sessionizer
```

### Build from source

```bash
git clone https://github.com/mrbananaaa/tmux-sessionizer.git
cd tmux-sessionizer

go build -o tmux-sessionizer .
```

Make sure `tmux` and `fzf` are available in your `PATH`, then move the executable somewhere accessible:

```bash
install -Dm755 tmux-sessionizer ~/.local/bin/tmux-sessionizer
```

Ensure `~/.local/bin` is included in your `PATH`.

## Configuration

The application reads its configuration from:

```text
~/.config/tmux-sessionizer/config.yaml
```

Create the directory and configuration file:

```bash
mkdir -p ~/.config/tmux-sessionizer
```

Example configuration:

```yaml
search_paths:
  - path: "~/.nix"
    recursive: false

  - path: "~/projects"
    recursive: true

  - path: "$HOME/work"
    recursive: false

fzf:
  prompt: "Select Project: "

debug: false
```

### Configuration options

| Option | Type | Description |
|---|---|---|
| `search_paths` | Array | Directories used for project discovery. |
| `search_paths[].path` | String | Directory path to scan. |
| `search_paths[].recursive` | Boolean | Whether to include one additional level of child directories. |
| `fzf.prompt` | String | Prompt displayed by fzf. |
| `debug` | Boolean | Enables debug output. |

**Note:** The current implementation requires a configuration file when executing commands. The default search path is `~/.nix`, but the configuration file itself must still exist.

You can also provide a custom configuration file:

```bash
tmux-sessionizer --config ~/my-config.yaml
```

Or use the shorthand:

```bash
tmux-sessionizer -c ~/my-config.yaml
```

## Usage

Display the available commands and flags:

```bash
tmux-sessionizer --help
```

Switch to a project:

```bash
tmux-sessionizer switch
```

Display the switch command's help:

```bash
tmux-sessionizer switch --help
```

Enable debug output:

```bash
tmux-sessionizer --debug switch
```

The application will:

1. Read the configured search paths.
2. Discover available project directories.
3. Display them in an fzf selector.
4. Resolve a suitable tmux session name.
5. Create a session if one doesn't exist.
6. Attach to or switch to the selected session.

## Development

The project includes a Nix development shell.

Enter the environment:

```bash
nix develop
```

The shell provides the configured Go toolchain and lazygit.

Build the application:

```bash
go build -o tmux-sessionizer .
```

Run it:

```bash
./tmux-sessionizer --help
```

## Tech Stack

- **Go** — application development.
- **Cobra** — CLI commands and flags.
- **Viper** — configuration management.
- **tmux** — terminal session management.
- **fzf** — interactive fuzzy selection.
- **Nix Flakes** — reproducible packaging and development environment.

## License

No license has been specified yet. Please check the repository for licensing information before redistributing or modifying the project.
