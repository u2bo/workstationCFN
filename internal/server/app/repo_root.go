package app

import (
	"fmt"
	"os"
	"path/filepath"
)

func FindRepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return FindRepoRootFrom(dir)
}

func FindRepoRootFrom(startDir string) (string, error) {
	dir := startDir
	for {
		candidate := filepath.Join(dir, "migrations", "0001_init_schema.sql")
		if _, err := os.Stat(candidate); err == nil {
			return dir, nil
		}
		next := filepath.Dir(dir)
		if next == dir {
			return "", fmt.Errorf("could not locate repository root from %s", startDir)
		}
		dir = next
	}
}
