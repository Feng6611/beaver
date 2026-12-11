package apply

import (
	"testing"
)

func TestWriteAllowlist(t *testing.T) {
	const brew = "/opt/homebrew/bin/brew"
	const mas = "/opt/homebrew/bin/mas"
	const prefix = "/fixture/.nvm/versions/node/v22.0.0"
	npm := prefix + "/bin/npm"
	managers := Managers{Brew: brew, Mas: mas, NPM: map[string]string{prefix: npm}}
	cases := []struct {
		action string
		argv   []string
		want   bool
	}{
		{"uninstall-unit", []string{brew, "uninstall", "--cask", "example"}, true},
		{"uninstall-unit", []string{brew, "uninstall", "--cask", "example", "--force"}, false},
		{"uninstall-unit", []string{brew, "uninstall", "--cask", "--force"}, false},
		{"upgrade-unit", []string{brew, "upgrade", "--formula", "node@22"}, true},
		{"upgrade-unit", []string{brew, "upgrade", "--formula", "someone/tap/tool"}, false},
		{"upgrade-unit", []string{brew, "install", "--formula", "example"}, false},
		{"restore-unit", []string{brew, "install", "--formula", "example"}, true},
		{"upgrade-unit", []string{"/usr/bin/sudo", brew, "upgrade", "--formula", "example"}, false},
		{"upgrade-unit", []string{mas, "upgrade", "12345"}, true},
		{"upgrade-unit", []string{mas, "upgrade", "0"}, false},
		{"uninstall-unit", []string{npm, "--prefix", prefix, "uninstall", "--global", "@example/pkg"}, true},
		{"uninstall-unit", []string{"/tmp/bin/npm", "--prefix", "/tmp", "uninstall", "--global", "example"}, false},
		{"uninstall-unit", []string{npm, "--prefix", prefix, "uninstall", "--global", "https://example.org"}, false},
		{"restore-unit", []string{npm, "--prefix", prefix, "install", "--global", "@example/pkg@1.2.3"}, true},
		{"restore-unit", []string{npm, "--prefix", prefix, "install", "--global", "example@latest"}, false},
	}
	for _, tc := range cases {
		if got := Allowed(tc.action, tc.argv, managers); got != tc.want {
			t.Errorf("%s %q: got %t", tc.action, tc.argv, got)
		}
	}
}
