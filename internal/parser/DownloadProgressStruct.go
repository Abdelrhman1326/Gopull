package parser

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
