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

	fmt.Println(folderPath)
}
