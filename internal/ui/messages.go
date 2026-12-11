package ui

// setupFinishedMsg reports the result of the startup setup.
type setupFinishedMsg struct {
	err error
}

type infoFinishedMsg struct {
	err       error
	totalSize float64
	count     int
	name      string
}

// URL represents a YouTube video URL.
type URL string

type downloadProgressMsg struct {
	status        string
	progress      float64
	stage         string // "video", "audio" or "postprocess"
	playlistIndex int    // 1-based item number, 0 when not a playlist item
	err           error
}

type downloadFinishedMsg struct {
	err error
}
