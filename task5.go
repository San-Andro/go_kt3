package main

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"sync"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: task5 <image_files...>")
		return
	}

	files := os.Args[1:]
	numWorkers := 5 // Fixed number of workers
	jobs := make(chan string, len(files))
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for filename := range jobs {
				processImage(filename)
			}
		}()
	}

	// Send jobs
	for _, f := range files {
		jobs <- f
	}
	close(jobs)

	wg.Wait()
}

func processImage(path string) {
	// Check if it's a regular file
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return
	}

	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	// DecodeConfig only reads metadata (header)
	config, _, err := image.DecodeConfig(file)
	if err != nil {
		// Not an image or unsupported format
		return
	}

	// Output format: <img src="имя_файла" width="ширина" height="высота" />
	// Get only the filename without the path
	name := filepath.Base(path)
	fmt.Printf("<img src=\"%s\" width=\"%d\" height=\"%d\" />\n", name, config.Width, config.Height)
}

