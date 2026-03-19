# 🧠 Remember Me (reme)

**Remember Me (`reme`)** is a cross-platform CLI tool designed to be a "command palette" for your terminal. It allows you to store, search, and execute reusable shell commands with interactive parameter prompts.

Stop memorizing complex Git flags or Docker commands. Store them once, and execute them with ease.

## ✨ Features

- **Interactive Selection**: Fuzzy search through your command library.
- **Dynamic Parameters**: Automatically detects `{placeholders}` and prompts you for values.
- **Safe Execution**: Preview the final command before confirming execution.
- **Global Access**: Runs from anywhere on your system.
- **Simple Configuration**: Commands are stored in a human-readable JSON format.

## 🚀 Installation

### One-Liner (Mac/Linux/Windows)

If you have [Go](https://golang.google.com/doc/install) installed, you can install and initialize `reme` with a single command:

**Mac / Linux:**
```bash
go install github.com/your-username/remember-me@latest && reme init
```

**Windows (PowerShell):**
```powershell
go install github.com/your-username/remember-me@latest; reme init
```

---

### Manual Installation

#### Mac / Linux
1. Clone & Build:
   ```bash
   git clone https://github.com/your-username/remember-me.git
   cd remember-me
   go build -o reme
   mv reme ~/.local/bin/reme
   ```
2. Initialize:
   ```bash
   reme init
   ```

#### Windows
1. Clone & Build:
   ```powershell
   git clone https://github.com/your-username/remember-me.git
   cd remember-me
   go build -o reme.exe
   ```
2. Move `reme.exe` to a directory in your `Path` (e.g., `%GOPATH%\bin`).
3. Initialize:
   ```powershell
   .\reme.exe init
   ```

## 🛠 Usage

Simply run:
```bash
reme
```

### Example Flow

1. You select `Switch branch` from the list.
2. The tool sees `git checkout {branch}` and asks: `Enter branch:`.
3. You type `feature/login`.
4. The tool shows a preview: `git checkout feature/login`.
5. You confirm with `y`, and the command executes!

## ⚙️ Configuration

Your commands are stored in `~/.config/reme/config.json`. You can add new ones easily:

```json
{
  "commands": [
    {
      "name": "Docker Cleanup",
      "description": "Remove all unused containers and images",
      "command": "docker system prune -a"
    },
    {
      "name": "K8s Logs",
      "description": "Stream logs from a pod",
      "command": "kubectl logs -f {pod_name}"
    }
  ]
}
```

## 🤝 Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.

## 📜 License

MIT
