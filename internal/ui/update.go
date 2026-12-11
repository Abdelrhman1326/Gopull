package ui

import (
	"strings"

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

		m.name = msg.name
		m.totalSize = msg.totalSize
		m.count = msg.count
		m.screen = ScreenConfirmation

	case downloadProgressMsg:
		m.status = msg.status
		m.progress = msg.progress
		m.stage = msg.stage
		if msg.playlistIndex > 0 {
			m.playlistIndex = msg.playlistIndex
		}

	case downloadFinishedMsg:
		if msg.err != nil {
			m.screen = ScreenError
			m.err = msg.err
			return m, nil
		}

		m.screen = ScreenCompleted

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

		listW, listH := listSize(msg.Width, msg.Height)
		m.downloadMode.SetSize(listW, listH)
		m.qualityList.SetSize(listW, listH)

		inputW := inputWidth(msg.Width)
		m.urlInput.SetWidth(inputW)
		m.dirInput.SetWidth(inputW)

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		switch m.screen {

		case ScreenDownloadMode:
			switch msg.String() {
			case "enter":
				e, ok := m.downloadMode.SelectedItem().(downloadEngine)
				if !ok {
					return m, nil
				}

				m.engine = e
				m.screen = ScreenURLInput
				cmd := m.urlInput.Focus()
				return m, cmd

			case "esc":
				return m, tea.Quit
			}

			var cmd tea.Cmd
			m.downloadMode, cmd = m.downloadMode.Update(msg)
			return m, cmd

		case ScreenURLInput:
			if msg.String() == "esc" {
				m.urlInput.Blur()
				m.screen = ScreenDownloadMode
				return m, nil
			}

			var cmd tea.Cmd
			m.urlInput, cmd = m.urlInput.Update(msg)

			if msg.String() == "enter" {
				m.url = strings.TrimSpace(m.urlInput.Value())
				if m.url == "" {
					return m, cmd
				}
				m.urlInput.Blur()

				if m.engine == audio || m.engine == audioPlaylist {
					m.screen = ScreenDirInput
					return m, m.dirInput.Focus()
				}

				m.screen = ScreenQualitySelection
			}

			return m, cmd

		case ScreenQualitySelection:
			switch msg.String() {
			case "enter":
				selected, ok := m.qualityList.SelectedItem().(downloadQuality)
				if !ok {
					return m, nil
				}

				m.quality = selected
				m.screen = ScreenDirInput
				return m, m.dirInput.Focus()

			case "esc":
				m.screen = ScreenURLInput
				cmd := m.urlInput.Focus()
				return m, cmd
			}

			var cmd tea.Cmd
			m.qualityList, cmd = m.qualityList.Update(msg)
			return m, cmd

		case ScreenDirInput:
			if msg.String() == "esc" {
				m.dirInput.Blur()

				if m.engine == audio || m.engine == audioPlaylist {
					m.screen = ScreenURLInput
					return m, m.urlInput.Focus()
				}

				m.screen = ScreenQualitySelection
				return m, nil
			}

			var cmd tea.Cmd
			m.dirInput, cmd = m.dirInput.Update(msg)

			if msg.String() == "enter" {
				m.dir = strings.TrimSpace(m.dirInput.Value())
				if m.dir == "" {
					m.dir = "downloads"
				}
				m.dirInput.Blur()

				m.screen = ScreenLoading
				return m, tea.Batch(cmd, m.fetchDownloadInfo())
			}

			return m, cmd

		case ScreenConfirmation:
			switch msg.String() {
			case "y":
				m.status = "starting"
				m.progress = -1
				m.stage = ""
				m.playlistIndex = 0
				m.screen = ScreenDownloading
				return m, m.startDownload()

			case "n", "esc":
				m.screen = ScreenDirInput
				cmd := m.dirInput.Focus()
				return m, cmd
			}

		case ScreenCompleted:
			if msg.String() == "enter" {
				m.screen = ScreenURLInput
				cmd := m.urlInput.Focus()
				return m, cmd
			}

		case ScreenError:
			if msg.String() == "enter" || msg.String() == "esc" {
				m.err = nil
				m.screen = ScreenURLInput
				cmd := m.urlInput.Focus()
				return m, cmd
			}
		}
	}

	// Non-key messages (pasted text, cursor blink, ...) must reach the active
	// text input. Key presses on these screens return above, so nothing is
	// handled twice.
	switch m.screen {
	case ScreenURLInput:
		var cmd tea.Cmd
		m.urlInput, cmd = m.urlInput.Update(msg)
		return m, cmd
	case ScreenDirInput:
		var cmd tea.Cmd
		m.dirInput, cmd = m.dirInput.Update(msg)
		return m, cmd
	}

	return m, nil
}
