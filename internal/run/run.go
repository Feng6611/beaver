// Package run executes read-only queries without shell argument expansion.
// Each query is allowlisted and runs with stdin closed.
package run

import (
	"bytes"
	"context"
	"fmt"
	messages "github.com/Feng6611/beaver/internal/report"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Result struct {
	Stdout, Stderr string
	Err            error
	ExitCode       int
	TimedOut       bool
}
type Runner interface {
	Run(name string, args ...string) Result
}
type OS struct{}

// Shell tracing uses a minimal terminal baseline, never the caller PATH.
const CleanShellPath = "/usr/bin:/bin:/usr/sbin:/sbin"
const TracePathMarker = "__MUSTER_FINAL_PATH__="
const TraceScript = `print -r -- "__MUSTER_FINAL_PATH__=$PATH"`

const VerifyTraceScript = `builtin print -r -- "__MUSTER_FINAL_PATH__=$PATH"
for __muster_name in "$@"; do
  builtin print -r -- "__MUSTER_RESOLUTION__=$__muster_name"
  __muster_kind=$(builtin whence -w -- "$__muster_name") || :
  builtin print -r -- "$__muster_kind"
  builtin whence -v -- "$__muster_name" || :
  if [[ "$__muster_kind" == *": function" ]]; then
    builtin functions -- "$__muster_name" || :
  fi
done
builtin print -r -- "__MUSTER_RESOLUTION_END__"`

var brewToken = regexp.MustCompile(`^[a-z0-9][a-z0-9_.+@-]*$`)

var verifyName = regexp.MustCompile(`^[!-~]{1,255}$`)

func VerificationName(name string) bool {
	return verifyName.MatchString(name) && !strings.Contains(name, "/")
}

var Timeouts = map[string]time.Duration{"brew": 20 * time.Second, "npm": 15 * time.Second, "pkgutil": 5 * time.Second, "zsh": 10 * time.Second, "other": 5 * time.Second}

func Timeout(name string) time.Duration {
	d, ok := Timeouts[name]
	if !ok {
		d = Timeouts["other"]
	}
	key := strings.ToUpper(name)
	if !ok {
		key = "OTHER"
	}
	if v := os.Getenv("BEAVER_TIMEOUT_" + key); v != "" {
		if n, e := time.ParseDuration(v); e == nil && n > 0 {
			return n
		}
		if n, e := time.ParseDuration(v + "s"); e == nil && n > 0 {
			return n
		}
	}
	return d
}
func allowed(n string, a []string) bool {
	if len(a) == 0 {
		return false
	}
	s := strings.Join(a, " ")
	switch n {
	case "brew":
		return slices.Equal(a, []string{"--prefix"}) || slices.Equal(a, []string{"list", "--cask"}) ||
			slices.Equal(a, []string{"outdated", "--json=v2"}) || slices.Equal(a, []string{"info", "--json=v2", "--installed"}) ||
			slices.Equal(a, []string{"trust", "--json=v1"}) ||
			len(a) == 4 && a[0] == "info" && a[1] == "--json=v2" &&
				(a[2] == "--formula" || a[2] == "--cask") && brewToken.MatchString(a[3])
	case "npm":
		return a[0] == "ls" || len(a) == 2 && a[0] == "--prefix" || npmOutdated(a)
	case "mas":
		return slices.Equal(a, []string{"outdated"})
	case "pkgutil":
		// Read-only receipt queries: owner of one file, or one package's info and file list.
		return len(a) == 2 && (a[0] == "--file-info" || a[0] == "--pkg-info" || a[0] == "--files") && !strings.HasPrefix(a[1], "-")
	case "ps":
		return s == "-axo pid=,comm="
	case "launchctl":
		return s == "getenv PATH" // Explicit SPEC 4.1 exception.
	case "plutil":
		return len(a) == 5 && a[0] == "-convert" && a[1] == "xml1" && a[2] == "-o" && a[3] == "-"
	case "zsh":
		if len(a) == 2 && a[0] == "-xlic" && a[1] == TraceScript {
			return true
		}
		if len(a) < 3 || a[0] != "-xlic" || a[1] != VerifyTraceScript || a[2] != "muster" {
			return false
		}
		for _, name := range a[3:] {
			if !VerificationName(name) {
				return false
			}
		}
		return true
	}
	return false
}

func npmOutdated(a []string) bool {
	return len(a) == 5 && a[0] == "--prefix" && filepath.IsAbs(a[1]) && filepath.Clean(a[1]) == a[1] &&
		!strings.ContainsAny(a[1], ":\x00\r\n") && slices.Equal(a[2:], []string{"outdated", "--global", "--json"})
}

// cappedBuffer drains output while retaining a bounded prefix.
type cappedBuffer struct {
	bytes.Buffer
	truncated bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	remaining := 8*1024*1024 - b.Len()
	if len(p) > remaining {
		b.truncated = true
	}
	if remaining > 0 {
		if len(p) > remaining {
			p = p[:remaining]
		}
		_, _ = b.Buffer.Write(p)
	}
	return n, nil
}
func (o OS) Run(name string, args ...string) Result {
	return o.RunContext(context.Background(), name, args...)
}

// ContextRunner is optional; existing Runner implementations remain compatible.
type ContextRunner interface {
	RunContext(context.Context, string, ...string) Result
}

func (OS) RunContext(parent context.Context, name string, args ...string) Result {
	n := filepath.Base(name)
	if !allowed(n, args) {
		return Result{Err: fmt.Errorf(messages.CommandRejected, n)}
	}
	// System tools must not be resolved from the scanned PATH.
	trusted := map[string]string{"ps": "/bin/ps", "launchctl": "/bin/launchctl", "pkgutil": "/usr/sbin/pkgutil", "plutil": "/usr/bin/plutil", "zsh": "/bin/zsh"}
	if fixed, ok := trusted[n]; ok {
		if name != n && name != fixed {
			return Result{Err: fmt.Errorf(messages.CommandRejected, n)}
		}
		name = fixed
	} else if n == "brew" && name != "/opt/homebrew/bin/brew" && name != "/usr/local/bin/brew" {
		return Result{Err: fmt.Errorf(messages.CommandRejected, n)}
	}
	timeout := Timeout(n)
	if n == "zsh" && args[1] == VerifyTraceScript {
		timeout = 10 * time.Second
	}
	if n == "mas" && name != "/opt/homebrew/bin/mas" && name != "/usr/local/bin/mas" ||
		n == "npm" && npmOutdated(args) && name != filepath.Join(args[1], "bin", "npm") {
		return Result{Err: fmt.Errorf(messages.CommandRejected, n)}
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	environment := os.Environ()
	if n == "brew" || n == "npm" && npmOutdated(args) {
		cmd.Env, _ = ManagerEnvironment(name, environment, false)
	} else {
		cmd.Env = commandEnv(n, environment)
	}
	// A nil Stdin connects the child to /dev/null (os/exec contract).
	cmd.Stdin = nil
	cmd.WaitDelay = time.Second
	var out, errout cappedBuffer
	cmd.Stdout = &out
	cmd.Stderr = &errout
	err := cmd.Run()
	if err == nil && (out.truncated || errout.truncated) {
		err = fmt.Errorf("%s", messages.CommandOutputLimit)
	}
	exitCode := -1
	if cmd.ProcessState != nil {
		exitCode = cmd.ProcessState.ExitCode()
	}
	return Result{Stdout: out.String(), Stderr: errout.String(), Err: err, ExitCode: exitCode, TimedOut: ctx.Err() == context.DeadlineExceeded}
}

func commandEnv(name string, parent []string) []string {
	if name != "zsh" {
		return append(append([]string{}, parent...), "HOMEBREW_NO_AUTO_UPDATE=1", "HOMEBREW_NO_ANALYTICS=1", "HOMEBREW_NO_INSTALL_CLEANUP=1", "HOMEBREW_NO_ENV_HINTS=1", "HOMEBREW_NO_SUDO=1")
	}
	env := []string{"PATH=" + CleanShellPath, "SHELL=/bin/zsh", "PS4=+%x:%I> "}
	// Identity and locale locate normal startup files; inherited runtime, PATH,
	// ZDOTDIR, proxy and plugin variables do not participate in the clean probe.
	for _, entry := range parent {
		key, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		switch key {
		case "HOME", "USER", "LOGNAME", "TERM", "LANG", "LC_ALL", "LC_CTYPE":
			env = append(env, entry)
		}
	}
	return env
}
