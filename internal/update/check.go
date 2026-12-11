// Package update queries the original managers and caches version observations.
package update

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Feng6611/muster/internal/apply"
	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
	"github.com/Feng6611/muster/internal/rules"
	"github.com/Feng6611/muster/internal/scan"
)

type Result struct {
	Schema         int            `json:"schema"`
	Status         string         `json:"scan_status"`
	Updates        []model.Update `json:"updates"`
	SkippedSources []string       `json:"skipped_sources"`
}

type cacheEntry struct {
	Time    time.Time      `json:"time"`
	Updates []model.Update `json:"updates"`
}

type cache struct {
	Schema  int                   `json:"schema"`
	Sources map[string]cacheEntry `json:"sources"`
}

type job struct {
	key, managerCache string
	ttl               time.Duration
	check             func() ([]model.Update, bool)
}

func jobsFor(c scan.Config, managers model.Managers) []job {
	var jobs []job
	if managers.Brew != "" {
		jobs = append(jobs, job{"brew:" + managers.Brew, "homebrew", 15 * time.Minute,
			func() ([]model.Update, bool) { return brew(c.Runner, managers.Brew) }})
	}
	if managers.Mas != "" {
		jobs = append(jobs, job{"mas:" + managers.Mas, "", 15 * time.Minute,
			func() ([]model.Update, bool) { return mas(c.Runner, managers.Mas) }})
	}
	for prefix, executable := range managers.NPM {
		jobs = append(jobs, job{"npm:" + prefix, "npm", 6 * time.Hour,
			func() ([]model.Update, bool) { return npm(c.Runner, executable, prefix) }})
	}
	slices.SortFunc(jobs, func(a, b job) int { return strings.Compare(a.key, b.key) })
	return jobs
}

// Check uses the cache only for display and planning. Mutating callers request
// a live observation, including again immediately before each action.
func Check(cfg scan.Config, engine apply.Engine, r model.Report, managers model.Managers, live, persist bool, source string) (Result, error) {
	result := Result{Schema: 1, Status: r.ScanStatus, Updates: []model.Update{}, SkippedSources: append([]string{}, r.SkippedSources...)}
	data, cacheErr := engine.ReadUpdateCache()
	if errors.Is(cacheErr, fs.ErrNotExist) {
		cacheErr = nil
	}
	current := cache{}
	_ = json.Unmarshal(data, &current)
	if current.Schema != 1 || current.Sources == nil {
		current = cache{1, map[string]cacheEntry{}}
	}
	now := time.Now()
	if engine.Now != nil {
		now = engine.Now()
	}
	jobs := jobsFor(cfg, managers)
	type outcome struct {
		updates []model.Update
		ok      bool
		fresh   bool
	}
	outcomes := make([]outcome, len(jobs))
	var wg sync.WaitGroup
	workers := make(chan struct{}, 4)
	for i, j := range jobs {
		if source != "" && j.key != source {
			continue
		}
		entry, found := current.Sources[j.key]
		if !live && found && entry.Time.Add(j.ttl).After(now) && !entry.Time.After(now) {
			outcomes[i] = outcome{entry.Updates, true, false}
			continue
		}
		wg.Go(func() {
			workers <- struct{}{}
			defer func() { <-workers }()
			if j.managerCache != "" {
				if err := engine.CheckManagerCache(j.managerCache); err != nil {
					return
				}
			}
			updates, ok := j.check()
			outcomes[i] = outcome{updates, ok, ok}
		})
	}
	wg.Wait()
	dirty := false
	for i, j := range jobs {
		if source != "" && j.key != source {
			continue
		}
		outcome := outcomes[i]
		if !outcome.ok {
			result.Status = "partial"
			result.SkippedSources = append(result.SkippedSources, j.key)
		}
		if outcome.fresh {
			dirty = true
			current.Sources[j.key] = cacheEntry{now, outcome.updates}
		}
		result.Updates = append(result.Updates, outcome.updates...)
	}
	if source == "" || strings.HasPrefix(source, "brew:") {
		bundles := scan.UpdateBundles(cfg)
		for i, u := range result.Updates {
			if u.Kind != "brew-cask" {
				continue
			}
			if u.Blocked == "" && !installedCaskSafe(cfg, managers.Brew, u.Name) {
				result.Updates[i].Blocked = messages.TODO_CaskInstaller
			}
			for _, bundle := range bundles {
				if result.Updates[i].Blocked != messages.TapUntrusted && (u.Path == bundle.Path || strings.EqualFold(u.Name, bundle.Name)) {
					result.Updates[i].Blocked = messages.TODO_SelfUpdating
					break
				}
			}
		}
		if source == "" {
			for _, bundle := range bundles {
				if !slices.ContainsFunc(result.Updates, func(u model.Update) bool {
					return u.Kind == "brew-cask" && (u.Path == bundle.Path || strings.EqualFold(u.Name, bundle.Name))
				}) {
					result.Updates = append(result.Updates, bundle)
				}
			}
		}
	}
	if source == "" {
		for _, u := range r.Units {
			if u.Kind == "nvm-node" {
				result.Updates = append(result.Updates, model.Update{Name: u.OwnerDetail, UnitID: u.ID, Path: u.Root, Current: strings.TrimPrefix(u.OwnerDetail, "v"), Kind: u.Kind, Blocked: messages.TODO_NvmUpdate})
			}
		}
	}
	seen := map[string]bool{}
	for i, u := range result.Updates {
		if seen[u.UnitID] {
			result.Updates[i].Blocked = messages.TODO_UnverifiedUpdate
			for k := range i {
				if result.Updates[k].UnitID == u.UnitID {
					result.Updates[k].Blocked = messages.TODO_UnverifiedUpdate
					result.Updates[k].Selected = false
				}
			}
		}
		seen[u.UnitID] = true
		result.Updates[i] = rules.EvaluateUpdate(result.Updates[i], r)
		if result.Updates[i].Blocked == "" {
			action, ok := rules.UpgradeAction(result.Updates[i], r, managers, true)
			if !ok || !apply.Allowed(action.Action, action.Argv, managers) {
				result.Updates[i].Blocked = messages.TODO_UnverifiedUpdate
				result.Updates[i].Selected = false
			}
		}
	}
	slices.SortStableFunc(result.Updates, func(a, b model.Update) int {
		return strings.Compare(Group(a)+a.Name+a.UnitID, Group(b)+b.Name+b.UnitID)
	})
	if persist && dirty && cacheErr == nil {
		encoded, err := json.Marshal(current)
		if err == nil {
			_, err = engine.Apply(model.Action{Action: "cache-outdated", Path: filepath.Join(cfg.Home, "Library", "Caches", "muster", "outdated.json"),
				Evidence: string(data), Data: encoded}, nil, nil)
		}
		if !errors.Is(err, apply.ErrChanged) { // A concurrent successful refresh won.
			cacheErr = err
		}
	}
	return result, cacheErr
}

func Group(u model.Update) string {
	if u.Blocked != "" {
		return "3"
	}
	if u.Change == "major" {
		return "2"
	}
	return "1"
}

func Source(u model.Update, m model.Managers) string {
	switch u.Kind {
	case "brew-formula", "brew-cask":
		return "brew:" + m.Brew
	case "npm-global":
		return "npm:" + u.Scope
	case "mas":
		return "mas:" + m.Mas
	}
	return ""
}
