package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/Abdelrhman1326/Gopull/internal/tools"
)

// Init runs once when the program starts.
func (m Model) Init() tea.Cmd {
	return func() tea.Msg {
		if err := tools.Setup(); err != nil {
			return setupFinishedMsg{err: err}
		}

		return setupFinishedMsg{err: nil}
	}
}
