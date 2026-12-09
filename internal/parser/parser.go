package parser

import (
	"encoding/json"
	"fmt"
)

func ParseLine(jsonLine string) (any, error) {

	// anonymous struct to check wither the line is a postprocessor line
	linkKind := struct {
		Postprocessor string `json:"postprocessor"`
	}{}

	if err := json.Unmarshal([]byte(jsonLine), &linkKind); err != nil {
		return nil, fmt.Errorf("json parsing failed %w", err)
	}

	if linkKind.Postprocessor != "" {
		// Postprocessor
		var postprocessProgress PostprocessProgress
		if err := json.Unmarshal([]byte(jsonLine), &postprocessProgress); err != nil {
			return nil, fmt.Errorf("postprocess parsing failed: %w", err)
		}
		return postprocessProgress, nil
	} else {
		// DownloadProgress
		var downloadProgress DownloadProgress
		if err := json.Unmarshal([]byte(jsonLine), &downloadProgress); err != nil {
			return nil, fmt.Errorf("download parsing failed: %w", err)
		}
		return downloadProgress, nil
	}
}
