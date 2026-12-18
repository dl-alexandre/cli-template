# {{APPNAME}}

{{DESCRIPTION}}

[![Go Report Card](https://goreportcard.com/badge/github.com/dl-alexandre/cli-template)](https://goreportcard.com/report/github.com/dl-alexandre/cli-template)
[![Go Reference](https://pkg.go.dev/badge/github.com/dl-alexandre/cli-template.svg)](https://pkg.go.dev/github.com/dl-alexandre/cli-template)
[![Release](https://img.shields.io/github/v/release/dl-alexandre/cli-template)](https://github.com/dl-alexandre/cli-template/releases)
[![License](https://img.shields.io/github/license/dl-alexandre/cli-template)](LICENSE)

## Features

- **Modern CLI Framework**: Built with [Kong](https://github.com/alecthomas/kong) for declarative, struct-based command definition
- **Multiple Output Formats**: Support for table, JSON, and markdown output
- **Configuration Management**: Flexible configuration via files, environment variables, and flags
- **Caching Layer**: Built-in file-based caching with TTL support
- **Cross-Platform**: Builds for Linux, macOS, and Windows (AMD64 and ARM64)
- **Shell Completions**: Bash, Zsh, Fish, and PowerShell completion support
- **Release Automation**: GoReleaser configuration for automated releases

## Installation after generating your CLI

This repository is a scaffold. Do not install the `cli-template` binary as your application. After running the setup script, replacing the module/project values, and publishing a release, the generated CLI can be installed with the commands below.

### Homebrew (macOS/Linux, after configuring GoReleaser)

```bash
brew tap {{OWNER}}/homebrew-tap
brew install {{APPNAME}}
```

### Go install

```bash
go install github.com/{{OWNER}}/{{REPO_NAME}}/cmd/{{APPNAME}}@latest
```

### Binary Download

Download the appropriate binary for your platform from the [releases page](https://github.com/{{OWNER}}/{{REPO_NAME}}/releases).

## Quick start: create a CLI from this template

### Creating from Template

1. Click **Use this template** on the [cli-template repository](https://github.com/dl-alexandre/cli-template), or clone the template and run its setup script:
   ```bash
   git clone https://github.com/dl-alexandre/cli-template.git my-cli
   cd my-cli
   ./scripts/setup.sh
   ```

2. Enter your owner, app name, repository name, and description. The script updates the Go module/import paths and renames `cmd/cli-template` to `cmd/<app-name>`.

3. Build and run the generated command:
   ```bash
   go mod tidy
   make build
   ./bin/<app-name> --help
   ```

4. See **[SETUP_GUIDE.md](SETUP_GUIDE.md)** for GitHub Actions permissions, release setup, and publishing instructions.

### Example Commands

```bash
# Show help for the generated command
<app-name> --help

# The scaffold's generic example API commands require a configured API URL
<app-name> --api-url https://api.example.com list

# Replace the example API methods with your own endpoints before shipping
<app-name> get <id>

# Show version
<app-name> version
```

## Configuration

Configuration can be provided via:

1. **Config file**: `~/.config/{{APPNAME}}/config.yaml`
2. **Environment variables**: `{{APPNAME}}_API_URL`, `{{APPNAME}}_TIMEOUT`, etc.
3. **Command-line flags**: `--api-url`, `--timeout`, etc.

### Example Config File

```yaml
api:
  url: "https://api.example.com"
  timeout: 30
  key: "your-api-key"

cache:
  enabled: true
  dir: "~/.config/{{APPNAME}}/cache"
  ttl: 60m
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `{{APPNAME}}_API_URL` | API base URL | `https://api.example.com` |
| `{{APPNAME}}_TIMEOUT` | Request timeout (seconds) | `30` |
| `{{APPNAME}}_NO_CACHE` | Disable caching | `false` |
| `{{APPNAME}}_VERBOSE` | Enable verbose output | `false` |
| `{{APPNAME}}_FORMAT` | Default output format | `table` |

## Development

### Prerequisites

- Go 1.24 or later
- golangci-lint (for linting)
- GoReleaser (for releases)

### Building

```bash
# Build for current platform
make build

# Build for all platforms
make build-all

# Development build
make dev
```

### Testing

```bash
# Run tests
make test

# Run tests with coverage
make test-coverage

# Run linter
make lint

# Run all checks
make check
```

### API contract and drift checks

For CLIs that wrap a published API, keep an upstream contract snapshot and test both directions: check that expected operations and important response fields still exist upstream, and test that your client sends the intended method, path, parameters, headers, and body. The [API drift guide](docs/API_DRIFT.md) describes a reusable CI workflow based on the fleet's discovery-document comparison and API test-double patterns.

### Available Make Targets

```
make build          Build for current platform
make build-all      Build for all platforms
make test           Run tests
make lint           Run linter
make format         Format code
make release        Build optimized release binary
make clean          Clean build artifacts
make install        Install locally
make install-hooks  Install git hooks
make help           Show help
```

## Shell Completions

### Bash

```bash
{{APPNAME}} completion bash > /usr/local/etc/bash_completion.d/{{APPNAME}}
```

### Zsh

```bash
{{APPNAME}} completion zsh > "${fpath[1]}/_{{APPNAME}}"
```

### Fish

```bash
{{APPNAME}} completion fish > ~/.config/fish/completions/{{APPNAME}}.fish
```

### PowerShell

```powershell
{{APPNAME}} completion powershell > {{APPNAME}}.ps1
# Source the file in your PowerShell profile
```

## Project Structure

```
.
├── cmd/{{APPNAME}}/         # Entry point
│   └── main.go
├── internal/
│   ├── cli/                 # CLI command definitions
│   ├── api/                 # HTTP client
│   ├── config/              # Configuration management
│   ├── output/              # Output formatters
│   └── cache/               # Caching layer
├── .github/
│   └── workflows/           # CI/CD workflows
├── Makefile                 # Build automation
├── .goreleaser.yml         # Release configuration
├── .golangci.yml           # Linter configuration
├── go.mod                  # Go module definition
├── README.md               # This file
└── LICENSE                 # MIT License
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Run tests and linting (`make check`)
4. Commit your changes (`git commit -m 'Add amazing feature'`)
5. Push to the branch (`git push origin feature/amazing-feature`)
6. Open a Pull Request

Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details on our code of conduct and development process.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [Kong](https://github.com/alecthomas/kong) - Command-line parser
- [resty](https://github.com/go-resty/resty) - HTTP client
- [Viper](https://github.com/spf13/viper) - Configuration management
- [rodaine/table](https://github.com/rodaine/table) - Table formatting
