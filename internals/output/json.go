package output

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Davethompson01/grato.git/internals/models"
)

type FileAnalysis struct {
	File  string        `json:"file"`
	Nodes []models.Node `json:"nodes"`
}

type GraphAnalysis struct {
	Nodes []models.Node `json:"nodes"`
	Edges []models.Edge `json:"edges"`
}

func Write(root string, outputRoot string, nodes []models.Node, edges []models.Edge) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}

	absOutput, err := filepath.Abs(outputRoot)
	if err != nil {
		return err
	}

	repoName := filepath.Base(absRoot)
	repoOutput := filepath.Join(absOutput, repoName)

	// Prevent output from being written inside the source repository.
	rel, err := filepath.Rel(absRoot, repoOutput)
	if err != nil {
		return err
	}

	if rel == "." || (!strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != "..") {
		return fmt.Errorf("output directory must be outside the source repository")
	}

	files := make(map[string][]models.Node)

	for _, node := range nodes {
		if node.File == "" {
			continue
		}

		file, err := filepath.Abs(node.File)
		if err != nil {
			return err
		}

		relFile, err := filepath.Rel(absRoot, file)
		if err != nil {
			return err
		}

		// Ignore files outside the repository.
		if relFile == ".." || strings.HasPrefix(relFile, ".."+string(filepath.Separator)) {
			continue
		}

		files[relFile] = append(files[relFile], node)
	}

	for relativeFile, fileNodes := range files {
		relativeDir := filepath.Dir(relativeFile)
		filename := strings.TrimSuffix(
			filepath.Base(relativeFile),
			filepath.Ext(relativeFile),
		) + ".json"

		outputFile := filepath.Join(repoOutput, relativeDir, filename)

		if err := os.MkdirAll(filepath.Dir(outputFile), 0755); err != nil {
			return err
		}

		data := FileAnalysis{
			File:  relativeFile,
			Nodes: fileNodes,
		}

		if err := writeJSON(outputFile, data); err != nil {
			return err
		}
	}

	// Write repository-level graph.
	graph := GraphAnalysis{
		Nodes: nodes,
		Edges: edges,
	}

	if err := writeJSON(filepath.Join(repoOutput, "graph.json"), graph); err != nil {
		return err
	}

	return nil
}

func writeJSON(path string, data any) error {
	file, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, file, 0644)
}

// func WriteJSON(root string, data any) (string, error) {
// 	outputDir := filepath.Join(root, ".grato")

// 	if err := os.MkdirAll(outputDir, 0755); err != nil {
// 		return "", fmt.Errorf("create output directory: %w", err)
// 	}

// 	outputPath := filepath.Join(outputDir, "analysis.json")

// 	// Serialize analysis.
// 	content, err := json.MarshalIndent(data, "", "  ")
// 	if err != nil {
// 		return "", fmt.Errorf("marshal analysis: %w", err)
// 	}

// 	// Write to temporary file first.
// 	tempFile := outputPath + ".tmp"

// 	if err := os.WriteFile(tempFile, content, 0644); err != nil {
// 		return "", fmt.Errorf("write temporary file: %w", err)
// 	}

// 	// Atomically replace previous analysis.
// 	if err := os.Rename(tempFile, outputPath); err != nil {
// 		os.Remove(tempFile)
// 		return "", fmt.Errorf("save analysis: %w", err)
// 	}

// 	return outputPath, nil
// }
