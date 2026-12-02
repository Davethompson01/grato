package scanner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Result struct {
	Root  string   `json:"root"`
	Files []string `json:"files"`
	Count int      `json:"count"`
}

func Scan(root string) (*Result, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, err
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("repository path is not a directory")
	}

	result := &Result{
		Root:  absRoot,
		Files: []string{},
	}

	err = filepath.WalkDir(absRoot, func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}

		// if entry.IsDir() {
		// 	name := entry.Name()

		// 	if name == ".git" ||
		// 		name == "vendor" ||
		// 		name == "node_modules" {
		// 		return filepath.SkipDir
		// 	}

		// 	return nil
		// }

		if entry.IsDir() {
			ignoredDirs := map[string]bool{
				".git":         true,
				".grato":       true,
				"vendor":       true,
				"node_modules": true,
				"dist":         true,
				"build":        true,
				"coverage":     true,
			}

			if ignoredDirs[entry.Name()] {
				return filepath.SkipDir
			}

			return nil
		}

		if filepath.Ext(path) != ".go" {
			return nil
		}

		// Ignore Go test files for our initial scan.
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}

		result.Files = append(result.Files, path)

		return nil
	})

	if err != nil {
		return nil, err
	}

	result.Count = len(result.Files)

	return result, nil
}
