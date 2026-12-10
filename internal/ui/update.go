package ui

import tea "charm.land/bubbletea/v2"

// Update handles every message Bubble Tea sends
// and returns the updated model plus an optional command.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case setupFinishedMsg:
		if msg.err != nil {
			m.screen = MakeErrorScreen(msg.err)
			return m, nil
		}

		m.screen = ScreenDownloadMode

	case videoInfoFinishedMsg:
		if msg.err != nil {
			m.screen = MakeErrorScreen(msg.err)
			return m, nil
		}

		m.qualities = msg.qualities
		m.screen = ScreenQualitySelection

	case downloadProgressMsg:
		m.progress = msg.progress

	case downloadFinishedMsg:
		if msg.err != nil {
			m.screen = MakeErrorScreen(msg.err)
			return m, nil
		}

		m.screen = ScreenCompleted

	case tea.KeyPressMsg:
		switch m.screen {

		case ScreenDownloadMode:
			switch msg.String() {
			case "enter":
				m.engine = m.downloadMode.Value()
				m.screen = ScreenURLInput
			}

		case ScreenURLInput:
			switch msg.String() {
			case "enter":
				m.url = m.urlInput.Value()
				m.screen = ScreenLoading
				return m, fetchVideoInfo(m.url)

			case "esc":
				m.screen = ScreenDownloadMode
			}

		case ScreenQualitySelection:
			switch msg.String() {
			case "enter":
				m.quality = m.qualityList.SelectedItem().(downloadTypeChoice)
				m.screen = ConfirmationScreen

			case "esc":
				m.screen = ScreenURLInput
			}

		case ConfirmationScreen:
			switch msg.String() {
			case "y":
				m.screen = ScreenDownloading
				return m, startDownload(m.url, m.quality)

			case "n", "esc":
				m.screen = ScreenQualitySelection
			}

		case ScreenCompleted:
			if msg.String() == "enter" {
				m.screen = ScreenURLInput
			}
		}
	}

	return m, nil
}
