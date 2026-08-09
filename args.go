package img_aiocr

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/jessevdk/go-flags"
)

// Args represents the arguments for the CLI tool.
type Args struct {
	Threads            int    `short:"t" long:"threads" description:"Number of threads to use for the OCR"`
	ImagesDirectory    string `short:"i" long:"images-directory" description:"Directory to scan for images"`
	OCROutputDirectory string `short:"o" long:"output-directory" description:"Directory to write the OCR results to"`
	ConfigFile         string `short:"c" long:"config-file" description:"Path to the configuration file"`
}

// DefaultArgs returns the default arguments for the CLI tool.
func DefaultArgs() *Args {
	//Get the user's home directory
	userHomeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("Failed to get user home directory: %v", err)
	}

	//Get the current working directory
	currentDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Failed to get current working directory: %v", err)
	}

	return &Args{
		Threads:            1,
		ImagesDirectory:    currentDir,
		OCROutputDirectory: currentDir,
		ConfigFile:         filepath.Join(userHomeDir, "img_aiocr.yaml"),
	}
}

// ParseArgs parses the arguments and returns them as a Args object.
func ParseArgs() (*Args, error) {
	//Create a default arguments object
	args := DefaultArgs()

	//Parse the arguments
	if _, err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("parse args: %w", err)
	}

	//Ensure the input and output directories are valid
	if _, err := os.Stat(args.ImagesDirectory); os.IsNotExist(err) {
		return nil, fmt.Errorf("images directory does not exist: %w", err)
	}
	if _, err := os.Stat(args.OCROutputDirectory); os.IsNotExist(err) {
		return nil, fmt.Errorf("output directory does not exist: %w", err)
	}

	//Ensure the config file exists
	if _, err := os.Stat(args.ConfigFile); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file does not exist: %w", err)
	}

	//Ensure threads is a positive integer greater than 0 and less than or equal to 10
	const maxThreads = 10
	if args.Threads <= 0 || args.Threads > maxThreads {
		return nil, fmt.Errorf("threads must be a positive integer greater than 0 and less than or equal to %d", maxThreads)
	}

	return args, nil
}
