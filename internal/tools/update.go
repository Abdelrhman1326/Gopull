package tools

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const ytdlpCheckInterval = 24 * time.Hour

// updateYtDlp updates yt-dlp in place using its built-in updater.
//
// It is rate-limited (once per day) and bounded by a timeout: the updater does
// a network round-trip, which must never stall the TUI on startup. Its output
// is discarded on purpose — writing to stdout would corrupt the screen.
func updateYtDlp() error {
	bin, err := EnsureYtDlp()
	if err != nil {
		return err // yt-dlp isn't in bin/ yet; the caller must install it first
	}

	marker := filepath.Join(filepath.Dir(bin), ".ytdlp-last-check")
	if info, err := os.Stat(marker); err == nil && time.Since(info.ModTime()) < ytdlpCheckInterval {
		return nil
	}
	// Record the attempt either way so a slow/offline check can't run on
	// every launch.
	defer func() {
		_ = os.WriteFile(marker, []byte(time.Now().Format(time.RFC3339)), 0o644)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return exec.CommandContext(ctx, bin, "-U").Run()
}
