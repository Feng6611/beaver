package workflow

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// UsageStats captures read-only CLI usage frequency and recency from shell history.
type UsageStats struct {
	Count        int
	LastUsed     time.Time
	Sources      []string
	EntriesAfter map[string]int
}

// ReadShellUsage parses ~/.zsh_history, ~/.bash_history, and fish_history (read-only)
// to estimate CLI usage frequency and last-used time without executing any binaries.
func ReadShellUsage(home string) map[string]UsageStats {
	stats := map[string]UsageStats{}
	if home == "" {
		return stats
	}
	source := "zsh"
	totals := map[string]int{}
	now := time.Now()
	record := func(cmd string, ts time.Time) {
		totals[source]++
		if cmd == "" {
			return
		}
		if ts.After(now) {
			ts = time.Time{}
		}
		s := stats[cmd]
		s.Count++
		if s.EntriesAfter == nil {
			s.EntriesAfter = map[string]int{}
		}
		s.EntriesAfter[source] = totals[source]
		if ts.After(s.LastUsed) {
			s.LastUsed = ts
		}
		if len(s.Sources) == 0 || s.Sources[len(s.Sources)-1] != source {
			s.Sources = append(s.Sources, source)
		}
		stats[cmd] = s
	}

	parseZsh(filepath.Join(home, ".zsh_history"), record)
	source = "bash"
	parseBash(filepath.Join(home, ".bash_history"), record)
	source = "fish"
	parseFish(filepath.Join(home, ".local", "share", "fish", "fish_history"), record)
	for _, u := range stats {
		for src, pos := range u.EntriesAfter {
			u.EntriesAfter[src] = totals[src] - pos
		}
	}
	return stats
}

func parseZsh(path string, record func(string, time.Time)) {
	data := historyTail(path)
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
	data := historyTail(path)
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
	data := historyTail(path)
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

// Read only a bounded tail. Discard the first partial line after seeking.
func historyTail(path string) []byte {
	const limit = 2 << 20
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	if info.Size() > limit {
		if _, err = f.Seek(-limit, io.SeekEnd); err != nil {
			return nil
		}
	}
	data, err := io.ReadAll(io.LimitReader(f, limit))
	if err != nil {
		return nil
	}
	if info.Size() > limit {
		_, data, _ = bytes.Cut(data, []byte("\n"))
	}
	return data
}

var assignment = regexp.MustCompile("^[a-zA-Z_][a-zA-Z0-9_]*=[^[:space:]'\"\x60$]*$")
var simpleCommand = regexp.MustCompile("^[a-zA-Z0-9_][a-zA-Z0-9_.+@-]*$")

// Only count simple invocations. Avoid treating wrapper arguments or shell
// expressions as command names. No arguments or history lines are retained.
func extractCommand(line string) string {
	for _, f := range strings.Fields(line) {
		if assignment.MatchString(f) {
			continue
		}
		switch f {
		case "sudo", "env", "command", "nohup", "time":
			continue
		}
		if strings.HasPrefix(f, "-") || strings.ContainsAny(f, "$'\"\x60") {
			return ""
		}
		base := filepath.Base(strings.TrimRight(f, ";|&"))
		if simpleCommand.MatchString(base) {
			return base
		}
		return ""
	}
	return ""
}
