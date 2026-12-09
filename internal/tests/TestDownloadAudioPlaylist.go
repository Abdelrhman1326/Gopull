package tests

import (
	"context"
	"fmt"

	"github.com/Abdelrhman1326/Gopull/internal/downloader"
	"github.com/Abdelrhman1326/Gopull/internal/tools"
)

func TestDownloadAudioPlaylist() {
	fmt.Println("testing audio playlist download engine...")

	ytdlpPath, err := tools.EnsureYtDlp()
	if err != nil {
		fmt.Println(err)
		return
	}
	ffmpegPath, err := tools.EnsureFFmpeg()
	if err != nil {
		fmt.Println(err)
		return
	}
	url := "https://www.youtube.com/watch?v=gBdWulutsu8"
	dir := "downloads"
	audioFormat := "mp3"

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // defer means don't run this now, run before the function exit, we can also call it to stop the process
	if err := downloader.DownloadAudioPlaylist(ctx, ytdlpPath, ffmpegPath, url, dir, audioFormat, printLines); err != nil {
		fmt.Println(err)
	}
}
