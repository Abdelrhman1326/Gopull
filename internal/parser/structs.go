package parser

type PostprocessProgress struct {
	Status        string `json:"status"`
	Postprocessor string `json:"postprocessor"`

	// Progress is the postprocessor completion percentage (0-100), taken from
	// yt-dlp's _percent field. It is nil when the postprocessor doesn't report
	// a percentage (most only report "started"/"finished").
	Progress *float64 `json:"_percent"`
}

type DownloadProgress struct {
	Status          string   `json:"status"`
	DownloadedBytes int64    `json:"downloaded_bytes"`
	TotalBytes      *int64   `json:"total_bytes"`
	TotalEstimate   *int64   `json:"total_bytes_estimate"` // yt-dlp estimates a size if total_bytes was null
	Filename        string   `json:"filename"`
	TempFilename    string   `json:"tmpfilename"`
	ETA             *float64 `json:"eta"`
	Speed           *float64 `json:"speed"`
	Elapsed         float64  `json:"elapsed"`
}
