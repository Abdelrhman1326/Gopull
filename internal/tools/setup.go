package tools

import (
	"fmt"
)

// Setup installs missing dependencies and updates yt-dlp if it already exists
func Setup() error {
	if err := CreateBinIfDoesntExist("bin"); err != nil {
		return fmt.Errorf("creating the bin folder: %w", err)
	}

	// yt-dlp: missing -> install, present -> update (no unpacking, it's the program itself)
	if _, err := EnsureYtDlp(); err != nil {
		if err := installYtDlp(); err != nil {
			return fmt.Errorf("installing yt-dlp: %w", err)
		}
	} else {
		_ = updateYtDlp() // a failed update must never block the app
	}

	// ffmpeg: use an existing system/bundled copy, otherwise download with fallbacks
	if _, err := EnsureFFmpeg(); err != nil {
		if err := installFFmpeg(); err != nil {
			return fmt.Errorf("installing ffmpeg: %w", err)
		}
	}

	return nil
}
