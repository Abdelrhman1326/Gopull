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
	downloadMode list.Model
	qualityList  list.Model

	// Download progress.
	progress float64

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
	return Model{
		screen:  ScreenMenu,
		engine:  video,
		quality: Quality1080p,
		dir:     "downloads",
		ctx:     context.Background(),

		// Bubbles components must be constructed, not left as zero values.
		urlInput:     textinput.New(),
		downloadMode: list.New(nil, list.NewDefaultDelegate(), 0, 0),
		qualityList:  list.New(nil, list.NewDefaultDelegate(), 0, 0),

		// Buffered so background producers don't block when the UI is busy.
		Msgs: make(chan tea.Msg, 64),
	}
}
