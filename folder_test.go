package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectFolder_ValidDirectory(t *testing.T) {
	// Use current directory as a known valid directory
	tempDir := t.TempDir()

	err := DetectFolder(tempDir)
	if err != nil {
		t.Fatalf("expected no error for valid directory, got: %v", err)
	}
}

func TestDetectFolder_DirectoryNotFound(t *testing.T) {
	nonExistentPath := "/this/path/does/not/exist/at/all"

	err := DetectFolder(nonExistentPath)
	if err == nil {
		t.Fatal("expected error for non-existent directory, got nil")
	}

	if err.Error() != "path not found" {
		t.Fatalf("expected error message 'path not found', got: %v", err)
	}
}

func TestDetectFolder_FileInsteadOfDirectory(t *testing.T) {
	tempFile, err := os.CreateTemp("", "testfile")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	err = DetectFolder(tempFile.Name())
	if err == nil {
		t.Fatal("expected error when path is a file, got nil")
	}

	if err.Error() != "path not found" {
		t.Fatalf("expected error message 'path not found', got: %v", err)
	}
}

func TestProcessFileName_ValidInput(t *testing.T) {
	valid, folder := ProcessFileName("ffxiv_03042020_112211_303.png")

	if !valid {
		t.Fatal("expected valid to be true for correct filename format")
	}

	if folder != "April 2020" {
		t.Fatalf("expected folder 'April 2020', got: %s", folder)
	}
}

func TestProcessFileName_InvalidInput(t *testing.T) {
	valid, folder := ProcessFileName("screenshot_03042020_112211_303.png")

	if valid {
		t.Fatal("expected valid to be false for incorrect filename format")
	}

	if folder != "" {
		t.Fatalf("expected empty folder string, got: %s", folder)
	}
}

func TestSortFiles_SuccessfulSort(t *testing.T) {
	tempDir := t.TempDir()

	// Create a valid screenshot file
	validFile := "ffxiv_15062024_100000_001.png"
	validPath := filepath.Join(tempDir, validFile)
	if err := os.WriteFile(validPath, []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	successCount, failedFiles := SortFiles(tempDir)

	if successCount != 1 {
		t.Fatalf("expected 1 successful sort, got: %d", successCount)
	}

	if len(failedFiles) != 0 {
		t.Fatalf("expected no failed files, got: %v", failedFiles)
	}

	// Verify file was moved to the correct folder
	expectedFolder := filepath.Join(tempDir, "June 2024")
	expectedPath := filepath.Join(expectedFolder, validFile)
	if _, err := os.Stat(expectedPath); err != nil {
		t.Fatalf("expected file to be moved to %s, but it wasn't", expectedPath)
	}
}

func TestSortFiles_NoValidImages(t *testing.T) {
	tempDir := t.TempDir()

	// Create invalid files
	invalidFile1 := "screenshot.png"
	invalidFile2 := "image.jpg"
	if err := os.WriteFile(filepath.Join(tempDir, invalidFile1), []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, invalidFile2), []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	successCount, failedFiles := SortFiles(tempDir)

	if successCount != 0 {
		t.Fatalf("expected 0 successful sorts, got: %d", successCount)
	}

	if len(failedFiles) != 0 {
		t.Fatalf("expected no failed files (invalid files are skipped), got: %v", failedFiles)
	}
}

func TestSortFiles_PartialFailure(t *testing.T) {
	tempDir := t.TempDir()

	// Create one valid file
	validFile := "ffxiv_20012025_140530_505.png"
	validPath := filepath.Join(tempDir, validFile)
	if err := os.WriteFile(validPath, []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create valid test file: %v", err)
	}

	// Create one invalid file
	invalidFile := "screenshot.png"
	invalidPath := filepath.Join(tempDir, invalidFile)
	if err := os.WriteFile(invalidPath, []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create invalid test file: %v", err)
	}

	successCount, failedFiles := SortFiles(tempDir)

	if successCount != 1 {
		t.Fatalf("expected 1 successful sort, got: %d", successCount)
	}

	if len(failedFiles) != 0 {
		t.Fatalf("expected no failed files (invalid files are skipped), got: %v", failedFiles)
	}

	// Verify valid file was moved
	expectedFolder := filepath.Join(tempDir, "January 2025")
	expectedPath := filepath.Join(expectedFolder, validFile)
	if _, err := os.Stat(expectedPath); err != nil {
		t.Fatalf("expected valid file to be moved to %s, but it wasn't", expectedPath)
	}

	// Verify invalid file still exists in root
	if _, err := os.Stat(invalidPath); err != nil {
		t.Fatalf("expected invalid file to remain in root directory")
	}
}

