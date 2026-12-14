package tools

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func installYtDlp() error {
	if err := CreateBinIfDoesntExist("bin"); err != nil {
		return fmt.Errorf("error while creating the bin folder: %s", err)
	}

	if err := download(ytdlpURL(), YtdlpPath()); err != nil {
		return fmt.Errorf("error while installing ytdlp: %s", err)
	}

	if err := os.Chmod(YtdlpPath(), 0o755); err != nil {
		return fmt.Errorf("error while making ytdlp executable: %w", err)
	}
	return nil
}

// installFFmpeg downloads ffmpeg from the first source that works.
// Every source is tried in order, so a single dead/changed link cannot break setup.
// Set GOPULL_FFMPEG_URL to force a specific URL (format is guessed from the extension).
func installFFmpeg() error {
	sources := ffmpegSources()
	if override := strings.TrimSpace(os.Getenv("GOPULL_FFMPEG_URL")); override != "" {
		sources = append([]ffmpegSource{{url: override, format: formatFromURL(override)}}, sources...)
	}

	var failures []string
	for _, src := range sources {
		if err := installFFmpegFrom(src); err != nil {
			failures = append(failures, fmt.Sprintf("  %s: %v", src.url, err))
			continue
		}
		return nil
	}
	return fmt.Errorf("all ffmpeg sources failed:\n%s", strings.Join(failures, "\n"))
}

func installFFmpegFrom(src ffmpegSource) error {
	archive := filepath.Join(os.TempDir(), "gopull-ffmpeg-archive")
	defer os.Remove(archive)

	if err := download(src.url, archive); err != nil {
		return err
	}

	tmp, err := os.MkdirTemp("", "gopull-ffmpeg")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	switch src.format {
	case "gz":
		err = gunzip(archive, filepath.Join(tmp, ffmpegNameInArchive()))
	case "zip":
		err = Unzip(archive, tmp)
	case "txz":
		err = untarXz(archive, tmp)
	default:
		return fmt.Errorf("unknown archive format %q", src.format)
	}
	if err != nil {
		return fmt.Errorf("unpacking: %w", err)
	}

	if err := moveBinary(tmp, ffmpegNameInArchive(), FFmpegPath()); err != nil {
		return fmt.Errorf("placing: %w", err)
	}

	// Must happen before verify, which runs the binary.
	if err := os.Chmod(FFmpegPath(), 0o755); err != nil {
		return fmt.Errorf("chmod: %w", err)
	}

	// Trust nothing: make sure what we placed is a real, runnable ffmpeg.
	if err := verifyFFmpeg(FFmpegPath()); err != nil {
		_ = os.Remove(FFmpegPath())
		return fmt.Errorf("verifying: %w", err)
	}
	return nil
}

func formatFromURL(u string) string {
	lower := strings.ToLower(u)
	switch {
	case strings.HasSuffix(lower, ".gz"):
		return "gz"
	case strings.HasSuffix(lower, ".xz"), strings.HasSuffix(lower, ".txz"):
		return "txz"
	default:
		return "zip"
	}
}

// verifyFFmpeg runs `ffmpeg -version` and checks it prints a real ffmpeg banner.
func verifyFFmpeg(path string) error {
	out, err := exec.Command(path, "-version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	if !bytes.Contains(out, []byte("ffmpeg version")) {
		return fmt.Errorf("unexpected output: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
