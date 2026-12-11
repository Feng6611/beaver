package scan

import (
	"fmt"
	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
	"path/filepath"
	"regexp"
	"strings"
)

var pythonInterpreterName = regexp.MustCompile(`^python([0-9]+(\.[0-9]+)*)?$`)

func pythonScriptInterpreter(header []byte) string {
	line := strings.SplitN(string(header), "\n", 2)[0]
	if !strings.HasPrefix(line, "#!") {
		return ""
	}
	fields := strings.Fields(strings.TrimSpace(strings.TrimPrefix(line, "#!")))
	if len(fields) == 0 {
		return ""
	}
	p := fields[0]
	// env-based shebangs do not identify a fixed interpreter path.
	if !filepath.IsAbs(p) || !pythonInterpreterName.MatchString(filepath.Base(p)) {
		return ""
	}
	return p
}
func (s *Scanner) classifyPipScript(c *model.Copy) {
	if c.Channel != "manual" || strings.HasPrefix(c.RealPath, "/Library/Frameworks/Python.framework/Versions/") {
		return
	}
	header, e := s.FS.ReadHead(c.RealPath, 4096)
	s.accessError(c.RealPath, e)
	if e != nil {
		return
	}
	interpreter := pythonScriptInterpreter(header)
	if interpreter == "" {
		return
	}
	receipt := s.pkgReceipt(c.RealPath)
	if receipt["pkgid"] != "" {
		c.Channel = "pkg"
		c.OwnerDetail = receipt["pkgid"]
		c.ChannelEvidence = messages.PkgEvidencePrefix + receipt["pkgid"] + " v" + normalizedVersion(receipt["pkg-version"])
		version(c, receipt["pkg-version"], messages.PkgVersionSource)
		return
	}
	if receipt["_lookup_failed"] != "" {
		return
	}
	c.Channel = "pip-script"
	c.OwnerDetail = interpreter
	c.UpdateBy = "pip"
	c.ChannelEvidence = fmt.Sprintf(messages.PipScriptEvidence, interpreter)
}
