# Duratory - Video Duration Calculator

Duratory is a high-performance Go application that recursively scans directories to calculate the total duration of video files. It supports multiple video formats and provides detailed statistics with a hierarchical folder view.

## ✨ Features

- **Multi-format Support**: Works with 30+ video formats (MP4, AVI, MKV, MOV, WMV, FLV, etc.)
- **Hierarchical Analysis**: Displays duration statistics organized by folder structure
- **High Performance**: Concurrent processing with configurable worker pool (up to 100 workers)
- **Progress Tracking**: Real-time progress display during file scanning
- **Error Resilience**: Retry mechanism for failed file processing with detailed error reporting
- **Graceful Shutdown**: Handles SIGINT/SIGTERM for clean interruption
- **Cross-Platform**: Works on Linux, macOS, and Windows

## 📋 Prerequisites

- **Go 1.16+** (for building from source)
- **ffprobe** (from FFmpeg) must be installed and available in PATH

### Installing FFmpeg/ffprobe

**Ubuntu/Debian:**
```bash
sudo apt update && sudo apt install ffmpeg
```

**macOS (Homebrew):**
```bash
brew install ffmpeg
```

**Windows (Chocolatey):**
```bash
choco install ffmpeg
```

Or download from [FFmpeg official website](https://ffmpeg.org/download.html)

## 🚀 Installation

### Method 1: Download Pre-built Binary

Check the [Releases](https://github.com/yourusername/duratory/releases) page for pre-built binaries for your platform.

### Method 2: Build from Source

```bash
# Clone the repository
git clone https://github.com/yourusername/duratory.git
cd duratory

# Build the application
make build

# Install to GOPATH/bin
make install

# Or build manually
go build -o duratory ./cmd/duratory/main.go
```

## 📖 Usage

### Basic Usage

```bash
# Calculate total duration of videos in a folder
duratory --path /path/to/your/videos

# Short form
duratory -p /path/to/your/videos
```

### Example Output

```
📁 Root folder: /Users/username/Videos
📊 Files: 145/150 scanned | 96.7%

📊 FOLDER STATISTICS:
--------------------------------------------------------------------------------
📁 (root)                                               150 files 45:23:15
├─📂 Movies                                            75 files 25:12:45
│ ├─📂 Action                                          25 files 08:45:30
│ └─📂 Drama                                           50 files 16:27:15
└─📂 TV Shows                                          75 files 20:10:30
   ├─📂 Season 1                                       25 files 07:15:20
   └─📂 Season 2                                       50 files 12:55:10
--------------------------------------------------------------------------------
📈 GLOBAL STATISTICS:
   Total video files: 150
   Successfully processed: 148
   Errors: 2

⏱️ TOTAL DURATION:
   1 month 15 days 21 hours 23 minutes 15 seconds
```

### Supported Video Formats

The application supports the following video extensions:
- `.mp4`, `.avi`, `.mkv`, `.mov`, `.wmv`, `.flv`, `.webm`, `.m4v`
- `.mpg`, `.mpeg`, `.3gp`, `.ts`, `.mts`, `.m2ts`, `.vob`, `.ogv`
- `.divx`, `.xvid`, `.asf`, `.rm`, `.rmvb`, `.mxf`, `.mp2`, `.mpv`
- `.m2v`, `.m4p`, `.m4b`, `.f4v`, `.f4p`, `.f4a`, `.f4b`

## ⚙️ Configuration

### Environment Variables

No environment variables are required. The tool uses command-line arguments.

### Timeouts

- **Global timeout**: 60 minutes (configurable in code)
- **File processing**: 3 retries with exponential backoff
- **Progress update interval**: 1 second

### Concurrency

- Maximum workers: 100 (configurable in code)
- Concurrent file processing per folder

## 🛠️ Development

### Project Structure

```
duratory/
├── cmd/
│   └── duratory/
│       └── main.go      # Main application entry point
├── go.mod              # Go module definition
├── go.sum              # Dependency checksums
└── Makefile            # Build automation
```

### Build Commands

```bash
# Check Go installation
make check-go

# Download dependencies
make deps

# Tidy up go.mod
make tidy

# Build for current platform
make build

# Run the application
make run

# Install to GOPATH/bin
make install

# Clean build artifacts
make clean

# Show help
make help
```

### Building for Different Platforms

```bash
# Build for Linux
GOOS=linux GOARCH=amd64 go build -o duratory-linux ./cmd/duratory/main.go

# Build for macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o duratory-macos ./cmd/duratory/main.go

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o duratory.exe ./cmd/duratory/main.go
```

## 📊 Performance

- Processes files concurrently for maximum speed
- Memory-efficient with streaming file analysis
- Progress tracking without significant overhead
- Efficient folder structure caching

## 🐛 Troubleshooting

### Common Issues

1. **"ffprobe not found" error**
   ```
   Error: Analyze error: exec: "ffprobe": executable file not found in $PATH
   ```
   **Solution**: Install FFmpeg/ffprobe (see Prerequisites section)

2. **Permission denied errors**
   ```
   ⚠️ Bad permissions for /path/to/file: permission denied
   ```
   **Solution**: Check file permissions or run with appropriate privileges

3. **No video files found**
   ```
   Video files not found in this folder
   ```
   **Solution**: Verify the folder contains supported video formats

4. **Timeout errors**
   ```
   ⚠️ Awaiting timeout. Parted result:
   ```
   **Solution**: Increase timeout in code or process fewer files at once

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- [go-ffprobe](https://github.com/vansante/go-ffprobe) - FFprobe wrapper for Go
- [FFmpeg](https://ffmpeg.org/) - Multimedia framework
- Go community for excellent libraries and tools

## 📞 Support

For issues, questions, or feature requests:
1. Check the [Troubleshooting](#troubleshooting) section
2. Search existing [Issues](https://github.com/yourusername/duratory/issues)
3. Create a new Issue with detailed information

## 🔄 Version History

- **v0.1.0** (Current)
  - Initial release
  - Basic video duration calculation
  - Folder hierarchy display
  - Concurrent processing
  - Error handling and retries

---

**Note**: This tool is designed for personal use and may require adjustments for production environments with specific requirements.