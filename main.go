package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/gliderlabs/ssh"
	"gopkg.in/yaml.v3"
)

type FrontMatter struct {
	Title      string   `yaml:"title"`
	Categories []string `yaml:"categories"`
}

type Post struct {
	FilePath string
	Title    string
	Content  string
	Meta     FrontMatter
}

type page int

const (
	pageHome page = iota
	pageList
	pageView
)

/* ---------------- STYLES ---------------- */

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4")).
			Bold(true)

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00ff00")).
			Bold(true)

	normalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			Italic(true)

	separatorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#3C3C3C"))
)

/* ---------------- MODEL ---------------- */

type model struct {
	page       page
	cursor     int
	posts      []Post
	choices    []string
	postFiles  []string // Maps choices to post file paths
	content    string
	currentDir string
}

func initialModel() model {
	return model{
		page:   pageHome,
		cursor: 0,
		choices: []string{
			"About",
			"2024 Posts",
			"2025 Posts",
			"Quit",
		},
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func parseMarkdownWithFrontMatter(path string) (Post, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Post{}, err
	}

	text := string(raw)

	post := Post{
		FilePath: path,
		Title:    filepath.Base(path),
	}

	// No front-matter
	if !strings.HasPrefix(text, "---") {
		post.Content = text
		return post, nil
	}

	parts := strings.SplitN(text, "---", 3)
	if len(parts) < 3 {
		post.Content = text
		return post, nil
	}

	var fm FrontMatter
	if err := yaml.Unmarshal([]byte(parts[1]), &fm); err == nil {
		post.Meta = fm
		if fm.Title != "" {
			post.Title = fm.Title
		}
	}

	post.Content = strings.TrimSpace(parts[2])
	return post, nil
}

/* ---------------- UPDATE ---------------- */

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {

		case "ctrl+c", "q":
			if m.page == pageHome {
				return m, tea.Quit
			}
			return resetToHome(m)

		case "esc":
			return resetToHome(m)

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		case "enter", " ":
			return handleEnter(m)
		}
	}

	return m, nil
}

/* ---------------- NAV HELPERS ---------------- */

func resetToHome(m model) (tea.Model, tea.Cmd) {
	m.page = pageHome
	m.cursor = 0
	m.choices = []string{"About", "2024 Posts", "2025 Posts", "Quit"}
	m.content = ""
	m.currentDir = ""
	return m, tea.ClearScreen
}

func handleEnter(m model) (tea.Model, tea.Cmd) {
	choice := m.choices[m.cursor]
	m.cursor = 0
	switch m.page {

	case pageHome:
		switch choice {
		case "About":
			m.page = pageView
			m.content = renderMarkdown("content/about.md")
			return m, tea.ClearScreen

		case "2024 Posts":
			m.page = pageList
			m.currentDir = "content/2024"
			m.posts = listPosts(m.currentDir)
			m.choices = []string{}
			m.postFiles = []string{}
			for _, post := range m.posts {
				m.choices = append(m.choices, post.Title)
				m.postFiles = append(m.postFiles, post.FilePath)
			}
			m.choices = append(m.choices, "← Back")
			m.postFiles = append(m.postFiles, "")
			return m, tea.ClearScreen

		case "2025 Posts":
			m.page = pageList
			m.currentDir = "content/2025"
			m.posts = listPosts(m.currentDir)
			m.choices = []string{}
			m.postFiles = []string{}
			for _, post := range m.posts {
				m.choices = append(m.choices, post.Title)
				m.postFiles = append(m.postFiles, post.FilePath)
			}
			m.choices = append(m.choices, "← Back")
			m.postFiles = append(m.postFiles, "")
			return m, tea.ClearScreen

		case "Quit":
			return m, tea.Quit
		}

	case pageList:
		if choice == "← Back" {
			return resetToHome(m)
		}
		m.page = pageView
		m.content = renderMarkdown(m.postFiles[m.cursor])
		return m, tea.ClearScreen

	case pageView:
		return resetToHome(m)
	}

	return m, nil
}

/* ---------------- VIEW ---------------- */

func (m model) View() string {
	switch m.page {

	case pageHome:
		return homeView(m)

	case pageList:
		return menuView(strings.ToUpper(filepath.Base(m.currentDir))+" POSTS", m)

	case pageView:
		sep := separatorStyle.Render(strings.Repeat("─", 80))
		help := helpStyle.Render("\n↵ Enter: back  •  Esc: home  •  q: quit")
		return fmt.Sprintf("%s\n\n%s%s", m.content, sep, help)
	}

	return ""
}

func homeView(m model) string {
	var b strings.Builder

	b.WriteString(titleStyle.Render(`
╔══════════════════════════════════════╗
║   Welcome to My SSH Website 🚀       ║
╚══════════════════════════════════════╝
`))
	b.WriteString("\n")

	for i, choice := range m.choices {
		if m.cursor == i {
			b.WriteString(selectedStyle.Render("  ▸ " + choice))
		} else {
			b.WriteString(normalStyle.Render("    " + choice))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("↑/↓ navigate  •  ↵ select  •  q quit"))

	return b.String()
}

func menuView(title string, m model) string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("📁 " + title))
	b.WriteString("\n\n")

	for i, choice := range m.choices {
		if m.cursor == i {
			b.WriteString(selectedStyle.Render("  ▸ " + choice))
		} else {
			b.WriteString(normalStyle.Render("    " + choice))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("↑/↓ navigate  •  ↵ open  •  Esc home"))

	return b.String()
}

/* ---------------- CONTENT ---------------- */

var categoryStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#FFA500")).
	Bold(true)

func renderCategories(cats []string) string {
	if len(cats) == 0 {
		return ""
	}

	var styled []string
	for _, c := range cats {
		styled = append(styled, categoryStyle.Render("["+c+"]"))
	}

	return strings.Join(styled, " ")
}

func renderMarkdown(path string) string {
	post, err := parseMarkdownWithFrontMatter(path)
	if err != nil {
		return "Error loading post: " + err.Error()
	}
	return renderPost(post)
}

func listPosts(dir string) []Post {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var posts []Post
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".md") {
			path := filepath.Join(dir, e.Name())
			post, err := parseMarkdownWithFrontMatter(path)
			if err == nil {
				posts = append(posts, post)
			}
		}
	}

	return posts
}

func renderPost(post Post) string {
	r, _ := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(76),
	)

	body, _ := r.Render(post.Content)

	header := titleStyle.Render(post.Title)
	cats := renderCategories(post.Meta.Categories)

	return fmt.Sprintf(
		"%s\n%s\n\n%s",
		header,
		cats,
		strings.TrimSpace(body),
	)
}

/* ---------------- MAIN ---------------- */

func main() {
	ssh.Handle(func(s ssh.Session) {
		p := tea.NewProgram(
			initialModel(),
			tea.WithInput(s),
			tea.WithOutput(s),
			tea.WithAltScreen(),
		)
		_ = p.Start()
	})

	log.Println("SSH website running on :22")
	log.Fatal(ssh.ListenAndServe(":22", nil))
}
