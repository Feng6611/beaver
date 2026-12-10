package scan

import (
	"fmt"
	messages "github.com/Feng6611/muster/internal/report"
	"os"
	"strings"
)

// File access affects reference coverage, not command-source completion.
func (s *Scanner) accessError(p string, e error) {
	if e == nil || os.IsNotExist(e) {
		return
	}
	s.accessMu.Lock()
	defer s.accessMu.Unlock()
	if os.IsPermission(e) {
		if s.denied == nil {
			s.denied = map[string]bool{}
		}
		s.denied[p] = true
	} else {
		if s.unavailable == nil {
			s.unavailable = map[string]bool{}
		}
		s.unavailable[p] = true
	}
}
func (s *Scanner) skipPrivacy(p string) bool {
	root := s.Home + "/Library/Application Support/"
	rel := strings.TrimPrefix(p, root)
	if rel == p {
		return false
	}
	for _, name := range []string{"AddressBook", "CallHistoryDB", "CallHistoryTransactions", "FaceTime", "com.apple.TCC", "CloudDocs", "DifferentialPrivacy", "FileProvider", "Knowledge", "com.apple.avfoundation/Frecents", "com.apple.sharedfilelist"} {
		if rel == name || strings.HasPrefix(rel, name+"/") {
			s.accessMu.Lock()
			if s.excluded == nil {
				s.excluded = map[string]bool{}
			}
			s.excluded[p] = true
			s.accessMu.Unlock()
			return true
		}
	}
	return false
}
func (s *Scanner) finalizeCoverage() {
	checked := []string{}
	for _, p := range s.report.ReferencesChecked {
		if !s.denied[p] && !s.unavailable[p] && !s.excluded[p] {
			checked = append(checked, p)
		}
	}
	s.report.ReferencesChecked = checked
	if n := len(s.denied); n > 0 {
		s.report.ReferencesNotChecked = append(s.report.ReferencesNotChecked, fmt.Sprintf(messages.PermissionDeniedSummary, n))
	}
	if n := len(s.unavailable); n > 0 {
		s.report.ReferencesNotChecked = append(s.report.ReferencesNotChecked, fmt.Sprintf(messages.UnavailableSummary, n))
	}
	if n := len(s.excluded); n > 0 {
		s.report.ReferencesNotChecked = append(s.report.ReferencesNotChecked, fmt.Sprintf(messages.PrivacyExcludedSummary, n))
	}
}
