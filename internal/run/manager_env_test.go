package run

import (
	"slices"
	"strings"
	"testing"
)

func TestBrewEnvironmentPreservesNetworkSettings(t *testing.T) {
	keys := []string{
		"HOMEBREW_BOTTLE_DOMAIN", "HOMEBREW_API_DOMAIN", "HOMEBREW_ARTIFACT_DOMAIN",
		"HOMEBREW_BREW_GIT_REMOTE", "HOMEBREW_CORE_GIT_REMOTE", "HOMEBREW_PIP_INDEX_URL", "HOMEBREW_GITHUB_API_TOKEN",
		"http_proxy", "https_proxy", "all_proxy", "no_proxy", "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY",
	}
	parent := []string{"HOME=/fixture", "PATH=/untrusted", "HOMEBREW_CACHE=/custom", "HOMEBREW_NO_SUDO=0", "HOMEBREW_NO_REQUIRE_TAP_TRUST=1"}
	for _, key := range keys {
		parent = append(parent, key+"=fixture="+key)
	}
	for _, writable := range []bool{false, true} {
		env, network := ManagerEnvironment("/opt/homebrew/bin/brew", parent, writable)
		for _, key := range keys {
			if !slices.Contains(env, key+"=fixture="+key) || !slices.Contains(network, "fixture="+key) {
				t.Errorf("writable=%v: %s was lost or unavailable for redaction", writable, key)
			}
		}
		for _, key := range []string{"HOMEBREW_CACHE=", "HOMEBREW_NO_SUDO=0", "HOMEBREW_NO_REQUIRE_TAP_TRUST=", "PATH=/untrusted"} {
			if slices.ContainsFunc(env, func(entry string) bool { return strings.HasPrefix(entry, key) }) {
				t.Errorf("writable=%v: inherited %s", writable, key)
			}
		}
		if !slices.Contains(env, "HOMEBREW_NO_SUDO=1") || !slices.Contains(env, "HOMEBREW_NO_AUTO_UPDATE=1") ||
			slices.Contains(env, "HOMEBREW_NO_INSTALL_UPGRADE=1") != writable {
			t.Errorf("writable=%v: fixed Homebrew protections changed", writable)
		}
	}
}

func TestNpmEnvironmentPreservesConfigAndEnforcesScriptPolicy(t *testing.T) {
	parent := []string{
		"HOME=/fixture", "https_proxy=https://proxy.invalid", "HOMEBREW_GITHUB_API_TOKEN=fixture-secret",
		"NPM_CONFIG_USERCONFIG=/fixture/custom/user.npmrc", "npm_config_globalconfig=/fixture/custom/global.npmrc",
		"npm_config_ignore_scripts=false", "NPM_CONFIG_IGNORE_SCRIPTS=false", "NPM_CONFIG_CACHE=/custom",
	}
	for _, writable := range []bool{false, true} {
		env, network := ManagerEnvironment("/fixture/nvm/bin/npm", parent, writable)
		for _, expected := range []string{
			"HOME=/fixture", "PATH=/fixture/nvm/bin:" + CleanShellPath, "https_proxy=https://proxy.invalid",
			"NPM_CONFIG_USERCONFIG=/fixture/custom/user.npmrc", "npm_config_globalconfig=/fixture/custom/global.npmrc",
			"NPM_CONFIG_IGNORE_SCRIPTS=true",
		} {
			if !slices.Contains(env, expected) {
				t.Errorf("writable=%v: missing fixture value %s", writable, expected)
			}
		}
		for _, forbidden := range []string{"HOMEBREW_GITHUB_API_TOKEN=", "NPM_CONFIG_CACHE=", "npm_config_ignore_scripts=", "NPM_CONFIG_IGNORE_SCRIPTS=false"} {
			if slices.ContainsFunc(env, func(entry string) bool { return strings.HasPrefix(entry, forbidden) }) {
				t.Errorf("writable=%v: inherited %s", writable, forbidden)
			}
		}
		if !slices.Equal(network, []string{"https://proxy.invalid"}) {
			t.Errorf("writable=%v: wrong redaction inputs", writable)
		}
	}
	defaults, _ := ManagerEnvironment("/fixture/nvm/bin/npm", []string{"HOME=/fixture"}, true)
	for _, entry := range defaults {
		key, _, _ := strings.Cut(strings.ToUpper(entry), "=")
		if key == "NPM_CONFIG_USERCONFIG" || key == "NPM_CONFIG_GLOBALCONFIG" || key == "NPM_CONFIG_CACHE" {
			t.Errorf("overrode npm's default %s", key)
		}
	}
}
