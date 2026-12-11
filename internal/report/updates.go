package report

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Feng6611/muster/internal/model"
)

type UpdateTextOptions struct {
	Choosing, TTY, Partial                    bool
	HiddenDependencies, HiddenUnknownInstalls int
	NvmVersions, NvmHelpers, SkippedSources   []string
}

// WriteUpdates renders the numbered entries in their selection order.
func WriteUpdates(w io.Writer, rows []model.Update, opts UpdateTextOptions) error {
	_, noColor := os.LookupEnv("NO_COLOR")
	p := &textRenderer{color: opts.TTY && !noColor}
	title := UpdateTitle
	if opts.Partial {
		title += " · " + PartialBadge
	}
	fmt.Fprintln(p, title)
	npmCounts := map[string]int{}
	for _, row := range rows {
		if row.Kind == "npm-global" {
			npmCounts[row.Name]++
		}
	}
	sources := make([]string, len(rows))
	nameWidth, sourceWidth, selectable := 0, channelWidth(), 0
	for i, row := range rows {
		nameWidth = max(nameWidth, utf8.RuneCountInString(row.Name))
		source := channel(row.Kind)
		switch {
		case row.Kind == "sparkle":
			source = TODO_ChannelApp
		case row.Kind == "npm-global" && npmCounts[row.Name] > 1:
			version := SafeText(row.NodeVersion)
			if version == "" {
				version = UnknownVersion
			}
			source = fmt.Sprintf(TODO_NpmNodeChannel, source, version)
		}
		sources[i] = source
		sourceWidth = max(sourceWidth, utf8.RuneCountInString(source))
		if row.Blocked == "" {
			selectable++
		}
	}
	numberWidth := len(strconv.Itoa(selectable))
	number := 0
	headings := []string{"✓ " + TODO_UpdatesEligible, "! " + TODO_UpdatesMajor, "◆ " + SectionUpdatesBlocked}
	for i, row := range rows {
		group := row.Group()
		if i == 0 || group != rows[i-1].Group() {
			fmt.Fprintln(p, "  "+headings[group])
		}
		status := "·"
		if opts.Choosing && row.Blocked == "" {
			status = "[ ]"
			if row.Selected {
				status = "[x]"
			}
		}
		index := ""
		if row.Blocked == "" {
			number++
			index = strconv.Itoa(number)
		}
		versions := SafeText(row.Current)
		if row.Latest != "" {
			versions += " → " + SafeText(row.Latest)
		}
		fmt.Fprintf(p, "    %*s  %s  %s  %s  %s\n", numberWidth, index, pad(status, 3), pad(SafeText(row.Name), nameWidth), pad(sources[i], sourceWidth), versions)
		if row.Blocked != "" {
			reason := SafeText(row.Blocked)
			if row.Blocked == TapUntrusted {
				reason = p.style(reason, "31")
			}
			fmt.Fprintf(p, "       ↳ %s\n", reason)
		}
	}
	if len(rows) == 0 {
		fmt.Fprintln(p, NoUpdates)
	}
	if opts.HiddenDependencies > 0 {
		fmt.Fprintf(p, "  "+TODO_HiddenDependencies+"\n", opts.HiddenDependencies)
	}
	if opts.HiddenUnknownInstalls > 0 {
		fmt.Fprintf(p, "  "+TODO_HiddenUnknownInstalls+"\n", opts.HiddenUnknownInstalls)
	}
	for _, source := range opts.SkippedSources {
		fmt.Fprintf(p, UpdateSourceFailed+"\n", SafeText(source))
	}
	if len(opts.NvmVersions) > 0 {
		fmt.Fprintf(p, "  %s  %s", NvmUpdate, SafeText(strings.Join(opts.NvmVersions, ", ")))
		if len(opts.NvmHelpers) > 0 {
			fmt.Fprintf(p, "  ·  "+TODO_NvmBundledUpdates, SafeText(strings.Join(opts.NvmHelpers, ", ")))
		}
		fmt.Fprintln(p)
	}
	_, err := io.WriteString(w, p.String())
	return err
}
