package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Color constants
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
)

// Config holds the application configuration
type Config struct {
	RPCURL    string
	RPCSecret string
	Human     bool
}

// JSONRPCRequest represents a JSON-RPC request
type JSONRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      string      `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
}

// JSONRPCResponse represents a JSON-RPC response
type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      string      `json:"id"`
	Result  interface{} `json:"result"`
	Error   interface{} `json:"error"`
}

// Download represents a download item
type Download struct {
	GID             string     `json:"gid"`
	Status          string     `json:"status"`
	CompletedLength string     `json:"completedLength"`
	TotalLength     string     `json:"totalLength"`
	DownloadSpeed   string     `json:"downloadSpeed"`
	UploadSpeed     string     `json:"uploadSpeed"`
	Connections     string     `json:"connections"`
	Files           []FileInfo `json:"files"`
	Progress        float64    `json:"-"` // calculated field
	CompletedInt    int64      `json:"-"` // calculated field
	TotalInt        int64      `json:"-"` // calculated field
	SpeedInt        int64      `json:"-"` // calculated field
}

// FileInfo represents file information
type FileInfo struct {
	Index           string    `json:"index"`
	Path            string    `json:"path"`
	Length          string    `json:"length"`
	CompletedLength string    `json:"completedLength"`
	URIs            []URIInfo `json:"uris"`
}

// URIInfo represents URI information
type URIInfo struct {
	URI    string `json:"uri"`
	Status string `json:"status"`
}

var config Config

func main() {
	loadConfig()

	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	// Parse arguments more carefully
	var cleanArgs []string
	humanFlag := false

	for _, arg := range os.Args[1:] {
		switch arg {
		case "--human", "-h":
			humanFlag = true
		case "--help":
			printHelp()
			os.Exit(0)
		default:
			cleanArgs = append(cleanArgs, arg)
		}
	}

	config.Human = humanFlag

	if len(cleanArgs) == 0 {
		printHelp()
		os.Exit(1)
	}

	cmd := cleanArgs[0]

	// Parse optional list arguments (only for list command)
	var sortField string
	var sortDesc bool
	var filterStatus []string
	if cmd == "--list" || cmd == "-l" {
		// Add back the original args for parsing list options
		allArgs := os.Args[1:]
		sortField, sortDesc, filterStatus = parseListArgs(allArgs)
	}

	switch cmd {
	case "--list", "-l":
		listDownloads(sortField, sortDesc, filterStatus)
	case "--add", "-a":
		if len(cleanArgs) < 2 {
			fmt.Println("Error: URL required")
			os.Exit(1)
		}
		addURL(cleanArgs[1])
	case "--remove", "-r":
		if len(cleanArgs) < 2 {
			fmt.Println("Error: GID required")
			os.Exit(1)
		}
		removeDownload(cleanArgs[1])
	case "--pause", "-p":
		if len(cleanArgs) < 2 {
			fmt.Println("Error: GID required")
			os.Exit(1)
		}
		pauseDownload(cleanArgs[1])
	case "--resume", "-u":
		if len(cleanArgs) < 2 {
			fmt.Println("Error: GID required")
			os.Exit(1)
		}
		resumeDownload(cleanArgs[1])
	case "--status", "-s":
		if len(cleanArgs) < 2 {
			fmt.Println("Error: GID required")
			os.Exit(1)
		}
		showStatus(cleanArgs[1])
	case "--stats", "-g":
		showStats()
	case "--pause-all", "-P":
		pauseAll()
	case "--resume-all", "-U":
		resumeAll()
	case "--purge", "-x":
		purge()
	case "--remove-download-result", "-R":
		if len(cleanArgs) < 2 {
			fmt.Println("Error: GID required")
			os.Exit(1)
		}
		removeDownloadResult(cleanArgs[1])
	case "--get-option", "-o":
		if len(cleanArgs) < 2 {
			fmt.Println("Error: GID required")
			os.Exit(1)
		}
		getOption(cleanArgs[1])
	case "--get-global-option", "-G":
		getGlobalOption()
	default:
		printHelp()
	}
}

func loadConfig() {
	// Set defaults
	config.RPCURL = "http://localhost:6800/jsonrpc"
	config.RPCSecret = ""

	// Override from environment variables
	if url := os.Getenv("ARIA2_RPC_URL"); url != "" {
		config.RPCURL = url
	}
	if secret := os.Getenv("ARIA2_RPC_SECRET"); secret != "" {
		config.RPCSecret = secret
	}

	// Load from config file
	homeDir, _ := os.UserHomeDir()
	configFile := filepath.Join(homeDir, ".aria2-remote.conf")

	if file, err := os.Open(configFile); err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)

		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}

			if parts := strings.SplitN(line, "=", 2); len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.Trim(strings.TrimSpace(parts[1]), `"`)

				// Only set if not already set by environment
				switch key {
				case "ARIA2_RPC_URL":
					if os.Getenv("ARIA2_RPC_URL") == "" {
						config.RPCURL = value
					}
				case "ARIA2_RPC_SECRET":
					if os.Getenv("ARIA2_RPC_SECRET") == "" {
						config.RPCSecret = value
					}
				}
			}
		}
	}
}

