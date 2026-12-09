package tools

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// ytdlpURL gets the download URL for yt-dlp according to the active operating system
func ytdlpURL() string {
	base := "https://github.com/yt-dlp/yt-dlp/releases/latest/download/"
	switch runtime.GOOS {
	case "windows":
		return base + "yt-dlp.exe"
	case "darwin":
		return base + "yt-dlp_macos"
	default:
		return base + "yt-dlp_linux"
	}
}

// ffmpegSource is one place to get ffmpeg from, and how to unpack it.
type ffmpegSource struct {
	url    string
	format string // "gz", "zip" or "txz"
}

// ffmpegSources lists download candidates in priority order for the active OS.
// Setup tries each in turn, so one dead link can never break the install.
func ffmpegSources() []ffmpegSource {
	switch runtime.GOOS {
	case "windows":
		return []ffmpegSource{
			{"https://github.com/BtbN/FFmpeg-Builds/releases/latest/download/ffmpeg-master-latest-win64-gpl.zip", "zip"},
		}
	case "darwin":
		if runtime.GOARCH == "arm64" {
			return []ffmpegSource{
				// eugeneware/ffmpeg-static backs the ffmpeg-static npm package.
				{"https://github.com/eugeneware/ffmpeg-static/releases/latest/download/ffmpeg-darwin-arm64.gz", "gz"},
			}
		}
		// Intel Macs: eugeneware first, then a pinned ffbinaries release (immutable, so it can't rot).
		return []ffmpegSource{
			{"https://github.com/eugeneware/ffmpeg-static/releases/latest/download/ffmpeg-darwin-x64.gz", "gz"},
			{"https://github.com/ffbinaries/ffbinaries-prebuilt/releases/download/v6.1/ffmpeg-6.1-macos-64.zip", "zip"},
		}
	default: // linux
		return []ffmpegSource{
			{"https://github.com/BtbN/FFmpeg-Builds/releases/latest/download/ffmpeg-master-latest-linux64-gpl.tar.xz", "txz"},
			{"https://github.com/ffbinaries/ffbinaries-prebuilt/releases/download/v6.1/ffmpeg-6.1-linux-64.zip", "zip"},
		}
	}
}

func YtdlpPath() string {
	switch runtime.GOOS {
	case "windows":
		return filepath.Join("bin", "yt-dlp.exe")
	case "darwin":
		return filepath.Join("bin", "yt-dlp_macos")
	default: // linux
		return filepath.Join("bin", "yt-dlp_linux")
	}
}

// EnsureYtDlp returns the path to yt-dlp, or an error if it isn't in bin/
func EnsureYtDlp() (string, error) {
	path := YtdlpPath()
	if _, err := os.Stat(path); err != nil {
		return "", err
	}
	return path, nil
}

func FFmpegPath() string {
	switch runtime.GOOS {
	case "windows":
		return filepath.Join("bin", "ffmpeg.exe")
	case "darwin":
		return filepath.Join("bin", "ffmpeg_macos")
	default: // linux
		return filepath.Join("bin", "ffmpeg_linux")
	}
}

// EnsureFFmpeg returns the path to ffmpeg, or an error if none can be found.
// It prefers the bundled binary in bin/, then falls back to any system ffmpeg
// (Homebrew, MacPorts, distro package, ...) so we never download needlessly.
func EnsureFFmpeg() (string, error) {
	path := FFmpegPath()
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if sys, err := exec.LookPath("ffmpeg"); err == nil {
		return sys, nil
	}
	return "", fmt.Errorf("ffmpeg not found in %s or on PATH", path)
}

// CreateBinIfDoesntExist creates the bin folder if it doesn't exist
func CreateBinIfDoesntExist(path string) error {
	if _, err := os.Stat(path); err != nil {
		return os.MkdirAll(path, 0o755)
	}
	return nil
}

// ffmpegNameInArchive is the name of the ffmpeg binary INSIDE the downloaded archive
func ffmpegNameInArchive() string {
	if runtime.GOOS == "windows" {
		return "ffmpeg.exe"
	}
	return "ffmpeg"
}
