package ffmpeg

import (
	"context"
	"path/filepath"
	"time"
)

// Runner runs the ffmpeg binary.
type Runner struct {
	Path string // absolute path to ffmpeg
}

// New returns a Runner for the given ffmpeg binary.
func New(path string) *Runner {
	abs, _ := filepath.Abs(path)
	return &Runner{Path: abs}
}

// Run starts ffmpeg with args and reports progress while it runs.
// TODO: prepend the base flags: -hide_banner -nostdin -nostats -loglevel error -progress pipe:1 -y.
// TODO: start with exec.CommandContext, read stdout, call onProgress for each parsed block.
// TODO: capture stderr, wait, and remove the output file if ffmpeg fails.
func (r *Runner) Run(
	ctx context.Context,
	total time.Duration,
	args []string,
	onProgress func(Progress),
) error {
	return nil
}
