package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/jgilman1337/img_aiocr"
	"github.com/jessevdk/go-flags"
	"github.com/openai/openai-go/v3"
)

func main() {
	//Parse the arguments
	args, err := img_aiocr.ParseArgs()
	if err != nil {
		// `go-flags` prints help text automatically for `--help`, then returns
		// a sentinel error of type `flags.ErrHelp`. Avoid printing the returned
		// error again (which causes help to appear twice).
		var flagsErr *flags.Error
		if errors.As(err, &flagsErr) && flagsErr.Type == flags.ErrHelp {
			os.Exit(0)
		}
		log.Fatalf("Failed to parse arguments: %v", err)
	}

	//Read the options from the configuration file
	config, err := img_aiocr.ReadConfig(args.ConfigFile)
	if err != nil {
		log.Fatalf("Failed to read configuration from configuration file: %v", err)
	}

	//Create a new client for the OpenAI API
	client := img_aiocr.NewClient(config)

	//Scan the images directory for images
	imagePaths, err := img_aiocr.BuildImagePaths(args.ImagesDirectory)
	if err != nil {
		log.Fatalf("Failed to scan images directory: %v", err)
	}

	//Run the OCR operations using a worker pool.
	threads := args.Threads
	if threads < 1 {
		threads = 1
	}

	//Create a new stats object to track the statistics
	stats := img_aiocr.NewCLIStats()

	//Create a wait group and jobs channel to wait for all the threads to finish
	jobs := make(chan string)
	var wg sync.WaitGroup
	wg.Add(threads)
	for i := 0; i < threads; i++ {
		go func(workerID int) {
			defer wg.Done()
			for imagePath := range jobs {
				//If we already have an OCR output file for this image, skip processing; no need to re-run if the result is already known
				outputFilePath := filepath.Join(args.OCROutputDirectory, filepath.Base(imagePath)+".txt")
				if _, err := os.Stat(outputFilePath); err == nil {
					stats.AddSkipped()
					continue
				}

				//Run the OCR operation
				if err := runOCR(client, config, imagePath, args.OCROutputDirectory); err != nil {
					log.Printf("[worker %d] ocr failed for %s: %v", workerID, imagePath, err)
					stats.AddFailure(imagePath)
				} else {
					stats.AddSuccess()
				}
			}
		}(i)
	}

	//Send the jobs to the worker pool
	for _, imagePath := range imagePaths {
		jobs <- imagePath
	}
	close(jobs)

	//Wait for all the threads to finish
	wg.Wait()

	//Print the results
	stats.PrettyPrint()
}

// Runs an OCR operation on a single image and writes the result to the output directory.
func runOCR(client *openai.Client, config *img_aiocr.Config, imagePath string, outputDirectory string) error {
	//Create a new image from the image path
	//This "lazy loading" of the image is necessary to avoid loading all images into memory at once
	image, err := img_aiocr.NewImage(config.ImageMagickPath, imagePath)
	if err != nil {
		return fmt.Errorf("failed to create new image: %w", err)
	}

	//OCR the image with OpenAI
	result, err := img_aiocr.OCRImage(&img_aiocr.OCRParams{
		Client:  client,
		Model:   config.Model,
		Image:   image,
		Timeout: time.Duration(config.Timeout) * time.Second,
	})
	if err != nil {
		return fmt.Errorf("failed to OCR image: %w", err)
	}

	//Write the result to the output file only if the result is true
	if result.Verdict {
		outputFilePath := filepath.Join(outputDirectory, filepath.Base(imagePath)+".txt")
		if err := os.WriteFile(outputFilePath, []byte(result.Text), 0644); err != nil {
			return fmt.Errorf("%s: failed to write result to output file: %w", filepath.Base(imagePath), err)
		}
	}

	return nil
}
