package tools

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func download(url, dest string) error {
	// make sure bin/ exists
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	// Some hosts answer 200 with an HTML error/landing page instead of the file.
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		return fmt.Errorf("expected a binary, got %q", resp.Header.Get("Content-Type"))
	}

	// Download beside the destination so the final rename is atomic: a failed or
	// truncated transfer must never clobber a binary that already works.
	tmp, err := os.CreateTemp(filepath.Dir(dest), filepath.Base(dest)+".part-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once the rename below succeeds

	written, err := io.Copy(tmp, resp.Body)
	if err != nil {
		tmp.Close()
		return err
	}
	// A connection dropped mid-stream can end io.Copy with no error, so check
	// the byte count against the advertised size before trusting the file.
	if resp.ContentLength >= 0 && written != resp.ContentLength {
		tmp.Close()
		return fmt.Errorf("short read: got %d of %d bytes", written, resp.ContentLength)
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	// make it runnable on macOS/Linux (harmless on Windows)
	if err := os.Chmod(tmpName, 0o755); err != nil {
		return err
	}
	return os.Rename(tmpName, dest)
}
