package parser

import (
	"encoding/json"
	"fmt"
	"strings"
)

// normalizeLine strips the progress-template prefix yt-dlp adds, so lines like
// `download:{...}` and `postprocess:{...}` are parsed as plain JSON.
func normalizeLine(line string) string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "download:")
	line = strings.TrimPrefix(line, "postprocess:")
	return line
}

// IsPostprocessLine reports whether a progress line is a postprocess line.
func IsPostprocessLine(jsonLine string) (bool, error) {
	jsonLine = normalizeLine(jsonLine)

	probe := struct {
		Postprocessor string `json:"postprocessor"`
	}{}

	if err := json.Unmarshal([]byte(jsonLine), &probe); err != nil {
		return false, fmt.Errorf("json parsing failed: %w", err)
	}
	return probe.Postprocessor != "", nil
}

func ParseLine(jsonLine string) (any, error) {
	jsonLine = normalizeLine(jsonLine)

	isPost, err := IsPostprocessLine(jsonLine)
	if err != nil {
		return nil, err
	}

	if isPost {
		var p PostprocessProgress
		if err := json.Unmarshal([]byte(jsonLine), &p); err != nil {
			return nil, fmt.Errorf("postprocess parsing failed: %w", err)
		}
		return p, nil
	}

	var d DownloadProgress
	if err := json.Unmarshal([]byte(jsonLine), &d); err != nil {
		return nil, fmt.Errorf("download parsing failed: %w", err)
	}
	return d, nil
}
