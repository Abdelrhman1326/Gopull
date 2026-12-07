package tools

import (
	"os"
	"os/exec"
)

// updateYtDlp updates yt-dlp in place using its built-in updater
func updateYtDlp() error {
	bin, err := EnsureYtDlp()
	if err != nil {
		return err // yt-dlp isn't in bin/ yet; the caller must install it first
	}

	cmd := exec.Command(bin, "-U")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
