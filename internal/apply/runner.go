package apply

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	messages "github.com/Feng6611/muster/internal/report"
	"github.com/Feng6611/muster/internal/run"
)

type Writer interface {
	WriteCommand(argv []string) run.Result
}

type osWriter struct{}

func (osWriter) WriteCommand(argv []string) run.Result {
	if filepath.Base(argv[0]) == "mas" {
		return run.Result{Err: errors.New(messages.TODO_MasPrivileges)}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	path := run.CleanShellPath
	cmd.Env = []string{"HOMEBREW_NO_AUTO_UPDATE=1", "HOMEBREW_NO_INSTALL_CLEANUP=1", "HOMEBREW_NO_ENV_HINTS=1", "HOMEBREW_NO_ANALYTICS=1",
		"HOMEBREW_NO_SUDO=1", "HOMEBREW_NO_INSTALLED_DEPENDENTS_CHECK=1", "HOMEBREW_NO_INSTALL_UPGRADE=1",
		"HOMEBREW_CACHE=" + filepath.Join(os.Getenv("HOME"), "Library", "Caches", "muster", "homebrew")}
	if filepath.Base(argv[0]) == "npm" {
		path = filepath.Dir(argv[0]) + ":" + path
		cmd.Env = append(cmd.Env, "NPM_CONFIG_IGNORE_SCRIPTS=true", "NPM_CONFIG_USERCONFIG=/dev/null", "NPM_CONFIG_GLOBALCONFIG=/dev/null", "NPM_CONFIG_LOGS_MAX=0",
			"NPM_CONFIG_UPDATE_NOTIFIER=false", "NPM_CONFIG_CACHE="+filepath.Join(os.Getenv("HOME"), "Library", "Caches", "muster", "npm"))
	}
	cmd.Env = append(cmd.Env, "PATH="+path)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "XDG_CONFIG_HOME", "HOME", "USER", "LOGNAME", "LANG", "LC_ALL", "LC_CTYPE", "TMPDIR":
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.WaitDelay = time.Second
	var stdout, stderr tail
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return run.Result{Stdout: stdout.String(), Stderr: stderr.String(), Err: err, TimedOut: ctx.Err() == context.DeadlineExceeded}
}

const tailSize = 4096

type tail struct{ bytes.Buffer }

func (t *tail) Write(data []byte) (int, error) {
	if len(data) >= tailSize {
		t.Reset()
		t.Buffer.Write(data[len(data)-tailSize:])
	} else {
		if overflow := t.Len() + len(data) - tailSize; overflow > 0 {
			t.Next(overflow)
		}
		t.Buffer.Write(data)
	}
	return len(data), nil
}
