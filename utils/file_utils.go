package utils

import (
	"os"
	"path/filepath"
	"strings"
)

func ReadFile(path string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	filepath := filepath.Join(dir, path)
	data, err := os.ReadFile(filepath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func SplitLines(data string) []string {
	return strings.Split(strings.TrimSpace(data), "\n")
}
