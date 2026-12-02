package output

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func WriteJSON(root string, data any) (string, error) {
	outputDir := filepath.Join(root, ".grato")

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("create output directory: %w", err)
	}

	outputPath := filepath.Join(outputDir, "analysis.json")

	// Serialize analysis.
	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal analysis: %w", err)
	}

	// Write to temporary file first.
	tempFile := outputPath + ".tmp"

	if err := os.WriteFile(tempFile, content, 0644); err != nil {
		return "", fmt.Errorf("write temporary file: %w", err)
	}

	// Atomically replace previous analysis.
	if err := os.Rename(tempFile, outputPath); err != nil {
		os.Remove(tempFile)
		return "", fmt.Errorf("save analysis: %w", err)
	}

	return outputPath, nil
}
