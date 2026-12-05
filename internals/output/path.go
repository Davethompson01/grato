
package output

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ResolveOutputPath determines where analysis results should be stored.
//
// If customPath is provided, it uses that path.
// Otherwise, it creates a .grato directory alongside the repository.
func ResolveOutputPath(root string, customPath string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve repository path: %w", err)
	}

	absRoot = filepath.Clean(absRoot)

	var outputPath string

	if strings.TrimSpace(customPath) != "" {
		outputPath, err = filepath.Abs(customPath)
		if err != nil {
			return "", fmt.Errorf("resolve custom output path: %w", err)
		}
	} else {
		projectName := filepath.Base(absRoot)

		outputPath = filepath.Join(
			filepath.Dir(absRoot),
			".grato",
			projectName,
		)
	}

	outputPath = filepath.Clean(outputPath)

	// Ensure output is outside the repository.
	rel, err := filepath.Rel(absRoot, outputPath)
	if err != nil {
		return "", fmt.Errorf("validate output path: %w", err)
	}

	if rel == "." ||
		(rel != ".." &&
			!strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
		return "", fmt.Errorf(
			"output directory must be outside the source repository",
		)
	}

	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return "", fmt.Errorf("create output directory: %w", err)
	}

	return outputPath, nil
}