func rpcCall(method string, params interface{}) (interface{}, error) {
	var finalParams []interface{}

	if config.RPCSecret != "" {
		finalParams = append(finalParams, config.RPCSecret)
	}

	if params != nil {
		switch p := params.(type) {
		case []interface{}:
			finalParams = append(finalParams, p...)
		case []string:
			for _, item := range p {
				finalParams = append(finalParams, item)
			}
		default:
			finalParams = append(finalParams, params)
		}
	}

	request := JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      "cli",
		Method:  method,
		Params:  finalParams,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(config.RPCURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response JSONRPCResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	if response.Error != nil {
		return nil, fmt.Errorf("RPC error: %v", response.Error)
	}

	return response.Result, nil
}

func formatSize(n int64) string {
	if n == 0 {
		return "0 B"
	}

	units := []string{"B", "KB", "MB", "GB", "TB"}
	unitIndex := 0
	size := float64(n)

	for size >= 1024 && unitIndex < len(units)-1 {
		size /= 1024.0
		unitIndex++
	}

	return fmt.Sprintf("%.2f %s", size, units[unitIndex])
}

func formatPercent(completed, total int64) string {
	if total > 0 {
		return fmt.Sprintf("%.1f%%", float64(completed)*100.0/float64(total))
	}
	return "0.0%"
}

func colorizeStatus(status string) string {
	switch status {
	case "active":
		return ColorBlue + status + ColorReset
	case "active/verifying":
		return ColorCyan + status + ColorReset
	case "waiting":
		return ColorWhite + status + ColorReset
	case "complete", "completed":
		return ColorGreen + status + ColorReset
	case "error", "removed":
		return ColorRed + status + ColorReset
	case "paused":
		return ColorYellow + status + ColorReset
	default:
		return ColorCyan + status + ColorReset
	}
}

// A global regex to strip ANSI color codes
var ansiStripRegex = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiStripRegex.ReplaceAllString(s, "")
}

func parseDownload(data map[string]interface{}) *Download {
	dl := &Download{}

	if gid, ok := data["gid"].(string); ok {
		dl.GID = gid
	}
	if status, ok := data["status"].(string); ok {
		dl.Status = status
	}
	if completedLength, ok := data["completedLength"].(string); ok {
		dl.CompletedLength = completedLength
		if val, err := strconv.ParseInt(completedLength, 10, 64); err == nil {
			dl.CompletedInt = val
		}
	}
	if totalLength, ok := data["totalLength"].(string); ok {
		dl.TotalLength = totalLength
		if val, err := strconv.ParseInt(totalLength, 10, 64); err == nil {
			dl.TotalInt = val
		}
	}
	if downloadSpeed, ok := data["downloadSpeed"].(string); ok {
		dl.DownloadSpeed = downloadSpeed
		if val, err := strconv.ParseInt(downloadSpeed, 10, 64); err == nil {
			dl.SpeedInt = val
		}
	}
	if uploadSpeed, ok := data["uploadSpeed"].(string); ok {
		dl.UploadSpeed = uploadSpeed
	}
	if connections, ok := data["connections"].(string); ok {
		dl.Connections = connections
	}

	if dl.TotalInt > 0 {
		dl.Progress = float64(dl.CompletedInt) / float64(dl.TotalInt)
	}

	if files, ok := data["files"].([]interface{}); ok {
		for _, f := range files {
			if fileMap, ok := f.(map[string]interface{}); ok {
				fileInfo := FileInfo{}
				if path, ok := fileMap["path"].(string); ok {
					fileInfo.Path = path
				}
				if length, ok := fileMap["length"].(string); ok {
					fileInfo.Length = length
				}
				if completedLength, ok := fileMap["completedLength"].(string); ok {
					fileInfo.CompletedLength = completedLength
				}
				if uris, ok := fileMap["uris"].([]interface{}); ok {
					for _, u := range uris {
						if uriMap, ok := u.(map[string]interface{}); ok {
							uri := URIInfo{}
							if uriStr, ok := uriMap["uri"].(string); ok {
								uri.URI = uriStr
							}
							if status, ok := uriMap["status"].(string); ok {
								uri.Status = status
							}
							fileInfo.URIs = append(fileInfo.URIs, uri)
						}
					}
				}
				dl.Files = append(dl.Files, fileInfo)
			}
		}
	}

	return dl
}

