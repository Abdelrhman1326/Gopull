package ui

import (
	"context"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

// Model must satisfy tea.Model.
var _ tea.Model = Model{}

// Model holds the entire application state.
type Model struct {
	screen Screen

	// Terminal dimensions.
	width  int
	height int

	// Download configuration.
	engine  downloadEngine
	url     string
	quality downloadQuality
	dir     string

	// Available video qualities.
	qualities []string

	// UI components.
	urlInput     textinput.Model
	dirInput     textinput.Model
	downloadMode list.Model
	qualityList  list.Model

	// Download progress.
	status        string
	progress      float64
	stage         string
	playlistIndex int // 1-based item number while downloading a playlist

	// Fetched info about the target (video title or playlist title).
	name      string
	totalSize float64
	count     int

	// Error state.
	err error

	// process
	ctx    context.Context    // downloader ctx
	cancel context.CancelFunc // downloader cancel

	// Msgs carries background events (progress, completion, errors) into the
	// Bubble Tea loop. main forwards it to Program.Send. Commands can write to
	// it from any goroutine: m.Msgs <- downloadProgressMsg{...}
	Msgs chan tea.Msg
}

// New returns the starting model.
func New() Model {
	urlInput := textinput.New()
	urlInput.Placeholder = "https://youtube.com/watch?v=..."

	dirInput := textinput.New()
	dirInput.Placeholder = "downloads"
	dirInput.SetValue("downloads")

	styleInput(&urlInput)
	styleInput(&dirInput)

	m := Model{
		screen:  ScreenMenu,
		engine:  video,
		quality: Quality1080p,
		dir:     "downloads",
		ctx:     context.Background(),

		// Bubbles components must be constructed, not left as zero values.
		urlInput:     urlInput,
		dirInput:     dirInput,
		downloadMode: list.New(getEngineModesAsItemsList(), newListDelegate(), 0, 0),
		qualityList:  list.New(getQualityOptionsAsItemsList(), newListDelegate(), 0, 0),

		// Buffered so background producers don't block when the UI is busy.
		Msgs: make(chan tea.Msg, 64),
	}

	// The list's default esc/q bindings quit the whole program and its
	// filtering mode captures enter/esc, which conflicts with screen navigation.
	m.downloadMode.SetFilteringEnabled(false)
	m.downloadMode.DisableQuitKeybindings()
	styleList(&m.downloadMode)

	m.qualityList.SetFilteringEnabled(false)
	m.qualityList.DisableQuitKeybindings()
	styleList(&m.qualityList)

	return m
}

func getEngineModesAsItemsList() []list.Item {
	return []list.Item{
		video,
		playlist,
		audioPlaylist,
		audio,
	}
}

func getQualityOptionsAsItemsList() []list.Item {
	return []list.Item{
		Quality144p,
		Quality240p,
		Quality360p,
		Quality480p,
		Quality720p,
		Quality1080p,
		Quality1440p,
	}
}
