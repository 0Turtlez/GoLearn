package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// Check if a directory argument was provided
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run appname.go <directory_path> <sort_type>")
		os.Exit(1)
	}

	// Get the directory path from the command-line arguments
	dirPath := os.Args[1]

	fmt.Println("Directory path provided:", dirPath)

	// Call a function to handle the directory (e.g., scan files in that directory)

	sortAlphanumeric(dirPath)
}

func processDirectory(path string) {
	// Here you can process the directory (list files, organize them, etc.)
	fmt.Printf("Processing directory: %s\n", path)
	// Your file handling logic goes here...

}

func sortAlphanumeric(dirPath string) {
	files, _ := os.ReadDir(dirPath)

	for _, file := range files {
		if file.IsDir() {
			continue
		}
		ext := filepath.Ext(file.Name())

		var folder string

		switch ext {
		case ".pdf":
			folder = "DOCUMENTS"
		case ".7z", ".zip":
			folder = "ARCHIVE"
		case ".png", ".jpg", ".webp":

			folder = "PICTURES"
		default:
			folder = "OTHER"
		}
		// Create the folder if it doesn't exist
		folderPath := filepath.Join(dirPath, folder)
		os.MkdirAll(folderPath, os.ModePerm)

		// Move the file into the folder
		oldPath := filepath.Join(dirPath, file.Name())
		newPath := filepath.Join(folderPath, file.Name())
		os.Rename(oldPath, newPath)
	}
}

// Sort Methods
// Alphanumerically
// Extension
// File Size
// File Date
// File Last Accessed
// Random
// Name Legnth
