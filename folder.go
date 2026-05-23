package main

import (
	"fmt"
	"os"
)

// DetectFolder validates if the given path is a valid directory.
// Returns an error with message "path not found" if the directory does not exist.
func DetectFolder(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("path not found")
		}
		return fmt.Errorf("path not found")
	}

	if !info.IsDir() {
		return fmt.Errorf("path not found")
	}

	return nil
}
