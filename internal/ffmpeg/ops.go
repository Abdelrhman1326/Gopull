package ffmpeg

import (
	"context"
	"time"
)

// AudioOptions describes an audio-only output.
type AudioOptions struct {
	Format   string // "mp3", "m4a", "opus", "wav"
	Bitrate  string // "192k"
	Channels int    // 0 = keep source
}

// Merge remuxes a video and an audio file into out without re-encoding.
// TODO: ffmpeg -i video -i audio -map 0:v:0 -map 1:a:0 -c copy out
func (r *Runner) Merge(
	ctx context.Context,
	video, audio, out string,
	total time.Duration,
	onProgress func(Progress),
) error {
	return nil
}

// ExtractAudio writes an audio-only file from in.
// TODO: ffmpeg -i in -vn -c:a <codec> [-b:a <bitrate>] [-ac <channels>] out
func (r *Runner) ExtractAudio(
	ctx context.Context,
	in, out string,
	o AudioOptions,
	total time.Duration,
	onProgress func(Progress),
) error {
	return nil
}
