package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Styles
var (
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("170")).Bold(true)
	dirStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("33"))
	fileStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	titleStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

type viewMode int

const (
	modeList viewMode = iota
	modeFileView
)

type fileEntry struct {
	name  string
	path  string
	isDir bool
	size  int64
}

type model struct {
	entries      []fileEntry
	cursor       int
	currentDir   string
	mode         viewMode
	fileContent  []string
	fileOffset   int
	logger       *slog.Logger
	err          error
}

func setupLogger(level string) *slog.Logger {
	var logLevel slog.Level
	
	switch strings.ToLower(level) {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn", "warning":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level: logLevel,
	}
	
	handler := slog.NewTextHandler(os.Stderr, opts)
	return slog.New(handler)
}

func getLogLevel() string {
	var logLevel string
	flag.StringVar(&logLevel, "log-level", "", "Set log level (debug, info, warn, error)")
	flag.StringVar(&logLevel, "l", "", "Set log level (debug, info, warn, error) - short form")
	flag.Parse()

	if logLevel == "" {
		logLevel = os.Getenv("LOG_LEVEL")
	}

	if logLevel == "" {
		logLevel = "info"
	}

	return logLevel
}

func initialModel(dir string, logger *slog.Logger) model {
	m := model{
		currentDir: dir,
		cursor:     0,
		mode:       modeList,
		logger:     logger,
	}
	m.loadDirectory(dir)
	return m
}

func (m *model) loadDirectory(dir string) {
	m.logger.Debug("Loading directory", "directory", dir)
	
	absPath, err := filepath.Abs(dir)
	if err != nil {
		m.err = err
		m.logger.Error("Failed to get absolute path", "directory", dir, "error", err)
		return
	}
	
	m.currentDir = absPath
	m.entries = []fileEntry{}
	
	// Add parent directory entry
	parentPath := filepath.Dir(absPath)
	m.entries = append(m.entries, fileEntry{
		name:  "..",
		path:  parentPath,
		isDir: true,
	})
	
	// Add current directory entry
	m.entries = append(m.entries, fileEntry{
		name:  ".",
		path:  absPath,
		isDir: true,
	})
	
	entries, err := os.ReadDir(absPath)
	if err != nil {
		m.err = err
		m.logger.Error("Failed to read directory", "directory", absPath, "error", err)
		return
	}
	
	m.logger.Info("Directory loaded", "directory", absPath, "entry_count", len(entries))
	
	for _, entry := range entries {
		fullPath := filepath.Join(absPath, entry.Name())
		info, err := entry.Info()
		size := int64(0)
		if err == nil {
			size = info.Size()
		}
		
		m.entries = append(m.entries, fileEntry{
			name:  entry.Name(),
			path:  fullPath,
			isDir: entry.IsDir(),
			size:  size,
		})
	}
	
	m.cursor = 0
	m.err = nil
}

func (m *model) loadFileContent(path string) {
	m.logger.Debug("Loading file content", "file", path)
	
	file, err := os.Open(path)
	if err != nil {
		m.err = err
		m.logger.Error("Failed to open file", "file", path, "error", err)
		return
	}
	defer file.Close()
	
	m.fileContent = []string{}
	scanner := bufio.NewScanner(file)
	lineCount := 0
	
	for scanner.Scan() {
		m.fileContent = append(m.fileContent, scanner.Text())
		lineCount++
		if lineCount >= 1000 { // Limit to prevent memory issues
			break
		}
	}
	
	if err := scanner.Err(); err != nil {
		m.err = err
		m.logger.Error("Error reading file", "file", path, "error", err)
		return
	}
	
	m.logger.Info("File loaded", "file", path, "lines", len(m.fileContent))
	m.fileOffset = 0
	m.mode = modeFileView
}

func isTextFile(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	
	// Read first 512 bytes to check if it's text
	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return false
	}
	
	// Check for null bytes (binary indicator)
	for i := 0; i < n; i++ {
		if buf[i] == 0 {
			return false
		}
	}
	
	return true
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "x", "X":
			m.logger.Info("User quit application")
			return m, tea.Quit
			
		case "q", "esc":
			if m.mode == modeFileView {
				m.mode = modeList
				m.logger.Debug("Exited file view mode")
				return m, nil
			}
			m.logger.Info("User quit application")
			return m, tea.Quit
			
		case "up", "k":
			if m.mode == modeList && m.cursor > 0 {
				m.cursor--
			} else if m.mode == modeFileView && m.fileOffset > 0 {
				m.fileOffset--
			}
			
		case "down", "j":
			if m.mode == modeList && m.cursor < len(m.entries)-1 {
				m.cursor++
			} else if m.mode == modeFileView && m.fileOffset < len(m.fileContent)-20 {
				m.fileOffset++
			}
			
		case "enter", " ":
			if m.mode == modeList && len(m.entries) > 0 {
				selected := m.entries[m.cursor]
				m.logger.Debug("Selected entry", "name", selected.name, "isDir", selected.isDir)
				
				if selected.isDir {
					m.loadDirectory(selected.path)
				} else {
					if isTextFile(selected.path) {
						m.loadFileContent(selected.path)
					} else {
						m.err = fmt.Errorf("not a text file")
						m.logger.Warn("Attempted to open non-text file", "file", selected.path)
					}
				}
			}
		}
	}
	
	return m, nil
}

