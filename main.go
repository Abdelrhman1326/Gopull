package main

import (
	"log"

	tea "charm.land/bubbletea/v2"
	"github.com/Abdelrhman1326/Gopull/internal/ui"
)

func main() {
	m := ui.New()
	p := tea.NewProgram(m)

	// Forward background messages into Bubble Tea.
	go func() {
		for msg := range m.Msgs {
			p.Send(msg)
		}
	}()

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}

func test() {
	// tests.TestSetup()
	// tests.TestDownloadVideo()
	// tests.TestDownloadPlaylist()
	// tests.TestDownloadAudio()
	// tests.TestDownloadAudioSoundCloud()
	// tests.TestDownloadAudioPlaylist()
}