func listDownloads(sortField string, sortDesc bool, filterStatus []string) {
	// Get all downloads
	activeResult, err := rpcCall("aria2.tellActive", nil)
	if err != nil {
		fmt.Printf("Error getting active downloads: %v\n", err)
		return
	}

	waitingResult, err := rpcCall("aria2.tellWaiting", []interface{}{0, 1000})
	if err != nil {
		fmt.Printf("Error getting waiting downloads: %v\n", err)
		return
	}

	stoppedResult, err := rpcCall("aria2.tellStopped", []interface{}{0, 1000})
	if err != nil {
		fmt.Printf("Error getting stopped downloads: %v\n", err)
		return
	}

	var downloads []*Download

	// Parse active downloads
	if active, ok := activeResult.([]interface{}); ok {
		for _, item := range active {
			if data, ok := item.(map[string]interface{}); ok {
				downloads = append(downloads, parseDownload(data))
			}
		}
	}

	// Parse waiting downloads
	if waiting, ok := waitingResult.([]interface{}); ok {
		for _, item := range waiting {
			if data, ok := item.(map[string]interface{}); ok {
				downloads = append(downloads, parseDownload(data))
			}
		}
	}

	// Parse stopped downloads
	if stopped, ok := stoppedResult.([]interface{}); ok {
		for _, item := range stopped {
			if data, ok := item.(map[string]interface{}); ok {
				downloads = append(downloads, parseDownload(data))
			}
		}
	}

	// Filter by status if specified
	if len(filterStatus) > 0 {
		var filtered []*Download
		statusSet := make(map[string]bool)
		for _, status := range filterStatus {
			statusSet[status] = true
		}

		for _, dl := range downloads {
			if statusSet[dl.Status] {
				filtered = append(filtered, dl)
			}
		}
		downloads = filtered
	}

	// Sort if specified
	if sortField != "" {
		sort.Slice(downloads, func(i, j int) bool {
			var less bool
			switch sortField {
			case "status":
				less = downloads[i].Status < downloads[j].Status
			case "progress":
				less = downloads[i].Progress < downloads[j].Progress
			case "completed":
				less = downloads[i].CompletedInt < downloads[j].CompletedInt
			case "total":
				less = downloads[i].TotalInt < downloads[j].TotalInt
			case "speed":
				less = downloads[i].SpeedInt < downloads[j].SpeedInt
			case "gid":
				less = downloads[i].GID < downloads[j].GID
			default:
				less = downloads[i].GID < downloads[j].GID
			}
			if sortDesc {
				return !less
			}
			return less
		})
	}

	// Print header with fixed widths for consistent alignment
	header := fmt.Sprintf("%-18s %-16s %10s %12s / %-14s %12s    Path", "GID", "Status", "DL-Progress", "Completed", "Total", "Speed")
	fmt.Println(header)
	fmt.Println(strings.Repeat("-", len(header)))

	// Print downloads
	for _, dl := range downloads {
		var path string
		if len(dl.Files) > 0 {
			if dl.Files[0].Path != "" {
				path = dl.Files[0].Path
			} else if len(dl.Files[0].URIs) > 0 {
				path = dl.Files[0].URIs[0].URI
			}
		}

		percent := formatPercent(dl.CompletedInt, dl.TotalInt)

		var compStr, totalStr, speedStr string
		if config.Human {
			compStr = formatSize(dl.CompletedInt)
			totalStr = formatSize(dl.TotalInt)
			speedStr = formatSize(dl.SpeedInt) + "/s"
		} else {
			compStr = strconv.FormatInt(dl.CompletedInt, 10)
			totalStr = strconv.FormatInt(dl.TotalInt, 10)
			speedStr = strconv.FormatInt(dl.SpeedInt, 10) + "B/s"
		}

		// Modify status display for active downloads at 100%
		displayStatus := dl.Status
		if dl.Status == "active" && dl.Progress >= 1.0 {
			displayStatus = "active/verifying"
		}

		// Apply color to the status string
		coloredStatus := colorizeStatus(displayStatus)

		// Calculate the visible length of the status string by stripping ANSI codes
		visibleStatusLen := len(stripANSI(coloredStatus))

		// Manually pad the colored status string to the desired width (e.g., 16 characters)
		paddedStatus := coloredStatus + strings.Repeat(" ", 16-visibleStatusLen)

		// Use the manually padded string in the final output
		fmt.Printf("%-18s %s %10s %12s / %-14s %12s    %s\n",
			dl.GID, paddedStatus, percent, compStr, totalStr, speedStr, path)
	}

	// Show summary
	globalStatResult, err := rpcCall("aria2.getGlobalStat", nil)
	if err != nil {
		fmt.Printf("Error getting global stats: %v\n", err)
		return
	}

	if statData, ok := globalStatResult.(map[string]interface{}); ok {
		numActive := getString(statData, "numActive")
		numWaiting := getString(statData, "numWaiting")
		numStopped := getString(statData, "numStopped")
		downloadSpeed := getString(statData, "downloadSpeed")
		uploadSpeed := getString(statData, "uploadSpeed")

		numPaused := 0
		for _, dl := range downloads {
			if dl.Status == "paused" {
				numPaused++
			}
		}

		var dlSpeedStr, ulSpeedStr string
		if config.Human {
			if dlSpeed, err := strconv.ParseInt(downloadSpeed, 10, 64); err == nil {
				dlSpeedStr = formatSize(dlSpeed) + "/s"
			}
			if ulSpeed, err := strconv.ParseInt(uploadSpeed, 10, 64); err == nil {
				ulSpeedStr = formatSize(ulSpeed) + "/s"
			}
		} else {
			dlSpeedStr = downloadSpeed + "B/s"
			ulSpeedStr = uploadSpeed + "B/s"
		}

		fmt.Println(strings.Repeat("-", len(header)))
		fmt.Printf("Active: %s  Waiting: %s  Paused: %d  Stopped: %s  |  DL: %s  UL: %s\n",
			numActive, numWaiting, numPaused, numStopped, dlSpeedStr, ulSpeedStr)
	}
}

