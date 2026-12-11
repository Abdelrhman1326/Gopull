package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// View renders the current state. All styling lives in styles.go; this file
// only decides which pieces each screen is made of.
func (m Model) View() tea.View {
	var content string

	switch m.screen {
	case ScreenMenu:
		content = renderCard(m.width, m.height,
			"Starting up",
			"Preparing yt-dlp and ffmpeg",
			renderNote("First run may take a little while."),
			renderHelp("ctrl+c", "quit"),
		)

	case ScreenDownloadMode:
		content = renderCard(m.width, m.height,
			"Download type",
			"What would you like to download?",
			m.downloadMode.View(),
			renderHelp("↑/↓", "move", "enter", "select", "ctrl+c", "quit"),
		)

	case ScreenURLInput:
		content = renderCard(m.width, m.height,
			"Source URL",
			"Paste a YouTube link",
			renderInput(m.width, m.urlInput),
			renderHelp("enter", "next", "esc", "back", "ctrl+c", "quit"),
		)

	case ScreenQualitySelection:
		content = renderCard(m.width, m.height,
			"Quality",
			"Maximum resolution to download",
			m.qualityList.View(),
			renderHelp("↑/↓", "move", "enter", "select", "esc", "back"),
		)

	case ScreenDirInput:
		content = renderCard(m.width, m.height,
			"Download folder",
			"Where should the files be saved?",
			renderInput(m.width, m.dirInput),
			renderHelp("enter", "continue", "esc", "back"),
		)

	case ScreenLoading:
		content = renderCard(m.width, m.height,
			"Fetching info",
			"Talking to yt-dlp",
			renderNote("Please wait..."),
			renderHelp("ctrl+c", "quit"),
		)

	case ScreenConfirmation:
		inner := innerWidth(m.width)
		rows := make([]string, 0, 8)

		if m.name != "" {
			rows = append(rows, renderField("Title", m.name, inner))
		}

		rows = append(rows,
			renderField("Type", string(m.engine), inner),
			renderField("Folder", m.dir, inner),
			renderField("URL", m.url, inner),
		)

		if m.engine == video || m.engine == playlist {
			rows = append(rows, renderField("Quality", string(m.quality), inner))
		} else {
			rows = append(rows, renderField("Format", "mp3", inner))
		}

		if m.totalSize > 0 {
			rows = append(rows, renderField("Size", formatSize(m.totalSize), inner))
		}
		if m.count > 1 {
			rows = append(rows, renderField("Items", fmt.Sprintf("%d", m.count), inner))
		}

		content = renderCard(m.width, m.height,
			"Confirm",
			"Review before starting the download",
			strings.Join(rows, "\n"),
			renderHelp("y", "download", "n/esc", "back"),
		)

	case ScreenDownloading:
		content = renderCard(m.width, m.height,
			"Downloading",
			"A download is in progress",
			renderProgress(m.width, m.progress, m.status),
			renderHelp("ctrl+c", "quit"),
		)

	case ScreenCompleted:
		body := strings.Join([]string{
			renderSuccess("✓ Download complete"),
			"",
			renderField("Folder", m.dir, innerWidth(m.width)),
		}, "\n")

		content = renderCard(m.width, m.height,
			"Done",
			"Your file is ready",
			body,
			renderHelp("enter", "another", "ctrl+c", "quit"),
		)

	case ScreenError:
		message := "unknown error"
		if m.err != nil {
			message = m.err.Error()
		}

		content = renderCard(m.width, m.height,
			"Something went wrong",
			"The operation could not finish",
			renderDanger(message, innerWidth(m.width)),
			renderHelp("enter/esc", "back", "ctrl+c", "quit"),
		)

	default:
		content = renderCard(m.width, m.height,
			"Gopull",
			"",
			renderNote("Ready."),
			renderHelp("ctrl+c", "quit"),
		)
	}

	v := styledView(content)
	return v
}

// formatSize renders a byte count as a human-readable size.
func formatSize(bytes float64) string {
	const unit = 1024

	units := []string{"KB", "MB", "GB", "TB"}
	value := bytes
	i := -1
	for value >= unit && i < len(units)-1 {
		value /= unit
		i++
	}

	if i < 0 {
		return fmt.Sprintf("%.0f B", bytes)
	}
	return fmt.Sprintf("%.1f %s", value, units[i])
}
