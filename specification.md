# 🚀 Project Prompt: Interactive CLI Command Palette

## Overview

Build a cross-platform CLI tool that allows users to store, search, parameterize, and execute reusable shell commands interactively.

The tool should function like a **command palette for the terminal**, similar to what VS Code provides, but for CLI workflows (starting with Git).

---

## Core Features

### 1. Command Storage

* Store commands in a local config file (JSON or YAML is preferred)
* Each command should have:

  * `name`: human-readable title
  * `description`: short explanation
  * `command`: template string with parameters

#### Example:

```json
{
  "name": "Switch branch",
  "description": "Checkout an existing branch",
  "command": "git checkout {branch}"
}
```

---

### 2. Interactive Command Selection

* On running `reme`, display a searchable list of commands
* Implement fuzzy search filtering
* Allow keyboard navigation and selection

---

### 3. Parameterized Input

* Detect placeholders in the format: `{param}`
* Prompt the user to input values for each parameter

#### Example:

```
git checkout {branch}
```

Prompt:

```
Enter branch:
```

---

### 4. Command Preview

* After filling parameters, display the final command:

```
git checkout feature/login
```

* Ask for confirmation before execution:

```
Execute? (y/n)
```

---

### 5. Command Execution

* Execute the final command in the user’s shell
* Ensure compatibility with common shells (bash, zsh)
* Properly handle escaping and quoting

---

## Nice-to-Have Features (Optional for MVP)

### Smart Suggestions

* For known commands (e.g., Git), auto-suggest values

  * Example: `git branch` → list branches for `{branch}`

---

### History & Favorites

* Track recently used commands
* Allow pinning frequently used commands

---

### Namespacing

* Support grouping commands by category:

  * git
  * docker
  * kubectl

---

### Dry Run Mode

* Add flag:

```
reme --dry-run
```

* Only print the command without executing

---

## Technical Requirements

### Language

* Prefer Go for rapid development and simplicity

---

### Suggested Libraries

* CLI framework: `cobra`
* Interactive prompts: `promptui` or `survey`
* Config parsing: `viper` or standard JSON/YAML parser
* Command execution: `os/exec`

---

### File Structure (Suggested)

```
/cmd
/internal
  /commands
  /config
  /executor
  /ui
/config.json
main.go
```

---

## Parsing Logic

### Parameter Extraction

* Parse `{param}` patterns from command string
* Collect unique parameter names
* Prompt user sequentially

---

### Replacement

* Replace placeholders with user input
* Ensure safe substitution (avoid injection issues)

---

## UX Goals

* Fast and keyboard-driven
* Minimal friction (few steps to execute)
* Clear previews to prevent mistakes
* Feels like a natural extension of the terminal

---

## Example Flow

```
$ reme

> chec
  Switch branch
  Create branch

Select: Switch branch

Enter branch:
> feature/login

Preview:
git checkout feature/login

Execute? (y/n)
```

---

## Future Extensions

* Plugin system for dynamic parameter providers
* Remote/shared command configs (team usage)
* Shell autocomplete integration
* TUI interface (full-screen mode)

---

## Non-Goals (for MVP)

* No GUI
* No authentication system
* No cloud sync
* No complex permission handling

---

## Success Criteria

* User can define commands with parameters
* User can quickly find and execute commands interactively
* Tool reduces need to remember complex CLI syntax
* Works reliably across common development environments

---

## Notes

Focus on simplicity and usability first.
Avoid over-engineering—this tool should feel lightweight, fast, and intuitive.
