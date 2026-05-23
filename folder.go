package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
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

// ProcessFileName validates a filename and extracts folder information.
// Expected pattern: ffxiv_ddmmyyyy_hhmmss_xxx.png
// Returns (valid, folder string) where folder is "Month Year" format.
// For invalid inputs, returns (false, "").
func ProcessFileName(filename string) (bool, string) {
	// Check if filename matches the pattern
	pattern := regexp.MustCompile(`^ffxiv_(\d{2})(\d{2})(\d{4})_\d{6}_\d{3}\.png$`)
	matches := pattern.FindStringSubmatch(filename)
	if matches == nil {
		return false, ""
	}

	day, _ := strconv.Atoi(matches[1])
	month, _ := strconv.Atoi(matches[2])
	year, _ := strconv.Atoi(matches[3])

	// Validate day range (1-31)
	if day < 1 || day > 31 {
		return false, ""
	}

	// Validate month range (1-12)
	if month < 1 || month > 12 {
		return false, ""
	}

	folder := fmt.Sprintf("%s %d", time.Month(month), year)
	return true, folder
}

// SortFiles processes all files in a directory, validates them, creates folders,
// and moves valid files to their respective folders.
// Returns count of successfully moved files and slice of filenames that failed.
func SortFiles(folderPath string) (int, []string) {
	files, err := os.ReadDir(folderPath)
	if err != nil {
		return 0, []string{}
	}

	successCount := 0
	var failedFiles []string

	for _, file := range files {
		// Skip directories
		if file.IsDir() {
			continue
		}

		filename := file.Name()
		valid, monthYear := ProcessFileName(filename)
		if !valid {
			continue
		}

		// Create destination folder
		destFolder := filepath.Join(folderPath, monthYear)
		if err := os.MkdirAll(destFolder, 0755); err != nil {
			failedFiles = append(failedFiles, filename)
			continue
		}

		// Move file
		srcPath := filepath.Join(folderPath, filename)
		destPath := filepath.Join(destFolder, filename)
		if err := os.Rename(srcPath, destPath); err != nil {
			failedFiles = append(failedFiles, filename)
			continue
		}

		successCount++
	}

	return successCount, failedFiles
}
