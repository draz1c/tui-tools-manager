# TUI Tools Launcher (Simple Version)

A simplified version of the TUI Tools Manager that acts as a pure application launcher. 

## 🚀 How it works
Unlike the main version, this launcher:
1. Opens the TUI for you to select a program.
2. Once a program is selected (Enter, Right Arrow, or 'l'), the TUI **immediately exits**.
3. The selected program is then executed in your **current terminal session**.
4. When you quit the launched program, you are back at your shell prompt.

This version is ideal for users who want to use the TUI just as a fast way to find and start a program without keeping the manager running in the background.

## 🛠️ Installation

1. **Build the binary**:
   ```bash
   go build -o tui-tools-launcher main_simple.go
   ```
2. **Setup configuration**:
   Ensure you have a `config.yaml` in the same directory (you can use `config.yaml.sample`).

## ⚙️ Configuration
Uses the same `config.yaml` as the main project, but ignores the `interactive` field as all apps are run directly in the terminal.

## ⌨️ Controls
- **Arrows / J/K**: Navigate list.
- **Enter / Right Arrow / L**: Select and launch program (exits TUI).
- **/**: Search.
- **Esc**: Clear search.
- **q**: Quit without launching.

---
*Created via Vibe Coding with Google Gemini 3 Flash.*