func addURL(url string) {
	result, err := rpcCall("aria2.addUri", []string{url})
	if err != nil {
		fmt.Printf("Error adding URL: %v\n", err)
		return
	}
	fmt.Printf("Added download: %v\n", result)
}

func removeDownload(gid string) {
	result, err := rpcCall("aria2.remove", []string{gid})
	if err != nil {
		fmt.Printf("Error removing download: %v\n", err)
		return
	}
	fmt.Printf("Removed download: %v\n", result)
}

func pauseDownload(gid string) {
	result, err := rpcCall("aria2.pause", []string{gid})
	if err != nil {
		fmt.Printf("Error pausing download: %v\n", err)
		return
	}
	fmt.Printf("Paused download: %v\n", result)
}

func resumeDownload(gid string) {
	result, err := rpcCall("aria2.unpause", []string{gid})
	if err != nil {
		fmt.Printf("Error resuming download: %v\n", err)
		return
	}
	fmt.Printf("Resumed download: %v\n", result)
}

func showStatus(gid string) {
	result, err := rpcCall("aria2.tellStatus", []string{gid})
	if err != nil {
		fmt.Printf("Error getting status: %v\n", err)
		return
	}

	if config.Human {
		if data, ok := result.(map[string]interface{}); ok {
			dl := parseDownload(data)

			// Modify status display for active downloads at 100%
			displayStatus := dl.Status
			if dl.Status == "active" && dl.Progress >= 1.0 {
				displayStatus = "active/verifying"
			}

			fmt.Printf("GID:         %s\n", dl.GID)
			fmt.Printf("Status:      %s\n", colorizeStatus(displayStatus))
			fmt.Printf("Progress:    %s\n", formatPercent(dl.CompletedInt, dl.TotalInt))
			fmt.Printf("Completed:   %s / %s\n", formatSize(dl.CompletedInt), formatSize(dl.TotalInt))
			fmt.Printf("Download:    %s/s\n", formatSize(dl.SpeedInt))

			if uploadSpeed, err := strconv.ParseInt(dl.UploadSpeed, 10, 64); err == nil {
				fmt.Printf("Upload:      %s/s\n", formatSize(uploadSpeed))
			}
			fmt.Printf("Connections: %s\n", dl.Connections)

			if len(dl.Files) > 0 {
				fmt.Println("Files:")
				for _, file := range dl.Files {
					path := file.Path
					if path == "" && len(file.URIs) > 0 {
						path = file.URIs[0].URI
					}

					var length, completed int64
					if file.Length != "" {
						length, _ = strconv.ParseInt(file.Length, 10, 64)
					}
					if file.CompletedLength != "" {
						completed, _ = strconv.ParseInt(file.CompletedLength, 10, 64)
					}

					percent := formatPercent(completed, length)
					fmt.Printf("  - %s [%s/%s] (%s)\n", path, formatSize(completed), formatSize(length), percent)
				}
			}
		}
	} else {
		jsonBytes, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(jsonBytes))
	}
}

