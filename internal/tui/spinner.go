package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"time"
)

type TickMsg struct{ Generation uint64 }
type Spinner struct {
	Generation    uint64
	Frame         int
	Width, Height int
}

var spinnerFrames = []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")

func (s *Spinner) SetSize(w, h int) { s.Width = w; s.Height = h }
func (s *Spinner) Start() tea.Cmd {
	s.Generation++
	g := s.Generation
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return TickMsg{g} })
}
func (s *Spinner) Update(msg tea.Msg) tea.Cmd {
	if t, ok := msg.(TickMsg); ok && t.Generation == s.Generation {
		s.Frame = (s.Frame + 1) % len(spinnerFrames)
		g := s.Generation
		return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return TickMsg{g} })
	}
	return nil
}
func (s Spinner) View() string { return string(spinnerFrames[s.Frame%len(spinnerFrames)]) }
