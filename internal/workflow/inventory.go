package workflow

import (
	"bytes"
	"context"
	"encoding/gob"
	"github.com/Feng6611/beaver/internal/scan"
	"sort"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
)

// List returns a detached projection; modifying it cannot alter the snapshot.
func (s Snapshot) List(opts ListOptions) (model.Report, error) {
	var buffer bytes.Buffer
	if err := gob.NewEncoder(&buffer).Encode(s.Report); err != nil {
		return model.Report{}, err
	}
	var r model.Report
	if err := gob.NewDecoder(&buffer).Decode(&r); err != nil {
		return model.Report{}, err
	}
	filtered := make([]model.Tool, 0, len(r.Tools))
	for _, t := range r.Tools {
		if opts.Query != "" && !strings.Contains(strings.ToLower(t.Name), strings.ToLower(opts.Query)) {
			continue
		}
		if opts.Source != "" && !strings.EqualFold(opts.Source, "all") {
			copies := make([]model.Copy, 0, len(t.Copies))
			for _, c := range t.Copies {
				if strings.EqualFold(c.Channel, opts.Source) {
					copies = append(copies, c)
				}
			}
			if len(copies) == 0 {
				continue
			}
			t.Copies = copies
		}
		if !opts.All && len(t.Copies) > 1 {
			sort.SliceStable(t.Copies, func(i, j int) bool {
				a, b := t.Copies[i], t.Copies[j]
				if a.OnPath != b.OnPath {
					return a.OnPath
				}
				if a.OnPath && a.PathIndex != b.PathIndex {
					return a.PathIndex < b.PathIndex
				}
				if (a.Resolution == "active") != (b.Resolution == "active") {
					return a.Resolution == "active"
				}
				return a.Path < b.Path
			})
			t.Copies = t.Copies[:1]
		}
		filtered = append(filtered, t)
	}
	r.Tools = filtered
	return r, nil
}

// Why returns a detached report containing only the requested command.
func (s Snapshot) Why(opts WhyOptions) (model.Report, error) {
	r, err := s.List(ListOptions{All: true})
	if err != nil {
		return model.Report{}, err
	}
	tools := make([]model.Tool, 0, 1)
	for _, t := range r.Tools {
		if t.Name == opts.Name {
			if !opts.All {
				copies := make([]model.Copy, 0, len(t.Copies))
				for _, c := range t.Copies {
					if c.OnPath && c.Level != "app-bundled" {
						copies = append(copies, c)
					}
				}
				t.Copies = copies
			}
			tools = append(tools, t)
		}
	}
	r.Tools = tools
	return r, nil
}

// Full details include application trees omitted from the initial inventory.
// Shell tracing remains opt-in independently of the discovery scope.
func (s Service) Why(ctx context.Context, snapshot Snapshot, opts WhyOptions) (model.Report, error) {
	if err := ctx.Err(); err != nil {
		return model.Report{}, err
	}
	if opts.TraceShell || opts.All && s.Config.FS != nil && s.Config.Runner != nil {
		cfg := s.Config
		cfg.Why = opts.Name
		cfg.TraceShell = opts.TraceShell
		snapshot.Report = scan.Scan(cfg)
		if err := ctx.Err(); err != nil {
			return model.Report{}, err
		}
	}
	return snapshot.Why(opts)
}
