package tests

import (
	"context"
	"os"
	"testing"

	"github.com/Abdelrhman1326/Gopull/internal/downloader"
	"github.com/Abdelrhman1326/Gopull/internal/tools"
)

func TestDownloadAudio(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		t.Skip("YouTube blocks GitHub-hosted runners")
	}

	t.Chdir("../..") // run from the project root, where bin/ is
	ytdlpPath, err := tools.EnsureYtDlp()
	if err != nil {
		t.Fatal(err)
	}
	ffmpegPath, err := tools.EnsureFFmpeg()
	if err != nil {
		t.Fatal(err)
	}

	url := "https://www.youtube.com/watch?v=gBdWulutsu8"
	dir := t.TempDir()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := downloader.DownloadAudio(ctx, ytdlpPath, ffmpegPath, url, dir, "mp3", printLines); err != nil {
		t.Fatal(err)
	}

	files, err := os.ReadDir(dir)
	if err != nil || len(files) == 0 {
		t.Fatal("no file was downloaded")
	}
}
