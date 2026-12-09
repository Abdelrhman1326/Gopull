package main

import "github.com/Abdelrhman1326/Gopull/internal/tests"

func main() {
	tests.TestSetup()
	//tests.TestDownloadVideo()
	tests.TestDownloadAudio()
	tests.TestDownloadAudioSoundCloud()
	//tests.TestDownloadAudioPlaylist()
}
