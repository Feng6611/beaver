package run

import (
	"strings"
	"testing"
	"time"
)

func TestAllowlist(t *testing.T) {
	for _, tt := range []struct {
		n  string
		a  []string
		ok bool
	}{{"node", []string{"--version"}, false}, {"brew", []string{"upgrade"}, false}, {"npm", []string{"install"}, false}, {"brew", []string{"uses", "--installed", "python"}, false}, {"pkgutil", []string{"--file-info", "/x"}, true}, {"pkgutil", []string{"--pkg-info", "org.nodejs.node.pkg"}, true}, {"pkgutil", []string{"--files", "org.nodejs.node.pkg"}, true}, {"pkgutil", []string{"--forget", "org.nodejs.node.pkg"}, false}, {"pkgutil", []string{"--files", "--volume"}, false}, {"plutil", []string{"-convert", "xml1", "/x"}, false}, {"zsh", []string{"-c", "rm x"}, false}, {"launchctl", []string{"getenv", "PATH"}, true}} {
		if allowed(tt.n, tt.a) != tt.ok {
			t.Fatal(tt)
		}
	}
}
func TestTimeouts(t *testing.T) {
	for n, w := range map[string]time.Duration{"brew": 20 * time.Second, "npm": 15 * time.Second, "pkgutil": 5 * time.Second, "zsh": 10 * time.Second, "ps": 5 * time.Second} {
		if Timeout(n) != w {
			t.Fatal(n)
		}
	}
	t.Setenv("BEAVER_TIMEOUT_BREW", "2")
	if Timeout("brew") != 2*time.Second {
		t.Fatal("override")
	}
	t.Setenv("BEAVER_TIMEOUT_BREW", "-1")
	if Timeout("brew") != 20*time.Second {
		t.Fatal("negative timeout")
	}
}
func TestRejectedExecution(t *testing.T) {
	if (OS{}).Run("node", "--version").Err == nil {
		t.Fatal("executed scanned program")
	}
}

func TestSpoofedSystemToolRejected(t *testing.T) {
	if (OS{}).Run("/tmp/ps", "-axo", "pid=,comm=").Err == nil {
		t.Fatal("untrusted executable accepted")
	}
}
func TestCaptureLimit(t *testing.T) {
	var b cappedBuffer
	p := make([]byte, 9*1024*1024)
	n, e := b.Write(p)
	if e != nil || n != len(p) || !b.truncated || b.Len() != 8*1024*1024 {
		t.Fatal("capture limit not enforced")
	}
}

func TestShellTraceUsesCleanEnvironment(t *testing.T) {
	parent := []string{"HOME=/fixture/home", "USER=fixture", "LOGNAME=fixture", "PATH=/inherited/bin", "NVM_DIR=/inherited/nvm", "ZDOTDIR=/inherited/config", "PYTHONPATH=/inherited/python", "LANG=en_US.UTF-8", "TERM=xterm-256color", "SHELL=/malicious/shell"}
	env := commandEnv("zsh", parent)
	values := map[string]string{}
	for _, entry := range env {
		key, value, _ := strings.Cut(entry, "=")
		if _, duplicate := values[key]; duplicate {
			t.Fatal("duplicate environment key", key)
		}
		values[key] = value
	}
	if values["PATH"] != CleanShellPath || values["HOME"] != "/fixture/home" || values["SHELL"] != "/bin/zsh" || values["PS4"] != "+%x:%I> " {
		t.Fatal(values)
	}
	for _, key := range []string{"NVM_DIR", "ZDOTDIR", "PYTHONPATH"} {
		if _, ok := values[key]; ok {
			t.Fatal("inherited non-identity state", key)
		}
	}
	if !allowed("zsh", []string{"-xlic", TraceScript}) || allowed("zsh", []string{"-xlic", "echo arbitrary"}) {
		t.Fatal("trace command allowlist")
	}
}

func TestLegacyMusterTimeoutIsNotAccepted(t *testing.T) {
	t.Setenv("BEAVER_TIMEOUT_BREW", "")
	t.Setenv("MUSTER_TIMEOUT_BREW", "1ms")
	if got := Timeout("brew"); got != Timeouts["brew"] {
		t.Fatalf("legacy variable changed timeout: %v", got)
	}
}
