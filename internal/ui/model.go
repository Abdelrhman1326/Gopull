package ui

import tea "charm.land/bubbletea/v2"

// Model must satisfy tea.Model; this fails at compile time if a signature drifts.
var _ tea.Model = Model{}

// Screen identifies which screen is currently shown.
type Screen int

const (
	// ScreenMenu is the main menu (video, audio, playlist, settings...).
	ScreenMenu Screen = iota

	// TODO: add the remaining screens as we build them
	// (setup, url input, options, downloading, done, error).
)

// Model is the root Bubble Tea model for Gopull.
// It holds the whole UI state; split it into smaller structs if it grows too big.
type Model struct {
	screen Screen

	// width/height come from tea.WindowSizeMsg, used for centering/layout.
	width  int
	height int

	// TODO: URL input state

	// downloader mode
	engine downloadEngine

	// quality chosen for video download
	quality downloadQuality

	// TODO: download progress state
}

// New returns the starting model.
func New() Model {
	return Model{
		screen: ScreenMenu,
	}
}
