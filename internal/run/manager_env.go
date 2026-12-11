package run

import (
	"path/filepath"
	"strings"
)

// ManagerEnvironment keeps registry discovery and execution on the same
// installation and network configuration. Network values are returned
// separately for redacting installer output before it enters the journal.
func ManagerEnvironment(executable string, parent []string, writable bool) (env, networkValues []string) {
	manager := filepath.Base(executable)
	path := CleanShellPath
	if manager == "npm" {
		path = filepath.Dir(executable) + ":" + path
	}
	env = []string{"PATH=" + path}
	for _, entry := range parent {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		switch key {
		case "XDG_CONFIG_HOME", "HOME", "USER", "LOGNAME", "LANG", "LC_ALL", "LC_CTYPE", "TMPDIR":
			env = append(env, entry)
			continue
		}
		switch strings.ToUpper(key) {
		case "NPM_CONFIG_USERCONFIG", "NPM_CONFIG_GLOBALCONFIG":
			if manager == "npm" {
				env = append(env, entry)
			}
			continue
		}
		if managerNetworkVariable(manager, key) {
			env = append(env, entry)
			if value != "" {
				networkValues = append(networkValues, value)
			}
		}
	}
	switch manager {
	case "brew":
		env = append(env, "HOMEBREW_NO_AUTO_UPDATE=1", "HOMEBREW_NO_INSTALL_CLEANUP=1",
			"HOMEBREW_NO_ENV_HINTS=1", "HOMEBREW_NO_ANALYTICS=1", "HOMEBREW_NO_SUDO=1")
		if writable {
			env = append(env, "HOMEBREW_NO_INSTALLED_DEPENDENTS_CHECK=1", "HOMEBREW_NO_INSTALL_UPGRADE=1")
		}
	case "npm":
		env = append(env, "NPM_CONFIG_IGNORE_SCRIPTS=true", "NPM_CONFIG_LOGS_MAX=0", "NPM_CONFIG_UPDATE_NOTIFIER=false")
	}
	return env, networkValues
}

func managerNetworkVariable(manager, key string) bool {
	switch key {
	case "http_proxy", "https_proxy", "all_proxy", "no_proxy", "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY":
		return true
	case "HOMEBREW_BOTTLE_DOMAIN", "HOMEBREW_API_DOMAIN", "HOMEBREW_ARTIFACT_DOMAIN", "HOMEBREW_BREW_GIT_REMOTE",
		"HOMEBREW_CORE_GIT_REMOTE", "HOMEBREW_PIP_INDEX_URL", "HOMEBREW_GITHUB_API_TOKEN":
		return manager == "brew"
	default:
		return false
	}
}
