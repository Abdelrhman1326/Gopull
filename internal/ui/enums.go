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
	Quality1440p downloadQuality = "1440p"
)

type Screen int

const (
	ScreenMenu Screen = iota
	ScreenDownloadMode
	ScreenURLInput
	ScreenLoading
	ScreenQualitySelection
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

/*
type Item interface {
	FilterValue() string
}
*/
