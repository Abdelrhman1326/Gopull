package ui

// setupFinishedMsg reports the result of the startup setup.
type setupFinishedMsg struct {
	err error
}

type videoInfoFinishedMsg struct {
	err       error
	qualities []string
}

// URL represents a YouTube video URL.
type URL string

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

type downloadEngine string

const (
	video         downloadEngine = "video"
	playlist      downloadEngine = "playlist"
	audioPlaylist downloadEngine = "audioPlaylist"
	audio         downloadEngine = "audio"
)
