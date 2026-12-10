package run

import (
	"testing"
	"time"
)

func TestAllowlist(t *testing.T) {
	for _, tt := range []struct {
		n  string
		a  []string
		ok bool
	}{{"node", []string{"--version"}, false}, {"brew", []string{"upgrade"}, false}, {"npm", []string{"install"}, false}, {"brew", []string{"uses", "--installed", "python"}, false}, {"pkgutil", []string{"--file-info", "/x"}, true}, {"plutil", []string{"-convert", "xml1", "/x"}, false}, {"zsh", []string{"-c", "rm x"}, false}, {"launchctl", []string{"getenv", "PATH"}, true}} {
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
	t.Setenv("MUSTER_TIMEOUT_BREW", "2")
	if Timeout("brew") != 2*time.Second {
		t.Fatal("override")
	}
	t.Setenv("MUSTER_TIMEOUT_BREW", "-1")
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
