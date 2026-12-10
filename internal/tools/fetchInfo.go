package tools

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/Abdelrhman1326/Gopull/internal/runner"
)

// Info describes a media item (or a whole playlist).
type Info struct {
	Name  string  // video title, or playlist title for playlists
	Size  float64 // bytes; total across all entries for playlists
	Count int     // number of items: 1 for a single video/audio, entry count for playlists
}

// printTemplate makes yt-dlp print one compact JSON object per entry, after
// format selection, without downloading anything.
const printTemplate = "%(.{title,playlist_title,filesize,filesize_approx,requested_formats})j"

type ytEntry struct {
	Title          string  `json:"title"`
	PlaylistTitle  string  `json:"playlist_title"`
	Filesize       float64 `json:"filesize"`
	FilesizeApprox float64 `json:"filesize_approx"`
	RequestedFmts  []struct {
		Filesize       float64 `json:"filesize"`
		FilesizeApprox float64 `json:"filesize_approx"`
	} `json:"requested_formats"`
}

// size returns the size of the format(s) yt-dlp selected. Merged downloads
// (video+audio) expose each stream under requested_formats.
func (e ytEntry) size() float64 {
	if len(e.RequestedFmts) > 0 {
		var total float64
		for _, f := range e.RequestedFmts {
			if f.Filesize > 0 {
				total += f.Filesize
			} else {
				total += f.FilesizeApprox
			}
		}
		return total
	}
	if e.Filesize > 0 {
		return e.Filesize
	}
	return e.FilesizeApprox
}

// fetchInfo runs yt-dlp with the given selection flags and aggregates the
// printed entries into one Info.
func fetchInfo(selection []string, url string, playlist bool) (Info, error) {
	ctx := context.Background()
	args := []string{
		"--ignore-config",
		"--no-warnings",
		"--print", printTemplate,
	}
	if playlist {
		args = append(args, "--yes-playlist", "--ignore-errors")
	} else {
		args = append(args, "--no-playlist")
	}
	args = append(args, selection...)
	args = append(args, "--", url)

	var info Info
	count := 0

	err := runner.Run(ctx, YtdlpPath(), args, func(line string) {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "{") {
			return // ignore non-JSON output (e.g. stderr lines)
		}
		var e ytEntry
		if json.Unmarshal([]byte(line), &e) != nil {
			return
		}
		count++
		info.Size += e.size()
		if playlist {
			if info.Name == "" {
				info.Name = e.PlaylistTitle
			}
		} else {
			info.Name = e.Title
		}
	})

	if ctx.Err() != nil {
		return Info{}, ctx.Err()
	}
	if count == 0 {
		if err != nil {
			return Info{}, err
		}
		return Info{}, errors.New("yt-dlp returned no info")
	}
	// A playlist run with --ignore-errors may exit non-zero after skipping
	// broken entries; keep the partial result in that case.
	if err != nil && !playlist {
		return Info{}, err
	}
	if playlist && info.Name == "" {
		info.Name = url
	}
	info.Count = count
	return info, nil
}

// FetchAudioInfo returns the title and size of the best audio stream.
func FetchAudioInfo(url string) (Info, error) {
	return fetchInfo([]string{"-f", "bestaudio/best"}, url, false)
}

// FetchAudioPlaylistInfo returns the playlist title and the total size of the
// best audio stream of every entry.
func FetchAudioPlaylistInfo(url string) (Info, error) {
	return fetchInfo([]string{"-f", "bestaudio/best"}, url, true)
}

// FetchVideoInfo returns the title and size of a single video, selected with
// the same sort as DownloadVideo.
func FetchVideoInfo(url string, quality string) (Info, error) {
	return fetchInfo([]string{"-S", "res:" + quality + ",vcodec:h264,acodec:aac"}, url, false)
}

// FetchPlaylistInfo returns the playlist title and the total size of every
// video, selected with the same sort as DownloadPlayList.
func FetchPlaylistInfo(url string, quality string) (Info, error) {
	return fetchInfo([]string{"-S", "res:" + quality + ",vcodec:h264,acodec:aac"}, url, true)
}
