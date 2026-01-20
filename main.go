package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"gopkg.in/yaml.v3"
)

// Styles
var (
	appStyle = lipgloss.NewStyle().Padding(1, 2)

	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1).
			Bold(true)

	headerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575")).
			Bold(true).
			MarginTop(1).
			PaddingLeft(2)

	itemStyle = lipgloss.NewStyle().
			PaddingLeft(4)

	selectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color("#EE6FF8")).
				Border(lipgloss.NormalBorder(), false, false, false, true).
				BorderForeground(lipgloss.Color("#EE6FF8"))

	nameColumnStyle = lipgloss.NewStyle().Width(20)
	descColumnStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#626262"))

	searchBoxArea = lipgloss.NewStyle().Height(5).Align(lipgloss.Center, lipgloss.Center)

	searchBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(0, 1).
			Width(40)

	searchFocusedStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#AD58B4")).
				Padding(0, 1).
				Width(40)

	viewportStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(0, 1)
)

type tool struct {
	Name        string `yaml:"name"`
	Bin         string `yaml:"bin"`
	Category    string `yaml:"category"`
	Description string `yaml:"description"`
	Interactive *bool  `yaml:"interactive,omitempty"`
}

type config struct {
	Tools []tool `yaml:"tools"`
}

type displayItem interface {
	list.Item
	isHeader() bool
}

type toolItem struct {
	tool     tool
	category string
}

func (i toolItem) Title() string       { return i.tool.Name }
func (i toolItem) Description() string { return i.tool.Description }
func (i toolItem) FilterValue() string { return "" }
func (i toolItem) isHeader() bool      { return false }

type headerItem struct {
	category string
}

func (i headerItem) Title() string       { return i.category }
func (i headerItem) Description() string { return "" }
func (i headerItem) FilterValue() string { return "" }
func (i headerItem) isHeader() bool      { return true }

type appState int

const (
	stateBrowsing appState = iota
	stateOutput
)

type itemDelegate struct{}

func (d itemDelegate) Height() int                               { return 1 }
func (d itemDelegate) Spacing() int                              { return 0 }
func (d itemDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(displayItem)
	if !ok {
		return
	}

	if i.isHeader() {
		fmt.Fprint(w, headerStyle.Render(fmt.Sprintf("── %s ──", strings.ToUpper(i.(headerItem).category))))
		return
	}

	ti := i.(toolItem)
	name := nameColumnStyle.Render(ti.tool.Name)
	desc := descColumnStyle.Render(ti.tool.Description)

	row := fmt.Sprintf("%s | %s", name, desc)

	if index == m.Index() {
		fmt.Fprint(w, selectedItemStyle.Render(row))
	} else {
		fmt.Fprint(w, itemStyle.Render(row))
	}
}

