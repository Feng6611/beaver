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
	NvmVersions, SkippedSources               []string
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
	nameWidth := 0
	for _, row := range rows {
		nameWidth = max(nameWidth, utf8.RuneCountInString(row.Name))
	}
	numberWidth := len(strconv.Itoa(len(rows)))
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
		source := channel(row.Kind)
		if row.Kind == "sparkle" {
			source = ChannelAppBundled
		}
		versions := SafeText(row.Current)
		if row.Latest != "" {
			versions += " → " + SafeText(row.Latest)
		}
		fmt.Fprintf(p, "    %*d  %s  %s  %s  %s\n", numberWidth, i+1, pad(status, 3), pad(SafeText(row.Name), nameWidth), pad(source, channelWidth()), versions)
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
		fmt.Fprintf(p, "  %s  %s\n", NvmUpdate, SafeText(strings.Join(opts.NvmVersions, ", ")))
	}
	_, err := io.WriteString(w, p.String())
	return err
}
