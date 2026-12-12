package apply

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Feng6611/beaver/internal/model"
)

var brewName = regexp.MustCompile(`^[a-z0-9][a-z0-9_.+@-]*$`)
var npmName = regexp.MustCompile(`^(@[a-z0-9][a-z0-9._-]*/)?[a-z0-9][a-z0-9._-]*$`)
var npmVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)
var masID = regexp.MustCompile(`^[1-9][0-9]{0,18}$`)

type Managers = model.Managers

func Allowed(action string, argv []string, managers Managers) bool {
	if len(argv) == 0 || !filepath.IsAbs(argv[0]) {
		return false
	}
	switch {
	case argv[0] == managers.Brew && trustedBin(argv[0], "brew"):
		if len(argv) != 4 || (argv[2] != "--formula" && argv[2] != "--cask") || !brewName.MatchString(argv[3]) {
			return false
		}
		return action == "uninstall-unit" && argv[1] == "uninstall" ||
			action == "upgrade-unit" && argv[1] == "upgrade" ||
			action == "restore-unit" && argv[1] == "install"
	case argv[0] == managers.Mas && trustedBin(argv[0], "mas"):
		if action != "upgrade-unit" || len(argv) != 3 || argv[1] != "upgrade" || !masID.MatchString(argv[2]) {
			return false
		}
		_, err := strconv.ParseUint(argv[2], 10, 63)
		return err == nil
	case len(argv) == 6 && argv[1] == "--prefix" && argv[4] == "--global":
		prefix := argv[2]
		if !filepath.IsAbs(prefix) || filepath.Clean(prefix) != prefix || strings.ContainsAny(prefix, ":\x00\r\n") ||
			managers.NPM[prefix] != argv[0] || argv[0] != filepath.Join(prefix, "bin", "npm") {
			return false
		}
		if action == "uninstall-unit" {
			return argv[3] == "uninstall" && npmName.MatchString(argv[5])
		}
		i := strings.LastIndexByte(argv[5], '@')
		return (action == "upgrade-unit" || action == "restore-unit") && argv[3] == "install" &&
			i > 0 && npmName.MatchString(argv[5][:i]) && npmVersion.MatchString(argv[5][i+1:])
	}
	return false
}

func trustedBin(path, name string) bool {
	return slices.Contains([]string{"/opt/homebrew/bin/" + name, "/usr/local/bin/" + name}, path)
}
