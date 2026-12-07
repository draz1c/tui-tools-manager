# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build and Run Commands

- **Build**: `go build -o tui-tools-manager main.go`
- **Run**: `./tui-tools-manager` (requires `config.yaml`)
- **Setup Config**: `cp config.yaml.sample config.yaml`
- **Lint**: `go fmt ./...` and `go vet ./...`
- **Tests**: `go test ./...` (Note: No tests currently exist)

## Architecture

This is a Go-based Terminal User Interface (TUI) application built using the **Charmbracelet Bubble Tea** framework.

### Core Components (in `main.go`)

- **Model-View-Update (MVU)**: The application follows the standard Bubble Tea architecture.
    - `model`: Holds the application state (browsing list vs. output viewport, search input, list items).
    - `Update`: Handles keyboard/mouse messages, navigation, searching, and tool execution.
    - `View`: Renders the current state using `lipgloss` for styling.
- **App States**:
    - `stateBrowsing`: The main list view where tools are grouped by category.
    - `stateOutput`: A scrollable `viewport` that displays the captured output of non-interactive tools.
- **Tool Execution**:
    - `execInteractive`: Launches tools like `vim` or `htop` directly by handing over control of `stdin`/`stdout`.
    - `captureOutput`: Runs non-interactive tools and captures their output to be displayed in the application's viewport.
- **Search System**: Implements custom filtering logic in `updateListItems`, supporting prefix-based field searches (e.g., `name:`, `cat:`, `bin:`, `desc:`) and general keyword matching across categories.

### Configuration

This section details the primary configuration file and its structure.

#### `config.yaml` Structure Example
```yaml
# config.yaml
# Example configuration for tui-tools-manager
tools:
  - name: "Git Status"
    bin: "git"
    args: ["status"]
    category: "Development"
    interactive: false
  - name: "Vim"
    bin: "vim"
    args: []
    category: "Editors"
    interactive: true
```

#### `go.mod` and Dependencies
The `go.mod` file manages the project's dependencies. Key dependencies include `github.com/charmbracelet/bubbletea` for the TUI framework and `github.com/charmbracelet/lipgloss` for styling.

### Gotchas and Troubleshooting
- **`config.yaml` not found**: Ensure you have copied `config.yaml.sample` to `config.yaml` in the project root.
- **Interactive tools**: Interactive tools like `vim` or `htop` take over the terminal. Press `q` (or the tool's exit key) to return to `tui-tools-manager`.
- **Non-interactive tool output**: Output from non-interactive tools (e.g., `git status`) is captured and displayed in a scrollable viewport. Press `esc` or `q` to return to the browsing list.



- `config.yaml`: Defines the list of tools, their execution command (`bin`), categories (comma-separated), and whether they are interactive.
- Tool metadata is unmarshaled into the `tool` and `config` structs.