func showStats() {
	result, err := rpcCall("aria2.getGlobalStat", nil)
	if err != nil {
		fmt.Printf("Error getting stats: %v\n", err)
		return
	}

	if config.Human {
		if data, ok := result.(map[string]interface{}); ok {
			fmt.Println("=== Global Stats ===")
			fmt.Printf("Active:      %s\n", getString(data, "numActive"))
			fmt.Printf("Waiting:     %s\n", getString(data, "numWaiting"))
			fmt.Printf("Stopped:     %s\n", getString(data, "numStopped"))

			if dlSpeed, err := strconv.ParseInt(getString(data, "downloadSpeed"), 10, 64); err == nil {
				fmt.Printf("Download:    %s/s\n", formatSize(dlSpeed))
			}
			if ulSpeed, err := strconv.ParseInt(getString(data, "uploadSpeed"), 10, 64); err == nil {
				fmt.Printf("Upload:      %s/s\n", formatSize(ulSpeed))
			}
		}
	} else {
		jsonBytes, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(jsonBytes))
	}
}

func pauseAll() {
	result, err := rpcCall("aria2.pauseAll", nil)
	if err != nil {
		fmt.Printf("Error pausing all: %v\n", err)
		return
	}
	fmt.Printf("Paused all downloads: %v\n", result)
}

func resumeAll() {
	result, err := rpcCall("aria2.unpauseAll", nil)
	if err != nil {
		fmt.Printf("Error resuming all: %v\n", err)
		return
	}
	fmt.Printf("Resumed all downloads: %v\n", result)
}

func purge() {
	result, err := rpcCall("aria2.purgeDownloadResult", nil)
	if err != nil {
		fmt.Printf("Error purging: %v\n", err)
		return
	}
	fmt.Printf("Purged download results: %v\n", result)
}

func removeDownloadResult(gid string) {
	result, err := rpcCall("aria2.removeDownloadResult", []string{gid})
	if err != nil {
		fmt.Printf("Error removing download result: %v\n", err)
		return
	}
	fmt.Printf("Removed download result: %v\n", result)
}

func getOption(gid string) {
	result, err := rpcCall("aria2.getOption", []string{gid})
	if err != nil {
		fmt.Printf("Error getting options: %v\n", err)
		return
	}

	if config.Human {
		if options, ok := result.(map[string]interface{}); ok {
			fmt.Printf("=== Options for GID: %s ===\n", gid)

			// Sort keys for consistent output
			keys := make([]string, 0, len(options))
			for key := range options {
				keys = append(keys, key)
			}
			sort.Strings(keys)

			for _, key := range keys {
				value := options[key]
				fmt.Printf("%-25s: %v\n", key, value)
			}
		}
	} else {
		jsonBytes, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(jsonBytes))
	}
}

