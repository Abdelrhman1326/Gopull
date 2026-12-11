package ui

type downloadEngine string

const (
	video         downloadEngine = "video"
	playlist      downloadEngine = "playlist"
	audioPlaylist downloadEngine = "audioPlaylist"
	audio         downloadEngine = "audio"
)

// downloadTypeChoice represents the selected download quality.
type downloadQuality string

const (
	Quality144p  downloadQuality = "144"
	Quality240p  downloadQuality = "240"
	Quality360p  downloadQuality = "360"
	Quality480p  downloadQuality = "480"
	Quality720p  downloadQuality = "720"
	Quality1080p downloadQuality = "1080"
	Quality1440p downloadQuality = "1440"
)

type Screen int

const (
	ScreenMenu Screen = iota
	ScreenDownloadMode
	ScreenURLInput
	ScreenLoading
	ScreenQualitySelection
	ScreenDirInput
	ScreenConfirmation
	ScreenDownloading
	ScreenCompleted
	ScreenError
)

// any thing placed in a list must implement the list interface, so it's for downloadEngine and downloadQuality
func (e downloadEngine) FilterValue() string {
	return string(e)
}

func (q downloadQuality) FilterValue() string {
	return string(q)
}

// Title and Description make the enums renderable by list.NewDefaultDelegate.
func (e downloadEngine) Title() string {
	switch e {
	case video:
		return "Video"
	case playlist:
		return "Playlist"
	case audioPlaylist:
		return "Audio playlist"
	case audio:
		return "Audio"
	}
	return string(e)
}

func (e downloadEngine) Description() string { return "" }

func (q downloadQuality) Title() string { return string(q) + "p" }

func (q downloadQuality) Description() string { return "" }

/*
type Item interface {
	FilterValue() string
}
*/
