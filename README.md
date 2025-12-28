# List Files - Interactive Go File Browser

An interactive terminal-based file browser built in Go that allows you to navigate directories, view files, and explore your filesystem with keyboard controls.

## Features

### Interactive Navigation
- ⌨️ **Keyboard-driven interface** - Navigate with arrow keys or vim-style (j/k) keys
- 📁 **Directory browsing** - Navigate through directories including `.` and `..` entries
- 📄 **Text file viewer** - View text files with line numbers and pagination
- 🎨 **Color-coded display** - Visual distinction between files, directories, and selections
- 🔍 **Smart file detection** - Automatically detects and prevents opening binary files

### Core Features
- 📊 Human-readable file sizes (B, KB, MB, GB, etc.)
- 🏷️ Visual icons for different entry types (📁 directories, 📄 files, ⬆️ parent, 📍 current)
- 📝 Configurable logging with multiple levels (debug, info, warn, error)
- 🔧 Environment variable and command-line flag support for logging
- ⚡ Fast and lightweight with proper error handling
- 🔧 Cross-platform binary compilation support

## Prerequisites

- Go 1.24 or higher
- Make (for using the Makefile)

## Dependencies

The application uses the following Go libraries:
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - Terminal UI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Style definitions for terminal output

Dependencies are automatically managed via `go.mod`.

## Installation

### Clone and Build

```bash
git clone <your-repo-url>
cd list-files
make build
```

### Direct Go Installation

```bash
go install
```

## Usage

### Interactive Mode (Default)

The application runs in interactive mode by default, providing a full-screen terminal UI.

#### Running with Go

```bash
# Browse current directory interactively
go run main.go

# Browse specific directory
go run main.go /path/to/directory
```

#### Running Pre-built Binary

```bash
# Browse current directory interactively
./build/list-files

# Browse specific directory
./build/list-files /path/to/directory
```

### Keyboard Controls

#### Directory View

| Key | Action |
|-----|--------|
| `↑` / `k` | Move selection up |
| `↓` / `j` | Move selection down |
| `Enter` / `Space` | Open selected directory or file |
| `X` | Quit application |
| `q` / `Esc` | Quit application |

#### File View

| Key | Action |
|-----|--------|
| `↑` / `k` | Scroll up (previous lines) |
| `↓` / `j` | Scroll down (next lines) |
| `q` / `Esc` | Return to directory view |
| `X` | Quit application |

### Navigation Features

- **Parent Directory (`..`)**: Navigate to the parent directory
- **Current Directory (`.`)**: Refresh/reload current directory
- **Subdirectories**: Enter any directory by selecting it
- **Text Files**: View first 20 lines, scroll to see more
- **Binary Files**: Automatically detected and prevented from opening

### Logging Configuration

The application supports configurable logging with four levels: `debug`, `info`, `warn`, and `error`.

#### Command Line Flags

```bash
# Set log level using long form
./build/list-files --log-level debug
./build/list-files --log-level info /path/to/directory

# Set log level using short form
./build/list-files -l warn
./build/list-files -l error /path/to/directory

# View help for logging options
./build/list-files --help
```

#### Environment Variables

```bash
# Set log level via environment variable
LOG_LEVEL=debug ./build/list-files
LOG_LEVEL=info ./build/list-files /path/to/directory

# Export for persistent use
export LOG_LEVEL=warn
./build/list-files
```

#### Log Level Priority

1. Command line flags (`--log-level` or `-l`) - highest priority
2. Environment variable (`LOG_LEVEL`) - medium priority  
3. Default level (`info`) - lowest priority

#### Log Levels Explained

| Level | Description | Use Case |
|-------|-------------|----------|
| `debug` | Detailed operation tracking | Development and troubleshooting |
| `info` | General application lifecycle | Normal operation monitoring |
| `warn` | Non-fatal issues and warnings | Production monitoring |
| `error` | Critical failures only | Minimal logging for production |

### Using Makefile Commands

```bash
# Run directly with go run
make run

# Run with custom directory
make run-with ARGS="/Users/username/Documents"
```

## Build Process

### Quick Build

```bash
make build
```

This creates a binary for your current platform in the `build/` directory.

### Cross-Platform Builds

Build for specific platforms:

```bash
make build-linux    # Linux (amd64)
make build-windows  # Windows (amd64)
make build-darwin   # macOS (amd64)
```

Build for all platforms at once:

```bash
make build-all
```

### Available Make Targets

