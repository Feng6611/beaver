package workflow

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// UsageStats captures read-only CLI usage frequency and recency from shell history.
type UsageStats struct {
	Count    int
	LastUsed time.Time
	LastSeq  int
}

// ReadShellUsage parses ~/.zsh_history, ~/.bash_history, and fish_history (read-only)
// to estimate CLI usage frequency and last-used time without executing any binaries.
func ReadShellUsage(home string) map[string]UsageStats {
	stats := map[string]UsageStats{}
	if home == "" {
		return stats
	}
	seq := 0
	record := func(cmd string, ts time.Time) {
		if cmd == "" {
			return
		}
		seq++
		s := stats[cmd]
		s.Count++
		if ts.After(s.LastUsed) {
			s.LastUsed = ts
		}
		if seq > s.LastSeq {
			s.LastSeq = seq
		}
		stats[cmd] = s
	}

	parseZsh(filepath.Join(home, ".zsh_history"), record)
	parseBash(filepath.Join(home, ".bash_history"), record)
	parseFish(filepath.Join(home, ".local", "share", "fish", "fish_history"), record)
	return stats
}

func parseZsh(path string, record func(string, time.Time)) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	// Limit to last ~2MB to stay fast (<15ms) on huge histories.
	if len(data) > 2*1024*1024 {
		data = data[len(data)-2*1024*1024:]
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 512*1024)
	continued := false
	for sc.Scan() {
		line := unmetafyZsh(sc.Bytes())
		if continued {
			continued = strings.HasSuffix(line, `\`)
			continue
		}
		continued = strings.HasSuffix(line, `\`)
		var ts time.Time
		if strings.HasPrefix(line, ": ") {
			if idx := strings.IndexByte(line, ';'); idx > 2 {
				meta := line[2:idx]
				if colon := strings.IndexByte(meta, ':'); colon > 0 {
					if sec, err := strconv.ParseInt(strings.TrimSpace(meta[:colon]), 10, 64); err == nil && sec > 0 {
						ts = time.Unix(sec, 0)
					}
				}
				line = line[idx+1:]
			}
		}
		record(extractCommand(line), ts)
	}
}

func parseBash(path string, record func(string, time.Time)) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if len(data) > 2*1024*1024 {
		data = data[len(data)-2*1024*1024:]
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 512*1024)
	var pendingTS time.Time
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "#") {
			if sec, err := strconv.ParseInt(strings.TrimPrefix(line, "#"), 10, 64); err == nil && sec > 1000000000 {
				pendingTS = time.Unix(sec, 0)
			}
			continue
		}
		record(extractCommand(line), pendingTS)
		pendingTS = time.Time{}
	}
}

func parseFish(path string, record func(string, time.Time)) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if len(data) > 2*1024*1024 {
		data = data[len(data)-2*1024*1024:]
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 512*1024)
	var pendingCmd string
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "- cmd:") {
			if pendingCmd != "" {
				record(pendingCmd, time.Time{})
			}
			pendingCmd = extractCommand(strings.TrimSpace(strings.TrimPrefix(line, "- cmd:")))
		} else if strings.HasPrefix(line, "when:") && pendingCmd != "" {
			var ts time.Time
			if sec, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, "when:")), 10, 64); err == nil && sec > 0 {
				ts = time.Unix(sec, 0)
			}
			record(pendingCmd, ts)
			pendingCmd = ""
		}
	}
	if pendingCmd != "" {
		record(pendingCmd, time.Time{})
	}
}

func unmetafyZsh(raw []byte) string {
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		if raw[i] == 0x83 && i+1 < len(raw) {
			i++
			out = append(out, raw[i]^32)
		} else {
			out = append(out, raw[i])
		}
	}
	return string(out)
}

func extractCommand(line string) string {
	fields := strings.Fields(line)
	for _, f := range fields {
		// Skip leading env assignments like FOO=bar
		if strings.Contains(f, "=") && !strings.HasPrefix(f, "=") && !strings.HasPrefix(f, "-") {
			continue
		}
		// Skip wrapper commands
		if f == "sudo" || f == "env" || f == "command" || f == "nohup" || f == "time" {
			continue
		}
		if strings.HasPrefix(f, "-") {
			continue
		}
		// Strip path prefix like ./bin/beaver or /usr/local/bin/node
		base := filepath.Base(f)
		// Strip trailing shell operators
		base = strings.TrimRight(base, ";|&")
		if base == "" || base == "." || base == ".." {
			return ""
		}
		return base
	}
	return ""
}
