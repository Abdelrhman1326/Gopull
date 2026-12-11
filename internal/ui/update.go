package ui

import (
	tea "charm.land/bubbletea/v2"
)

// Update handles every message Bubble Tea sends
// and returns the updated model plus an optional command.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case setupFinishedMsg:
		if msg.err != nil {
			m.screen = ScreenError
			m.err = msg.err
			return m, nil
		}

		m.screen = ScreenDownloadMode

	case infoFinishedMsg:
		if msg.err != nil {
			m.screen = ScreenError
			m.err = msg.err
			return m, nil
		}

		m.screen = ScreenConfirmation

	case downloadProgressMsg:
		m.progress = msg.progress

	case downloadFinishedMsg:
		if msg.err != nil {
			m.screen = ScreenError
			m.err = msg.err
			return m, nil
		}

		m.screen = ScreenCompleted

	case tea.KeyPressMsg:
		switch m.screen {

		case ScreenDownloadMode:
			if msg.String() == "enter" {
				// select the download engine
				// SelectedItem() returns an any value, so we use a type assertion
				// to check whether its underlying value is a downloadEngine.
				if e, ok := m.downloadMode.SelectedItem().(downloadEngine); ok {
					m.engine = (e)
				}
				m.screen = ScreenURLInput
			}

		case ScreenURLInput:
			switch msg.String() {
			case "enter":
				m.url = m.urlInput.Value()

				if m.engine == audio || m.engine == audioPlaylist {
					m.screen = ScreenLoading
					return m, m.fetchDownloadInfo()
				}

				m.screen = ScreenQualitySelection

			case "esc":
				m.screen = ScreenDownloadMode
			}

		case ScreenQualitySelection:
			switch msg.String() {
			case "enter":
				selected, ok := m.qualityList.SelectedItem().(downloadQuality)
				if !ok {
					return m, nil
				}

				m.quality = selected
				m.screen = ScreenLoading
				return m, m.fetchDownloadInfo()

			case "esc":
				m.screen = ScreenURLInput
			}

		case ScreenConfirmation:
			switch msg.String() {
			case "y":
				m.screen = ScreenDownloading
				return m, m.startDownload()

			case "n", "esc":
				if m.engine == audio || m.engine == audioPlaylist {
					m.screen = ScreenURLInput
				} else {
					m.screen = ScreenQualitySelection
				}
			}

		case ScreenCompleted:
			if msg.String() == "enter" {
				m.screen = ScreenURLInput
			}

		case ScreenError:
			if msg.String() == "enter" || msg.String() == "esc" {
				m.err = nil
				m.screen = ScreenURLInput
			}
		}
	}

	return m, nil
}
