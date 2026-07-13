# orc

> **Warning**
> This project is a work in progress. Not all commands are implemented yet. Do not use in production.

> **Note**
> `orc` is a development tool, not a replacement for Docker. It is intended for projects that lack Dockerfiles and where introducing Docker would add unnecessary complexity.

A CLI tool that orchestrates running multiple microservices in parallel using tmux.

## Prerequisites

- [Go](https://go.dev/) 1.26+
- [tmux](https://github.com/tmux/tmux)

## Installation

```bash
go install github.com/kurmaru/orc@latest
```

Or build from source:

```bash
git clone https://github.com/kurmaru/orc.git
cd orc
go build -o orc
```

## Quick Start

1. Create a `configs.yaml` in your project root:

```yaml
workspace: backend
submodules:
  - dir: ./user-service/
    commands:
      - go run main.go
  - dir: ./order-service/
    commands:
      - go run main.go
  - dir: ./gateway/
    commands:
      - npm start
```

2. Run all services:

```bash
orc run
```

This opens a tmux session with a split pane for each service, all running in parallel.

## Usage

```
orc [--configs=<path>] <command>
```

### Global Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--configs` | `./configs.yaml` | Path to the YAML configuration file |

**Note:** Global flags must appear **before** the subcommand:

```bash
orc --configs=my-services.yaml run
```

### Commands

| Command | Description |
|---------|-------------|
| `run` | Launch all services in tmux split panes |

## Configuration

```yaml
workspace: backend          # Name of the tmux window and pane targets
submodules:
  - dir: ./service-1/       # Working directory for this service
    commands:
      - cd cmd/api/         # Commands sent to the tmux pane
      - go run .
```

### Submodule Fields

| Field | Type | Description |
|-------|------|-------------|
| `dir` | `string` | Working directory relative to the workspace root |
| `commands` | `[]string` | Shell commands to execute in sequence |

## How It Works

1. `orc` parses the YAML config to discover all submodules
2. For each submodule, it creates a new tmux pane (split horizontally)
3. It sends `cd <dir>` followed by each configured command to the respective pane
4. All services run concurrently in their own panes

## Roadmap

- [ ] Add `clone` command to pull submodule repositories
- [ ] Add `init` command to run setup/install commands
- [ ] Add `sync` command to pull latest changes for all submodules
- [ ] Replace tmux with custom pane management
- [ ] Support piping service output to log files

## Development

```bash
# Build
go build -o orc

# Run
./orc run
```

## License

MIT