type model struct {
	state         appState
	list          list.Model
	searchInput   textinput.Model
	viewport      viewport.Model
	allItems      []toolItem
	delegate      itemDelegate
	width, height int
	searchVisible bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.MouseMsg:
		if m.state == stateOutput {
			var cmd tea.Cmd
			m.viewport, cmd = m.viewport.Update(msg)
			return m, cmd
		}
		// Handle mouse wheel manually to prevent list's internal scrolling from fighting us
		if msg.Type == tea.MouseWheelUp {
			if m.list.Index() > 0 {
				m.list.CursorUp()
				if i, ok := m.list.SelectedItem().(displayItem); ok && i.isHeader() {
					if m.list.Index() > 0 {
						m.list.CursorUp()
					}
				}
			}
			return m, nil
		}
		if msg.Type == tea.MouseWheelDown {
			if m.list.Index() < len(m.list.Items())-1 {
				m.list.CursorDown()
				if i, ok := m.list.SelectedItem().(displayItem); ok && i.isHeader() {
					if m.list.Index() < len(m.list.Items())-1 {
						m.list.CursorDown()
					}
				}
			}
			return m, nil
		}

	case tea.KeyMsg:
		if m.state == stateOutput {
			if msg.String() == "q" || msg.String() == "esc" {
				m.state = stateBrowsing
			} else {
				var cmd tea.Cmd
				m.viewport, cmd = m.viewport.Update(msg)
				return m, cmd
			}
			return m, nil
		}

		if m.searchInput.Focused() {
			switch msg.String() {
			case "esc":
				m.clearSearch()
				return m, nil
			case "enter", "down":
				m.searchInput.Blur()
				return m, nil
			}

			var cmd tea.Cmd
			m.searchInput, cmd = m.searchInput.Update(msg)
			cmds = append(cmds, cmd)
			m.updateListItems()
			return m, tea.Batch(cmds...)
		}

		// Navigation mode
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("q"))):
			return m, tea.Quit
		case key.Matches(msg, key.NewBinding(key.WithKeys("esc"))):
			if m.searchInput.Value() != "" || m.searchVisible {
				m.clearSearch()
				return m, nil
			}
			return m, nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter", "right", "l"))):
			if i, ok := m.list.SelectedItem().(toolItem); ok {
				// Detection logic
				isInteractive := false
				if i.tool.Interactive != nil {
					isInteractive = *i.tool.Interactive
				} else {
					// Known interactive tools
					commonInteractive := []string{"top", "htop", "btop", "vim", "nvim", "nano", "ncdu", "less", "man", "ranger", "mc"}
					binary := strings.ToLower(i.tool.Bin)
					for _, ci := range commonInteractive {
						if strings.Contains(binary, ci) {
							isInteractive = true
							break
						}
					}
				}

				if isInteractive {
					return m, execInteractive(i.tool.Bin)
				} else {
					return m, captureOutput(i.tool.Bin)
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("/"))):
			m.searchVisible = true
			m.searchInput.Focus()
			return m, nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k"))):
			if m.list.Index() <= 1 && m.searchVisible {
				m.searchInput.Focus()
				return m, nil
			}
			m.list.CursorUp()
			if i, ok := m.list.SelectedItem().(displayItem); ok && i.isHeader() {
				m.list.CursorUp()
				if i, ok := m.list.SelectedItem().(displayItem); ok && i.isHeader() {
					m.list.CursorDown()
				}
			}
			return m, nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j"))):
			m.list.CursorDown()
			if i, ok := m.list.SelectedItem().(displayItem); ok && i.isHeader() {
				m.list.CursorDown()
				if i, ok := m.list.SelectedItem().(displayItem); ok && i.isHeader() {
					m.list.CursorUp()
				}
			}
			return m, nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("home", "g"))):
			m.list.Select(0)
			if i, ok := m.list.SelectedItem().(displayItem); ok && i.isHeader() {
				m.list.CursorDown()
			}
			return m, nil
		case key.Matches(msg, key.NewBinding(key.WithKeys("end", "G"))):
			m.list.Select(len(m.list.Items()) - 1)
			if i, ok := m.list.SelectedItem().(displayItem); ok && i.isHeader() {
				m.list.CursorUp()
			}
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.list.SetSize(msg.Width-2, msg.Height-10)
		m.viewport.Width = msg.Width - 10
		m.viewport.Height = msg.Height - 10

	case processFinishedMsg:
		// Complete reset of the terminal state after interactive app
		return m, tea.Batch(
			tea.ClearScreen,
			func() tea.Msg { return tea.WindowSizeMsg{Width: m.width, Height: m.height} },
		)

	case capturedOutputMsg:
		m.state = stateOutput
		m.viewport.SetContent(string(msg))
		m.viewport.GotoTop()
		return m, nil
	}

	var cmd tea.Cmd
	if m.state == stateBrowsing {
		// Only update list if it's NOT a mouse message (handled above)
		if _, ok := msg.(tea.MouseMsg); !ok {
			m.list, cmd = m.list.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *model) clearSearch() {
	m.searchInput.SetValue("")
	m.searchInput.Blur()
	m.searchVisible = false
	m.updateListItems()
}

func (m *model) updateListItems() {
	query := strings.ToLower(m.searchInput.Value())

	var matched []toolItem
	if query == "" {
		matched = m.allItems
	} else {
		sepIdx := strings.IndexAny(query, ":;")
		if sepIdx != -1 {
			left := strings.TrimSpace(query[:sepIdx])
			right := strings.TrimSpace(query[sepIdx+1:])

			field := ""
			fieldNames := []string{"name", "bin", "location", "category", "description"}
			for _, fn := range fieldNames {
				if strings.HasPrefix(fn, left) {
					field = fn
					break
				}
			}

			if field != "" {
				if field == "location" {
					field = "bin"
				}
				for _, ti := range m.allItems {
					val := ""
					switch field {
					case "name":
						val = ti.tool.Name
					case "bin":
						val = ti.tool.Bin
					case "category":
						val = ti.category
					case "description":
						val = ti.tool.Description
					}
					if strings.Contains(strings.ToLower(val), right) {
						matched = append(matched, ti)
					}
				}
			} else {
				for _, ti := range m.allItems {
					if strings.Contains(strings.ToLower(ti.category), left) {
						if right == "" ||
							strings.Contains(strings.ToLower(ti.tool.Name), right) ||
							strings.Contains(strings.ToLower(ti.tool.Bin), right) ||
							strings.Contains(strings.ToLower(ti.category), right) ||
							strings.Contains(strings.ToLower(ti.tool.Description), right) {
							matched = append(matched, ti)
						}
					}
				}
			}
		} else {
			for _, ti := range m.allItems {
				if strings.Contains(strings.ToLower(ti.tool.Name), query) ||
					strings.Contains(strings.ToLower(ti.tool.Bin), query) ||
					strings.Contains(strings.ToLower(ti.category), query) ||
					strings.Contains(strings.ToLower(ti.tool.Description), query) {
					matched = append(matched, ti)
				}
			}
		}
	}

	sort.Slice(matched, func(i, j int) bool {
		if matched[i].category != matched[j].category {
			return matched[i].category < matched[j].category
		}
		return matched[i].tool.Name < matched[j].tool.Name
	})

	var finalItems []list.Item
	currentCat := ""
	for _, ti := range matched {
		if ti.category != currentCat {
			currentCat = ti.category
			finalItems = append(finalItems, headerItem{category: currentCat})
		}
		finalItems = append(finalItems, ti)
	}

	m.list.SetItems(finalItems)

	if len(finalItems) > 0 {
		m.list.Select(0)
		if i, ok := m.list.SelectedItem().(displayItem); ok && i.isHeader() {
			m.list.CursorDown()
		}
	}
}

func (m model) View() string {
	if m.state == stateOutput {
		header := titleStyle.Render("Tool Output (Press 'q' or 'Esc' to return)")
		return appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, header, viewportStyle.Render(m.viewport.View())))
	}

	var headerContent string
	if m.searchVisible {
		style := searchBoxStyle
		if m.searchInput.Focused() {
			style = searchFocusedStyle
		}
		headerContent = style.Render("🔍 " + m.searchInput.View())
	}

	// Always render a fixed-size header area to keep search bar from moving
	header := searchBoxArea.Width(m.width).Render(headerContent)

	return appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, header, m.list.View()))
}

