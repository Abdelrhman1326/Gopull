package downloader

import (
	"context"
	"path/filepath"

	"github.com/Abdelrhman1326/Gopull/internal/runner"
)

func DownloadVideo(
	ctx context.Context,
	ytdlpPath string,
	ffmpegPath string,
	url string,
	dir string,
	quality string,
	onLine func(string)) error {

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

func DownloadPlayList(
	ctx context.Context,
	ytdlpPath string,
	ffmpegPath string,
	url string,
	dir string,
	quality string,
	onLine func(string)) error {

	// flags
	args := []string{
		"--yes-playlist",
		"--ignore-errors",
		"--ignore-config",
		"--newline",
		"--ffmpeg-location", ffmpegPath,
		"-P", dir,
		"--download-archive", filepath.Join(dir, ".gopull-archive.txt"),
		"-S", "res:" + quality + ",vcodec:h264,acodec:aac",
		"--merge-output-format", "mp4",
		"-o", "%(playlist_title&{}/|)s%(title).80s.%(ext)s",
		"--", url,
	}

	return runner.Run(ctx, ytdlpPath, args, onLine)
}

func DownloadAudio(
	ctx context.Context,
	ytdlpPath string,
	ffmpegPath string,
	url string,
	dir string,
	audioFormat string, // "mp3", "m4a", "opus", ...
	onLine func(string)) error {

	args := []string{
		"--no-playlist",
		"--ignore-config",
		"--newline",
		"--ffmpeg-location", ffmpegPath,
		"-P", dir,
		"-f", "bestaudio/best",
		"-x",
		"--audio-format", audioFormat,
		"--audio-quality", "0",
		"--embed-metadata",
		"--embed-thumbnail",
		"-o", "%(title).80s.%(ext)s",
		"--", url,
	}

	return runner.Run(ctx, ytdlpPath, args, onLine)
}

func DownloadAudioPlaylist(
	ctx context.Context,
	ytdlpPath string,
	ffmpegPath string,
	url string,
	dir string,
	audioFormat string,
	onLine func(string)) error {

	args := []string{
		"--yes-playlist",
		"--ignore-errors",
		"--ignore-config",
		"--newline",
		"--ffmpeg-location", ffmpegPath,
		"-P", dir,
		"--download-archive", filepath.Join(dir, ".gopull-audio-archive.txt"),
		"-f", "bestaudio/best",
		"-x",
		"--audio-format", audioFormat,
		"--audio-quality", "0",
		"--embed-metadata",
		"--embed-thumbnail",
		"-o", "%(playlist_title&{}/|)s%(title).80s.%(ext)s",
		"--", url,
	}

	return runner.Run(ctx, ytdlpPath, args, onLine)
}
