---
name: command_manager
description: Manage the CLI's command library storage (typically config.json or config.yaml).
---

# Command Manager Skill

This skill allows the agent to interact with the command library of the `remember-me` CLI tool. It provides instructions for viewing, adding, and updating stored commands.

## Usage

Use this skill when you need to:
1.  Check what commands are currently stored in the user's library.
2.  Add a new reusable command to the library based on user request or discovered workflows.
3.  Update the description or template string of an existing command.

## File Format

The commands are stored in a JSON configuration file (defaulting to `config.json` in the root).

```json
{
  "commands": [
    {
      "name": "Switch branch",
      "description": "Checkout an existing branch",
      "command": "git checkout {branch}"
    }
  ]
}
```

## Procedures

### Viewing Commands
1.  Locate the configuration file (usually `config.json` or `config.yaml`).
2.  Use `view_file` to read its content.

### Adding a Command
1.  Read the current configuration.
2.  Append the new command object to the `commands` list.
3.  Ensure the `command` template string uses `{param}` for placeholders.
4.  Write the updated content back to the file.

### Updating a Command
1.  Read the current configuration.
2.  Find the command by its `name`.
3.  Modify the necessary fields.
4.  Write the updated content back to the file.