func getGlobalOption() {
	result, err := rpcCall("aria2.getGlobalOption", nil)
	if err != nil {
		fmt.Printf("Error getting global options: %v\n", err)
		return
	}

	if config.Human {
		if options, ok := result.(map[string]interface{}); ok {
			fmt.Println("=== Global Options ===")

			// Sort keys for consistent output
			keys := make([]string, 0, len(options))
			for key := range options {
				keys = append(keys, key)
			}
			sort.Strings(keys)

			// Group related options for better readability
			categories := map[string][]string{
				"Download":   {"max-concurrent-downloads", "max-connection-per-server", "min-split-size", "split", "max-download-limit", "lowest-speed-limit"},
				"Network":    {"timeout", "connect-timeout", "max-tries", "retry-wait", "user-agent", "referer"},
				"File":       {"dir", "out", "allow-overwrite", "auto-file-renaming", "file-allocation"},
				"BitTorrent": {"bt-max-peers", "bt-request-peer-speed-limit", "seed-ratio", "seed-time", "bt-tracker"},
				"Metalink":   {"metalink-preferred-protocol", "metalink-language", "metalink-location"},
				"Advanced":   {"daemon", "enable-rpc", "rpc-listen-port", "log-level", "console-log-level"},
			}

			// Print categorized options
			for category, categoryKeys := range categories {
				found := false
				var categoryOptions []string

				for _, key := range keys {
					for _, catKey := range categoryKeys {
						if strings.Contains(key, catKey) {
							categoryOptions = append(categoryOptions, key)
							found = true
							break
						}
					}
				}

				if found {
					fmt.Printf("\n--- %s Options ---\n", category)
					for _, key := range categoryOptions {
						if value, exists := options[key]; exists {
							fmt.Printf("%-30s: %v\n", key, value)
						}
					}
				}
			}

			// Print remaining uncategorized options
			fmt.Printf("\n--- Other Options ---\n")
			for _, key := range keys {
				categorized := false
				for _, categoryKeys := range categories {
					for _, catKey := range categoryKeys {
						if strings.Contains(key, catKey) {
							categorized = true
							break
						}
					}
					if categorized {
						break
					}
				}

				if !categorized {
					if value, exists := options[key]; exists {
						fmt.Printf("%-30s: %v\n", key, value)
					}
				}
			}
		}
	} else {
		jsonBytes, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(jsonBytes))
	}
}

func printHelp() {
	homeDir, _ := os.UserHomeDir()
	configFile := filepath.Join(homeDir, ".aria2-remote.conf")

	fmt.Printf(`Usage: aria2-remote [options] <command> [args]

Config:
  - Environment vars:  ARIA2_RPC_URL, ARIA2_RPC_SECRET
  - Config file:       %s
    Example:
      ARIA2_RPC_URL="http://localhost:6800/jsonrpc"
      ARIA2_RPC_SECRET="token:MYSECRET"

Options:
  -h, --human                   Human-readable sizes/speeds
  --help                        Show this help message

Commands:
  -l, --list                        List all downloads (active, waiting, stopped)
  -a, --add <URL>                   Add a new download
  -r, --remove <GID>                Remove a download
  -p, --pause <GID>                 Pause a download
  -u, --resume <GID>                Resume a download
  -s, --status <GID>                Show detailed status of a download
  -g, --stats                       Show global stats
  -P, --pause-all                   Pause all downloads
  -U, --resume-all                  Resume all downloads
  -x, --purge                       Purge all stopped/completed/removed results
  -R, --remove-download-result <GID> Remove a completed/failed download result
  -o, --get-option <GID>            Get options for a specific download
  -G, --get-global-option           Get global options
  --sort <field>                    Sort list by field (status, progress, completed, total, speed, gid)
  --filter <status1,status2,...>    Filter list by status (active, waiting, paused, stopped)
`, configFile)
}

// Helper functions
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func removeFlag(args []string, flags ...string) []string {
	var result []string
	flagSet := make(map[string]bool)
	for _, flag := range flags {
		flagSet[flag] = true
	}

	for _, arg := range args {
		if !flagSet[arg] {
			result = append(result, arg)
		}
	}
	return result
}

func parseListArgs(args []string) (string, bool, []string) {
	var sortField string
	var sortDesc bool
	var filterStatus []string

	for i, arg := range args {
		if arg == "--sort" && i+1 < len(args) {
			val := args[i+1]
			if strings.HasPrefix(val, "-") {
				sortDesc = true
				val = val[1:]
			}
			sortField = val
		}
		if arg == "--filter" && i+1 < len(args) {
			filterStatus = strings.Split(args[i+1], ",")
		}
	}

	return sortField, sortDesc, filterStatus
}

func getString(data map[string]interface{}, key string) string {
	if val, ok := data[key].(string); ok {
		return val
	}
	return "0"
}