func execInteractive(bin string) tea.Cmd {
	c := exec.Command(bin)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return processFinishedMsg{err}
	})
}

func captureOutput(bin string) tea.Cmd {
	return func() tea.Msg {
		var c *exec.Cmd
		if runtime.GOOS == "windows" {
			c = exec.Command("cmd", "/c", bin)
		} else {
			c = exec.Command("sh", "-c", bin)
		}

		// Force colors for some common tools
		c.Env = append(os.Environ(), "CLICOLOR_FORCE=1", "COLORTERM=truecolor")

		var out bytes.Buffer
		c.Stdout = &out
		c.Stderr = &out
		_ = c.Run()
		return capturedOutputMsg(out.String())
	}
}

type capturedOutputMsg string
type processFinishedMsg struct{ err error }

func main() {
	f, err := os.ReadFile("config.yaml")
	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
		os.Exit(1)
	}

	var cfg config
	err = yaml.Unmarshal(f, &cfg)
	if err != nil {
		fmt.Printf("Error parsing config: %v\n", err)
		os.Exit(1)
	}

	var allItems []toolItem
	for _, t := range cfg.Tools {
		cats := strings.Split(t.Category, ",")
		for _, cat := range cats {
			cat = strings.TrimSpace(cat)
			allItems = append(allItems, toolItem{tool: t, category: cat})
		}
	}

	ti := textinput.New()
	ti.Placeholder = "Search... (e.g. cat:disk)"
	ti.CharLimit = 156
	ti.Width = 30

	vp := viewport.New(0, 0)
	vp.Style = viewportStyle

	m := model{
		state:       stateBrowsing,
		allItems:    allItems,
		delegate:    itemDelegate{},
		searchInput: ti,
		viewport:    vp,
	}

	l := list.New([]list.Item{}, m.delegate, 10, 10)
	l.Title = "TUI Tools Manager"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.KeyMap.Quit.Unbind()
	l.Styles.Title = titleStyle
	m.list = l

	m.updateListItems()

	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
