package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/Abdelrhman1326/Gopull/internal/downloader"
	"github.com/Abdelrhman1326/Gopull/internal/parser"
	"github.com/Abdelrhman1326/Gopull/internal/tools"
)

// the layer between ui and tools logic

func (m Model) fetchDownloadInfo() tea.Cmd {
	return func() tea.Msg {
		var info tools.Info
		var err error

		switch m.engine {
		case audio:
			info, err = tools.FetchAudioInfo(m.url)
		case audioPlaylist:
			info, err = tools.FetchAudioPlaylistInfo(m.url)
		case video:
			info, err = tools.FetchVideoInfo(m.url, string(m.quality))
		case playlist:
			info, err = tools.FetchPlaylistInfo(m.url, string(m.quality))
		default:
			return infoFinishedMsg{
				err: fmt.Errorf("unknown engine: %v", m.engine),
			}
		}

		return infoFinishedMsg{
			err:       err,
			totalSize: info.Size,
			count:     info.Count,
			name:      info.Name,
		}
	}
}

func (m Model) startDownload() tea.Cmd {
	return func() tea.Msg {
		// Use the resolved ffmpeg (bundled or on PATH). FFmpegPath() is only
		// the download target and may not exist.
		ffmpegPath, err := tools.EnsureFFmpeg()
		if err != nil {
			return downloadFinishedMsg{err: fmt.Errorf("ffmpeg not found: %w", err)}
		}

		switch m.engine {
		case audio:
			err = downloader.DownloadAudio(m.ctx, tools.YtdlpPath(), ffmpegPath, m.url, m.dir, "mp3", m.getLine)
		case audioPlaylist:
			err = downloader.DownloadAudioPlaylist(m.ctx, tools.YtdlpPath(), ffmpegPath, m.url, m.dir, "mp3", m.getLine)
		case video:
			err = downloader.DownloadVideo(m.ctx, tools.YtdlpPath(), ffmpegPath, m.url, m.dir, string(m.quality), m.getLine)
		case playlist:
			err = downloader.DownloadPlayList(m.ctx, tools.YtdlpPath(), ffmpegPath, m.url, m.dir, string(m.quality), m.getLine)
		default:
			err = fmt.Errorf("unknown engine: %v", m.engine)
		}

		return downloadFinishedMsg{err: err}
	}
}

// getLine receives one line from the downloader and forwards progress to Update.
func (m Model) getLine(line string) {
	parsed, err := parser.ParseLine(line)
	if err != nil {
		return // ordinary yt-dlp log line, not progress
	}

	switch p := parsed.(type) {
	case parser.PostprocessProgress:
		progress := -1.0 // indeterminate
		if p.Progress != nil {
			progress = *p.Progress / 100 // yt-dlp reports 0-100
		}
		m.Msgs <- downloadProgressMsg{
			status:   p.Postprocessor + " " + p.Status,
			progress: progress,
		}

	case parser.DownloadProgress:
		total := int64(0)
		if p.TotalBytes != nil {
			total = *p.TotalBytes
		} else if p.TotalEstimate != nil {
			total = *p.TotalEstimate
		}
		progress := -1.0 // indeterminate
		if total > 0 {
			progress = float64(p.DownloadedBytes) / float64(total)
		}
		m.Msgs <- downloadProgressMsg{
			status:   p.Status,
			progress: progress,
		}
	}
}
