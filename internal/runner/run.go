package runner

import (
	"bufio"
	"context"
	"os/exec"
)

func Run(ctx context.Context, bin string, args []string, onLine func(string)) error {
	cmd := exec.CommandContext(ctx, bin, args...) // describe the command
	out, err := cmd.StdoutPipe()                  // attach the pipe to it's output variables
	if err != nil {                               // checks pipe errors
		return err
	}
	cmd.Stderr = cmd.Stdout // I want yt-dlp to send errors on the same pipe output

	line := bufio.NewScanner(out) // read the pipeline outputs
	if err := cmd.Start(); err != nil {
		return err
	}
	for line.Scan() { // scan a full line
		onLine(line.Text()) // callback function to handle ui updates
	} // the loop ends when there is no more outputs

	return cmd.Wait() // return from the function when cmd is done
}
