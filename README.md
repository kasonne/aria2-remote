# aria2-remote

A powerful command-line interface for managing aria2 downloads remotely via JSON-RPC. This tool provides an intuitive way to interact with aria2's daemon mode, offering comprehensive download management capabilities with both human-readable and machine-parseable output formats.

## Features

- 🚀 **Complete Download Management**: Add, remove, pause, resume downloads
- 📊 **Rich Status Display**: View detailed download progress with colorized output
- 🎨 **Human-Readable Format**: Optional formatting for sizes and speeds (e.g., "1.5 GB/s" vs "1610612736B/s")
- 🔍 **Advanced Filtering**: Filter downloads by status and sort by various fields
- 📈 **Global Statistics**: Monitor overall aria2 performance
- ⚙️ **Configuration Management**: View and manage aria2 options
- 🎯 **Verification Detection**: Shows "active/verifying" status for downloads at 100% that are being verified
- 🌈 **Color-Coded Status**: Easy visual identification of download states

## Installation

### Prerequisites

- Go 1.16+ (for building from source)
- aria2 daemon running with JSON-RPC enabled

### Build from Source

```bash
git clone https://github.com/yourusername/aria2-remote.git
cd aria2-remote
go build -o aria2-remote aria2-remote.go
```

### Install Binary

Copy the built binary to a directory in your PATH:

```bash
sudo cp aria2-remote /usr/local/bin/
```

## Configuration

aria2-remote can be configured in three ways (in order of precedence):

### 1. Environment Variables

```bash
export ARIA2_RPC_URL="http://localhost:6800/jsonrpc"
export ARIA2_RPC_SECRET="token:your-secret-here"
```

### 2. Configuration File

Create `~/.aria2-remote.conf`:

```ini
# aria2-remote configuration
ARIA2_RPC_URL="http://localhost:6800/jsonrpc"
ARIA2_RPC_SECRET="token:your-secret-here"

# Comments and empty lines are ignored
```

### 3. Default Values

- **RPC URL**: `http://localhost:6800/jsonrpc`
- **RPC Secret**: (empty)

## Usage

### Basic Commands

```bash
# List all downloads with human-readable sizes
aria2-remote --human --list

# Add a new download
aria2-remote --add "https://example.com/file.zip"

# Show detailed status of a specific download
aria2-remote --human --status <GID>

# Pause/Resume downloads
aria2-remote --pause <GID>
aria2-remote --resume <GID>

# Remove a download
aria2-remote --remove <GID>
```

### Advanced List Operations

```bash
# Sort downloads by progress (descending)
aria2-remote --list --sort -progress

# Filter active downloads only
aria2-remote --list --filter active

# Combine sorting and filtering
aria2-remote --list --filter active,waiting --sort speed
```

### Global Operations

```bash
# Show global statistics
aria2-remote --human --stats

# Pause all downloads
aria2-remote --pause-all

# Resume all downloads  
aria2-remote --resume-all

# Clean up completed/failed download records
aria2-remote --purge
```

### Configuration Management

```bash
# View options for a specific download
aria2-remote --human --get-option <GID>

# View global aria2 options
aria2-remote --human --get-global-option
```

## Command Reference

| Command | Short | Description |
|---------|-------|-------------|
| `--list` | `-l` | List all downloads |
| `--add <URL>` | `-a` | Add new download |
| `--remove <GID>` | `-r` | Remove download |
| `--pause <GID>` | `-p` | Pause download |
| `--resume <GID>` | `-u` | Resume download |
| `--status <GID>` | `-s` | Show detailed status |
| `--stats` | `-g` | Show global statistics |
| `--pause-all` | `-P` | Pause all downloads |
| `--resume-all` | `-U` | Resume all downloads |
| `--purge` | `-x` | Remove completed/failed records |
| `--remove-download-result <GID>` | `-R` | Remove specific result |
| `--get-option <GID>` | `-o` | Get download options |
| `--get-global-option` | `-G` | Get global options |

