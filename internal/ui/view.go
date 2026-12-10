package ui

import tea "charm.land/bubbletea/v2"

// View renders the current state. Keep it pure: no I/O, just return content.
func (m Model) View() tea.View {
	var content string

	switch m.screen {
	case ScreenMenu:
		content = "Gopull\n\nTODO: main menu"
		// TODO: show menu items + key hints.
	default:
		content = "Gopull"
	}

	return tea.NewView(content)
}
