package img_aiocr

import (
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
	"go.yaml.in/yaml/v4"
)

// Contains the options for the program.
type Config struct {
	Endpoint        string `env:"ENDPOINT" json:"endpoint" yaml:"endpoint"`
	APIKey          string `env:"API_KEY" json:"api_key" yaml:"api_key"`
	Model           string `env:"MODEL" json:"model" yaml:"model"`
	Timeout         uint   `env:"TIMEOUT" json:"timeout" yaml:"timeout"`
	ImageMagickPath string `env:"IMAGE_MAGICK_PATH" json:"imagemagick_path" yaml:"imagemagick_path"`
}

// DefaultConfig returns the default configuration for the program.
func DefaultConfig() *Config {
	return &Config{
		Endpoint:        "https://api.openai.com/v1",
		Timeout:         30,
		ImageMagickPath: "magick",
	}
}

// ReadOptions reads the options from a file and returns them as a Config object, prioritizing environment variables over the YAML configuration file.
func ReadConfig(path string) (*Config, error) {
	//Create a default options object
	config := DefaultConfig()

	//Read the options from the file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read options file: %w", err)
	}

	//Unmarshal the options from the file
	if err := yaml.Unmarshal([]byte(data), config); err != nil {
		return nil, fmt.Errorf("unmarshal options from file: %w", err)
	}

	// Override values with environment variables if present
	// YAML remains the source of truth unless the corresponding env var is set
	if err := env.ParseWithOptions(config, env.Options{
		SetDefaultsForZeroValuesOnly: true,
	}); err != nil {
		return nil, fmt.Errorf("parse env: %w", err)
	}

	return config, nil
}
