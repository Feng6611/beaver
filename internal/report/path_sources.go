package report

import (
	"sort"
	"strconv"
	"strings"
)

// Compress only consecutive line numbers from the same file; preserve every
// source and keep non-static origin labels intact.
func (p *textRenderer) pathSources(sources []string) (string, bool) {
	files := map[string]map[int]bool{}
	other := map[string]bool{}
	static := false
	for _, s := range sources {
		if strings.Contains(s, " (") {
			static = true
			s = strings.SplitN(s, " (", 2)[0]
		}
		if s == "" || s == "unknown" || s == "inherited" {
			continue
		}
		i := strings.LastIndex(s, ":")
		if i >= 0 {
			if n, err := strconv.Atoi(s[i+1:]); err == nil {
				file := p.home(s[:i])
				if files[file] == nil {
					files[file] = map[int]bool{}
				}
				files[file][n] = true
				continue
			}
		}
		other[p.home(s)] = true
	}
	keys := []string{}
	for f := range files {
		keys = append(keys, f)
	}
	sort.Strings(keys)
	out := []string{}
	for _, file := range keys {
		nums := []int{}
		for n := range files[file] {
			nums = append(nums, n)
		}
		sort.Ints(nums)
		ranges := []string{}
		for i := 0; i < len(nums); i++ {
			start := nums[i]
			end := start
			for i+1 < len(nums) && nums[i+1] == end+1 {
				i++
				end = nums[i]
			}
			r := strconv.Itoa(start)
			if end > start {
				r += "-" + strconv.Itoa(end)
			}
			ranges = append(ranges, r)
		}
		out = append(out, file+":"+strings.Join(ranges, ", "))
	}
	keys = nil
	for s := range other {
		keys = append(keys, s)
	}
	sort.Strings(keys)
	out = append(out, keys...)
	return strings.Join(out, ", "), static
}
