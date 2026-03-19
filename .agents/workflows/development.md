---
description: common development cycle for build, test, and local execution
---

// turbo-all

# Development Workflow

This workflow describes the common development cycle for the `remember-me` project.

1.  Format the Go code:
    `go fmt ./...`
2.  Build the project:
    `go build -o reme`
3.  Run the tests:
    `go test ./...`
4.  Run the local binary:
    `./reme`