### Options

| Option | Short | Description |
|--------|-------|-------------|
| `--human` | `-h` | Human-readable sizes and speeds |
| `--help` | | Show help message |
| `--sort <field>` | | Sort by: status, progress, completed, total, speed, gid |
| `--filter <statuses>` | | Filter by status: active, waiting, paused, stopped |

## Status Indicators

Downloads are displayed with color-coded status indicators:

- 🔵 **active**: Currently downloading
- 🔷 **active/verifying**: Download complete, verifying integrity
- ⚪ **waiting**: Queued for download
- 🟢 **complete**: Successfully completed
- 🟡 **paused**: Temporarily paused
- 🔴 **error**: Failed or removed

## Examples

### Monitor Active Downloads

```bash
# Watch active downloads with human-readable output
watch -n 2 'aria2-remote --human --list --filter active'
```

### Batch Operations

```bash
# Add multiple downloads
for url in $(cat urls.txt); do
    aria2-remote --add "$url"
done

# Pause all active downloads
aria2-remote --pause-all
```

### Quick Status Check

```bash
# Get overview of download activity
aria2-remote --human --stats
```

### Sample Output

```
GID                Status           Progress   Completed / Total            Speed Path
-----------------------------------------------------------------------------------------
a1b2c3d4e5f6g7h8   active             45.2%    2.15 GB / 4.76 GB    1.24 MB/s /home/user/downloads/movie.mkv
h8g7f6e5d4c3b2a1   active/verifying  100.0%    1.50 GB / 1.50 GB      0.00 B/s /home/user/downloads/software.iso
x9y8z7w6v5u4t3s2   waiting             0.0%       0 B / 2.34 GB      0.00 B/s /home/user/downloads/album.zip
-----------------------------------------------------------------------------------------
Active: 2  Waiting: 1  Paused: 0  Stopped: 0  |  DL: 1.24 MB/s  UL: 0.00 B/s
```

## Setting up aria2 Daemon

To use aria2-remote, you need aria2 running in daemon mode:

```bash
# Basic daemon with RPC
aria2c --enable-rpc --rpc-listen-all --daemon

# With authentication (recommended)
aria2c --enable-rpc --rpc-listen-all --rpc-secret="your-secret-here" --daemon

# With custom port and directory
aria2c --enable-rpc --rpc-listen-port=6801 --dir=/home/user/downloads --daemon
```

## Troubleshooting

### Connection Issues

1. **Check if aria2 daemon is running**:
   ```bash
   ps aux | grep aria2
   ```

2. **Verify RPC endpoint**:
   ```bash
   curl -X POST http://localhost:6800/jsonrpc -d '{"jsonrpc":"2.0","id":"test","method":"aria2.getVersion"}'
   ```

3. **Check firewall settings** if connecting to remote aria2 instance

### Authentication Problems

- Ensure `ARIA2_RPC_SECRET` matches the secret used when starting aria2
- Format should be `token:your-secret-here` if using token authentication

### Permission Issues

- Verify aria2 has write permissions to the download directory
- Check if the user running aria2-remote has necessary permissions

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request. For major changes, please open an issue first to discuss what you would like to change.

### Development

```bash
# Clone the repository
git clone https://github.com/yourusername/aria2-remote.git
cd aria2-remote

# Run tests (if available)
go test ./...

# Build
go build -o aria2-remote aria2-remote.go

# Format code
go fmt ./...
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [aria2](https://aria2.github.io/) - The lightweight multi-protocol download utility
- The Go community for excellent libraries and tools

## Related Projects

- [aria2](https://github.com/aria2/aria2) - The main aria2 project
- [webui-aria2](https://github.com/ziahamza/webui-aria2) - Web interface for aria2
- [aria2-ariang](https://github.com/hurlenko/aria2-ariang) - Docker container with aria2 and web UI