func (m model) View() string {
	if m.mode == modeFileView {
		return m.renderFileView()
	}
	return m.renderListView()
}

func (m model) renderListView() string {
	var b strings.Builder
	
	b.WriteString(titleStyle.Render(fmt.Sprintf("📁 %s", m.currentDir)))
	b.WriteString("\n\n")
	
	if m.err != nil {
		b.WriteString(fmt.Sprintf("Error: %v\n\n", m.err))
	}
	
	// Show entries
	start := 0
	end := len(m.entries)
	
	// Limit visible entries to prevent overflow
	maxVisible := 20
	if end-start > maxVisible {
		if m.cursor > maxVisible/2 {
			start = m.cursor - maxVisible/2
		}
		if start+maxVisible < end {
			end = start + maxVisible
		} else {
			start = end - maxVisible
			if start < 0 {
				start = 0
			}
		}
	}
	
	for i := start; i < end; i++ {
		entry := m.entries[i]
		cursor := " "
		if i == m.cursor {
			cursor = ">"
		}
		
		var line string
		if entry.isDir {
			icon := "📁"
			if entry.name == ".." {
				icon = "⬆️ "
			} else if entry.name == "." {
				icon = "📍"
			}
			line = fmt.Sprintf("%s %s %s", cursor, icon, entry.name)
			if i == m.cursor {
				line = selectedStyle.Render(line)
			} else {
				line = dirStyle.Render(line)
			}
		} else {
			sizeStr := formatSize(entry.size)
			line = fmt.Sprintf("%s 📄 %s (%s)", cursor, entry.name, sizeStr)
			if i == m.cursor {
				line = selectedStyle.Render(line)
			} else {
				line = fileStyle.Render(line)
			}
		}
		
		b.WriteString(line)
		b.WriteString("\n")
	}
	
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("↑/↓: navigate • Enter: select • X: quit"))
	
	return b.String()
}

func (m model) renderFileView() string {
	var b strings.Builder
	
	if len(m.entries) > 0 && m.cursor < len(m.entries) {
		fileName := m.entries[m.cursor].name
		b.WriteString(titleStyle.Render(fmt.Sprintf("📄 %s", fileName)))
		b.WriteString("\n\n")
	}
	
	if m.err != nil {
		b.WriteString(fmt.Sprintf("Error: %v\n\n", m.err))
		b.WriteString(helpStyle.Render("Press q or esc to go back"))
		return b.String()
	}
	
	// Show 20 lines at a time
	start := m.fileOffset
	end := start + 20
	if end > len(m.fileContent) {
		end = len(m.fileContent)
	}
	
	for i := start; i < end; i++ {
		b.WriteString(fmt.Sprintf("%4d │ %s\n", i+1, m.fileContent[i]))
	}
	
	b.WriteString("\n")
	totalLines := len(m.fileContent)
	showing := fmt.Sprintf("Lines %d-%d of %d", start+1, end, totalLines)
	b.WriteString(helpStyle.Render(showing))
	b.WriteString("\n")
	
	if end < totalLines {
		b.WriteString(helpStyle.Render("↑/↓: scroll • q/esc: back • X: quit"))
	} else {
		b.WriteString(helpStyle.Render("q/esc: back • X: quit"))
	}
	
	return b.String()
}

func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

func main() {
	// Setup logging
	logLevel := getLogLevel()
	logger := setupLogger(logLevel)
	
	logger.Info("Application starting", "log_level", logLevel)

	// Get directory path from remaining arguments after flag parsing
	dir := "."
	args := flag.Args()
	if len(args) > 0 {
		dir = args[0]
	}

	logger.Debug("Starting interactive mode", "directory", dir)

	// Create and run the interactive program
	p := tea.NewProgram(initialModel(dir, logger))
	if _, err := p.Run(); err != nil {
		logger.Error("Application error", "error", err)
		log.Fatal(err)
	}
	
	logger.Info("Application finished successfully")
}
