package tests

import (
	"context"
	"fmt"

	"github.com/Abdelrhman1326/Gopull/internal/downloader"
	"github.com/Abdelrhman1326/Gopull/internal/tools"
)

func TestDownloadPlaylist() {
	fmt.Println("testing playlist download engine...")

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
	url := "https://www.youtube.com/playlist?list=PLYEESps429vo2vvoUuAA6-fEDVgeqx3HW"
	dir := "downloads"
	quality := "720"

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // defer means don't run this now, run before the function exit, we can also call it to stop the process
	if err := downloader.DownloadPlayList(ctx, ytdlpPath, ffmpegPath, url, dir, quality, printLines); err != nil {
		fmt.Println(err)
	}
}
