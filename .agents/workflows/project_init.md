---
description: initial project setup and dependency installation
---

// turbo-all

# Project Initialization Workflow

This workflow provides steps to initialize the `remember-me` project from scratch.

1.  Initialize the Go module:
    `go mod init remember-me`
2.  Install dependency: Cobra CLI framework
    `go get github.com/spf13/cobra`
3.  Install dependency: Survey interactive prompts
    `go get github.com/AlecAivazis/survey/v2`
4.  Install dependency: Viper configuration management
    `go get github.com/spf13/viper`
5.  Create initial directory structure:
    `mkdir -p cmd internal/commands internal/config internal/executor internal/ui`
6.  Create a basic `main.go` entry point.
7.  Create a sample `config.json` with a few Git commands.
