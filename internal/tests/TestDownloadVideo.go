package tests

import (
	"context"
	"fmt"

	"github.com/Abdelrhman1326/Gopull/internal/downloader"
	"github.com/Abdelrhman1326/Gopull/internal/tools"
)

func TestDownloadVideo() {
	fmt.Println("testing video download engine...")

	ytdlpPath, err := tools.EnsureYtDlp()
	ffmpegPath, err := tools.EnsureFFmpeg()
	if err != nil {
		fmt.Println(err)
		return
	}
	url := "https://www.youtube.com/watch?v=lf6bJjdduok"
	dir := "downloads"
	quality := "1080"

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // defer means don't run this now, run before the function exit, we can also call it to stop the process
	if err := downloader.DownloadVideo(ctx, ytdlpPath, ffmpegPath, url, dir, quality, printLines); err != nil {
		fmt.Println(err)
	}
}

func printLines(line string) {
	fmt.Println(line)
}
