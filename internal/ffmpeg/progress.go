package ffmpeg

import "time"

// Progress is one parsed block from `ffmpeg -progress pipe:1`.
type Progress struct {
	OutTime time.Duration
	Percent float64
	Speed   float64
	FPS     float64
	Done    bool
}

// parseLine reads one key=value line and reports whether a full block is ready.
// TODO: handle out_time_us, speed, fps, and progress=continue|end.
// TODO: compute Percent from total and clamp it to 100.
func parseLine(line string, total time.Duration) (Progress, bool) {
	return Progress{}, false
}
