package img_aiocr

import (
	"fmt"
	"sync"
)

// CLIStats contains the statistics for the CLI. It automatically protects the shared variables with a mutex.
type CLIStats struct {
	SuccessCount int
	FailureCount int
	SkippedCount int
	FailedImages []string

	mu sync.Mutex
}

// NewCLIStats creates a new CLIStats object.
func NewCLIStats() *CLIStats {
	return &CLIStats{
		SuccessCount: 0,
		FailureCount: 0,
		SkippedCount: 0,
		FailedImages: make([]string, 0),
	}
}

// AddSuccess increments the success count.
func (s *CLIStats) AddSuccess() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.SuccessCount++
}

// AddFailure increments the failure count and adds the image path to the failed images.
func (s *CLIStats) AddFailure(imagePath string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.FailedImages = append(s.FailedImages, imagePath)
	s.FailureCount++
}

// AddSkipped increments the skipped count.
func (s *CLIStats) AddSkipped() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.SkippedCount++
}

// Total returns the total number of images processed.
func (s *CLIStats) Total() int {
	return s.SuccessCount + s.FailureCount + s.SkippedCount
}

// PrettyPrint prints the statistics to the console.
func (s *CLIStats) PrettyPrint() {
	fmt.Printf("OCR complete: %d succeeded, %d failed, %d skipped (total %d)\n", s.SuccessCount, s.FailureCount, s.SkippedCount, s.Total())
	if s.FailureCount > 0 {
		fmt.Println("Failed images:")
		for _, p := range s.FailedImages {
			fmt.Printf("- %s\n", p)
		}
	}
}
