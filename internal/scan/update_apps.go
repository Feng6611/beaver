package scan

import (
	"path/filepath"
	"strings"

	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
)

func UpdateBundles(c Config) []model.Update {
	s := &Scanner{Config: c}
	out := []model.Update{}
	for _, dir := range []string{"/Applications", filepath.Join(c.Home, "Applications")} {
		apps, _ := c.FS.ReadDir(dir)
		for _, app := range apps {
			if !app.IsDir() || !strings.HasSuffix(app.Name(), ".app") {
				continue
			}
			path := filepath.Join(dir, app.Name())
			info := s.plist(filepath.Join(path, "Contents", "Info.plist"))
			if info["SUFeedURL"] != "" {
				out = append(out, model.Update{Name: strings.TrimSuffix(app.Name(), ".app"), Kind: "sparkle",
					UnitID: "sparkle:" + path, Path: path, Current: info["CFBundleShortVersionString"], Blocked: messages.TODO_SelfUpdating})
			}
		}
	}
	return out
}
