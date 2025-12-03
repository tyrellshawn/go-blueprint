## Build/Lint/Test Commands
- **Build**: `go build`
- **Test all**: `go test ./...`
- **Test single package**: `go test ./path/to/package`
- **Lint**: `golangci-lint run`
- **Format**: `gofmt -s -w .`
- **Tidy modules**: `go mod tidy`

## Code Style Guidelines
- **Imports**: Standard library first, then third-party packages, separated by blank lines
- **Naming**: PascalCase for exported identifiers, camelCase for unexported
- **Error handling**: Return errors from functions, use `log.Fatal()` for fatal errors, `cobra.CheckErr()` for CLI commands
- **Types**: Use custom types for flags and enums (e.g., `flags.Framework`, `flags.Database`)
- **Formatting**: Use `gofmt -s -w .` (simplify flag enabled)
- **Comments**: Package comments required, function comments for exported functions
- **Testing**: Table-driven tests preferred, use standard `testing` package

## UI Framework
- **TUI Library**: OpenTui (github.com/sst/opentui/packages/go) - High-performance terminal user interface
- **Rendering**: Direct buffer-based rendering with RGBA colors and Unicode support
- **Input Handling**: Event-driven architecture with keyboard and mouse support

No Cursor rules (.cursor/rules/ or .cursorrules) or Copilot rules (.github/copilot-instructions.md) found.