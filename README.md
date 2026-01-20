# TUI Tools Manager

A "fresh, dynamic, and new" terminal user interface (TUI) to manage and launch your favorite terminal tools. Never forget about that useful CLI tool you installed months ago!

## 🚀 Vibe Coding
This project is a product of **"Vibe Coding"**, meaning the entire codebase was generated and iterated upon by AI. 
- **AI Model**: Google Gemini 3 Flash
- **Development Process**: Fully agentic pair-programming between the user and the AI.

## ✨ Features
- **Dynamic List**: Group tools by categories (a tool can belong to multiple categories).
- **FZF-Like Search**: Powerful filtering by name, category, or description (try `cat:disk` or `name:top`).
- **Interactive & Non-Interactive Support**:
  - Launches interactive tools (like `htop`, `vim`) directly.
  - Captures and displays output of non-interactive tools (like `duf`) in a built-in scrollable viewer.
- **Cross-Platform**: Built in Go using the Bubble Tea framework; runs on Linux and Windows.
- **Smart Navigation**: Skip headers automatically, move with arrows or Vim keys (`j/k/l/h`).

## 🛠️ Installation

1. **Clone the repository**
2. **Build the binary**:
   ```bash
   go build -o tui-tools-manager main.go
   ```
3. **Setup configuration**:
   ```bash
   cp config.yaml.sample config.yaml
   ```

## ⚙️ Configuration
Edit `config.yaml` to add your tools. 

```yaml
tools:
  - name: "Htop"
    bin: "htop"
    category: "system,monitor"
    description: "Interactive process viewer"
    interactive: true # direct execution
```

## ⌨️ Controls
- **Arrows / J/K**: Navigate list.
- **Enter / Right Arrow / L**: Launch program.
- **/**: Search.
- **Esc**: Clear search.
- **q**: Quit.

---
*Disclaimer: As this is an AI-generated project, some edge cases in terminal emulation and window resizing may still exist. This is the initial "Vibe" release.*
