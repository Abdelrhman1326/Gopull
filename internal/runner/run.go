package runner

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"strings"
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

	var lastError string
	for line.Scan() { // scan a full line
		text := line.Text()
		if strings.Contains(text, "ERROR:") {
			lastError = strings.TrimSpace(text)
		}
		onLine(text) // callback function to handle ui updates
	} // the loop ends when there is no more outputs

	if err := cmd.Wait(); err != nil { // return from the function when cmd is done
		// "exit status 1" tells the user nothing; prefer yt-dlp's own message.
		if lastError != "" {
			return fmt.Errorf("%s", lastError)
		}
		return err
	}
	return nil
}