| Target | Description |
|--------|-------------|
| `make all` | Clean, download deps, test, and build |
| `make build` | Build binary for current platform |
| `make build-linux` | Build binary for Linux |
| `make build-windows` | Build binary for Windows |
| `make build-darwin` | Build binary for macOS |
| `make build-all` | Build binaries for all platforms |
| `make test` | Run tests |
| `make clean` | Clean build artifacts |
| `make deps` | Download and tidy dependencies |
| `make run` | Run the application |
| `make run-with ARGS="path"` | Run with arguments |
| `make install` | Install binary to GOPATH/bin |
| `make help` | Show all available targets |

## Interactive Display

The application provides a beautiful, color-coded interactive interface:

### Directory View

```
📁 /Users/username/Documents

> ⬆️  .. (highlighted in purple/bold)
  📍 .
  📁 Projects
  📄 document.pdf (1.0 KB)
  📄 notes.txt (512 B)
  📁 Images

↑/↓: navigate • Enter: select • X: quit
```

### File View

```
📄 notes.txt

   1 │ This is the first line of the file
   2 │ Second line with some content
   3 │ Third line
   ...
  20 │ Twentieth line

Lines 1-20 of 150
↑/↓: scroll • q/esc: back • X: quit
```

### Visual Elements

- **Selected Item**: Purple/bold highlighting
- **Directories**: Blue color with 📁 icon
- **Files**: Gray color with 📄 icon
- **Parent Directory**: ⬆️ icon
- **Current Directory**: 📍 icon
- **Title Bar**: Pink/bold with full path
- **Help Text**: Gray color at bottom
- **File Sizes**: Human-readable format (B, KB, MB, GB)

### Logging Output

Logging is sent to `stderr` to avoid interfering with the interactive UI. Use log levels to control verbosity:

```bash
# Run with debug logging (outputs to stderr)
LOG_LEVEL=debug ./build/list-files 2> app.log
```

## Project Structure

```
list-files/
├── main.go          # Main application code
├── go.mod           # Go module definition
├── Makefile         # Build automation
├── README.md        # This documentation
└── build/           # Generated binaries
    ├── list-files           # Current platform
    ├── list-files_unix      # Linux binary
    ├── list-files.exe       # Windows binary
    └── list-files_darwin    # macOS binary
```

## Development

### Running Tests

```bash
make test
```

### Cleaning Build Artifacts

```bash
make clean
```

### Managing Dependencies

```bash
make deps
```

## Error Handling

The application includes robust error handling for common scenarios:

- **Directory not found**: Clear error message displayed in UI
- **Permission denied**: Graceful handling with error display
- **Invalid paths**: Proper validation and user feedback
- **Binary files**: Automatic detection with "not a text file" message
- **Large files**: Limited to first 1000 lines to prevent memory issues
- **Unreadable files**: Error message with option to return to directory view

## Binary Information

Generated binaries are statically compiled with `CGO_ENABLED=0`, making them:
- ✅ Portable across systems
- ✅ No external dependencies required
- ✅ Small footprint
- ✅ Fast startup time

## Examples

### Interactive Browsing

```bash
# Start interactive browser in current directory
$ ./build/list-files

# The interactive UI will appear:
📁 /Users/username/projects/list-files

> ⬆️  ..
  📍 .
  📁 .vscode
  📁 build
  📄 go.mod (27 B)
  📄 go.sum (15.2 KB)
  📄 main.go (10.5 KB)
  📄 Makefile (2.5 KB)
  📄 README.md (12.3 KB)

↑/↓: navigate • Enter: select • X: quit
```

### Viewing a Text File

```bash
# Navigate to a file and press Enter to view it:

📄 main.go

   1 │ package main
   2 │ 
   3 │ import (
   4 │     "bufio"
   5 │     "flag"
   6 │     "fmt"
   ...
  20 │ )

Lines 1-20 of 433
↑/↓: scroll • q/esc: back • X: quit
```

### Starting in a Specific Directory

```bash
# Browse a specific directory
$ ./build/list-files /usr/local/bin

# Start with logging enabled
$ LOG_LEVEL=debug ./build/list-files ~/Documents 2> debug.log
```

### Common Workflows

1. **Explore a project**: `./build/list-files ~/projects/myapp`
2. **Navigate up**: Select `..` and press Enter
3. **View configuration files**: Navigate to file and press Enter
4. **Scroll through long files**: Use ↑/↓ in file view
5. **Return to listing**: Press `q` or `Esc` from file view
6. **Exit anytime**: Press `X` to quit

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests: `make test`
5. Build and verify: `make build-all`
6. Submit a pull request

## License

This project is open source. Please check the LICENSE file for details.
