package downloader

import (
	"context"

	"github.com/Abdelrhman1326/Gopull/internal/runner"
)

func DownloadVideo(
	ctx context.Context,
	ytdlpPath string,
	ffmpegPath string,
	url string,
	dir string,
	quality string,
	onLine func(string),
) error {
	// flags
	args := []string{
		"--no-playlist",
		"--ignore-config",
		"--newline",
		"--ffmpeg-location", ffmpegPath,
		"-P", dir,
		"-S", "res:" + quality + ",vcodec:h264,acodec:aac",
		"--merge-output-format", "mp4",
		"-o", "%(title).80s.%(ext)s",
		"--", url,
	}

	if err := runner.Run(ctx, ytdlpPath, args, onLine); err != nil {
		return err
	}

	return nil
}

func DownloadPlayList() error {
	return nil
}

func DownloadAudio() error {
	return nil
}
