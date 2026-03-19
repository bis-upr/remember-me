---
name: go_helper
description: Go development tasks for the `remember-me` project.
---

# Go Helper Skill

This skill provides procedures for building, testing, formatting, and running the `remember-me` project locally.

## Usage

Use this skill when you need to:
1.  Initialize the Go module.
2.  Install project dependencies.
3.  Format, lint, build, or test the Go code.
4.  Run the CLI tool locally for verification.

## Procedures

### Project Initialization
1.  Run `go mod init github.com/user/remember-me`.
2.  Add core dependencies:
    - `go get github.com/spf13/cobra`
    - `go get github.com/spf13/viper`
    - `go get github.com/AlecAivazis/survey/v2`

### Code Quality
1.  **Format**: `go fmt ./...`
2.  **Lint**: `go vet ./...` (or use `golangci-lint` if available).
3.  **Test**: `go test ./...`

### Build and Run
1.  **Build**: `go build -o reme`
2.  **Run**: `./reme` to start the interactive prompt or use specific subcommands.

### Common Issues
- Ensure `GOROOT` and `GOPATH` are correctly configured if builds fail.
- Check that `config.json` exists in the current directory or specified path if the tool fails to load commands.
