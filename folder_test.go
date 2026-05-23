package main

import (
	"os"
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
