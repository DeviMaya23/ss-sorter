package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	folderPath := "."
	if len(os.Args) > 1 {
		folderPath = os.Args[1]
	}

	if err := DetectFolder(folderPath); err != nil {
		log.Fatalf("error: %v", err)
	}

	successCount, failedFiles := SortFiles(folderPath)

	// Print failed files
	for _, filename := range failedFiles {
		fmt.Printf("File %s was unable to be moved.\n", filename)
	}

	// Print summary
	fmt.Printf("Tidied up %d screenshot(s)!\n", successCount)
}
