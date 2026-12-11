package ui

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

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
			stage:    "postprocess",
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
			status:        p.Status,
			progress:      progress,
			stage:         m.downloadStage(p),
			playlistIndex: playlistItemIndex(p),
		}
	}
}

// playlistIndexPrefix matches the `001 - ` prefix produced by the playlist
// output templates (see %(playlist_index)03d in the downloader).
var playlistIndexPrefix = regexp.MustCompile(`^(\d+) - `)

// playlistItemIndex extracts the 1-based item number from a playlist filename,
// returning 0 for single videos (whose output template has no index prefix).
func playlistItemIndex(p parser.DownloadProgress) int {
	name := p.Filename
	if name == "" {
		name = p.TempFilename
	}

	match := playlistIndexPrefix.FindStringSubmatch(filepath.Base(name))
	if match == nil {
		return 0
	}

	index, err := strconv.Atoi(match[1])
	if err != nil {
		return 0
	}
	return index
}

// downloadStage tells whether the current file is the video stream or the
// separate audio track. yt-dlp downloads them one after the other when a merge
// is needed, so the progress restarts at 0 for the second file.
func (m Model) downloadStage(p parser.DownloadProgress) string {
	if m.engine == audio || m.engine == audioPlaylist {
		return "audio"
	}

	name := p.TempFilename
	if name == "" {
		name = p.Filename
	}
	name = strings.TrimSuffix(name, ".part")

	switch strings.ToLower(filepath.Ext(name)) {
	case ".m4a", ".mp3", ".opus", ".ogg", ".flac", ".wav", ".aac", ".weba":
		return "audio"
	default:
		return "video"
	}
}
