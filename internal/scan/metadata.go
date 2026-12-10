package scan

import (
	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
	"sort"
)

// Classify once per physical executable, with bounded independent readers.
// Merge metadata back into path-specific facts only on the scan goroutine.
func (s *Scanner) classifyCopies() {
	groups := map[string][]*model.Copy{}
	for _, tool := range s.tools {
		for i := range tool.Copies {
			c := &tool.Copies[i]
			groups[c.RealPath] = append(groups[c.RealPath], c)
		}
	}
	paths := []string{}
	for real := range groups {
		paths = append(paths, real)
	}
	sort.Strings(paths)
	type result struct {
		real     string
		metadata model.Copy
	}
	jobs := make(chan string, len(paths))
	results := make(chan result, len(paths))
	for _, real := range paths {
		jobs <- real
	}
	close(jobs)
	for i := 0; i < 4 && i < len(paths); i++ {
		go func() {
			for real := range jobs {
				c := model.Copy{Path: real, RealPath: real, Channel: "manual", ChannelEvidence: messages.ManualEvidence, UpdateBy: "unknown", TakesWithIt: []string{}}
				s.classify(&c)
				results <- result{real, c}
			}
		}()
	}
	for range paths {
		r := <-results
		m := r.metadata
		for _, c := range groups[r.real] {
			c.Channel = m.Channel
			c.ChannelEvidence = m.ChannelEvidence
			c.OwnerDetail = m.OwnerDetail
			c.Version = m.Version
			c.VersionSource = m.VersionSource
			c.UpdateBy = m.UpdateBy
			c.TakesWithIt = append([]string{}, m.TakesWithIt...)
		}
	}
}
