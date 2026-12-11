package apply

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
	env, values := run.ManagerEnvironment(argv[0], os.Environ(), true)
	cmd.Env = env
	cmd.WaitDelay = time.Second
	capture := newManagerCapture(values)
	stdout, stderr := capture.tail(), capture.tail()
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err := cmd.Run()
	return run.Result{Stdout: capture.clean(stdout), Stderr: capture.clean(stderr), Err: err, TimedOut: ctx.Err() == context.DeadlineExceeded}
}

const tailSize = 4096

type managerCapture struct {
	limit int
	mask  *strings.Replacer
}

func newManagerCapture(values []string) managerCapture {
	secrets := slices.Clone(values)
	for _, value := range values {
		// A manager can print the authentication portion separately from the URL.
		location := value
		if !strings.Contains(location, "://") && strings.Contains(location, "@") {
			location = "http://" + location
		}
		u, err := url.Parse(location)
		if err != nil || u.User == nil {
			continue
		}
		encodedUser, encodedPassword, _ := strings.Cut(u.User.String(), ":")
		secrets = append(secrets, u.User.String(), u.User.Username(), encodedUser)
		if password, ok := u.User.Password(); ok {
			secrets = append(secrets, password, encodedPassword)
		}
	}
	slices.SortFunc(secrets, func(a, b string) int { return len(b) - len(a) })
	pairs := make([]string, 0, 2*len(secrets))
	limit := tailSize
	for _, secret := range secrets {
		if secret != "" {
			pairs = append(pairs, secret, strings.Repeat("*", len(secret)))
			limit = max(limit, tailSize+len(secret))
		}
	}
	return managerCapture{limit: limit, mask: strings.NewReplacer(pairs...)}
}

func (c managerCapture) tail() *tail { return &tail{limit: c.limit} }

func (c managerCapture) clean(t *tail) string {
	// Match before cropping. The extra context covers credentials that start
	// before the final tail, and length-preserving masks keep that cut stable.
	masked := c.mask.Replace(t.String())
	return masked[max(0, len(masked)-tailSize):]
}

type tail struct {
	bytes.Buffer
	limit int
}

func (t *tail) Write(data []byte) (int, error) {
	if len(data) >= t.limit {
		t.Reset()
		t.Buffer.Write(data[len(data)-t.limit:])
	} else {
		if overflow := t.Len() + len(data) - t.limit; overflow > 0 {
			t.Next(overflow)
		}
		t.Buffer.Write(data)
	}
	return len(data), nil
}
