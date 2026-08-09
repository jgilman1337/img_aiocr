package img_aiocr

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Image represents an image file ready to be sent to the OpenAI API.
type Image struct {
	Path     string
	B64      string
	Mimetype string
}

// NewImage creates a new image from a file path and returns an Image object.
func NewImage(magickPath string, path string) (*Image, error) {
	//Read the image file into a byte slice
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	//Ensure the image actually contains data
	if len(data) == 0 {
		return nil, errors.New("image file is empty")
	}

	//Get the mimetype of the image
	mimetype := http.DetectContentType(data)
	if mimetype != "image/jpeg" && mimetype != "image/png" && mimetype != "image/webp" && mimetype != "image/gif" {
		return nil, errors.New("image file is not a valid image, only JPEG, PNG, WebP, and GIF are supported")
	}

	// If the input is potentially animated (APNG/WebP/GIF), extract only the first frame and OCR that.
	// We re-encode the first frame as PNG so the OCR model sees a static image.
	//
	// APNG detection: APNG files contain an `acTL` chunk.
	if mimetype == "image/webp" || mimetype == "image/gif" || (mimetype == "image/png" && bytes.Contains(data, []byte("acTL"))) {
		firstFramePNG, err := extractFirstFramePNG(magickPath, path)
		if err == nil {
			data = firstFramePNG
			mimetype = "image/png"
		} else {
			// Best-effort: if FFmpeg can't decode/extract the first frame,
			// fall back to the original input so OCR can still try.
		}
	}

	//Encode the image to base64 in the format: data:<mimetype>;base64,<base64 encoded image>
	b64 := fmt.Sprintf(
		"data:%s;base64,%s",
		mimetype,
		base64.StdEncoding.EncodeToString(data),
	)

	return &Image{Path: path, B64: b64, Mimetype: mimetype}, nil
}

// extractFirstFramePNG extracts only the first frame (frame 0) from any supported input
// and returns it as PNG bytes.
//
// Requires ImageMagick (`magick`) to be installed and on PATH.
func extractFirstFramePNG(magickPath string, path string) ([]byte, error) {
	// `input[0]` selects frame 0 from animated formats (GIF/APNG/WebP), and
	// `png:-` writes the encoded PNG to stdout.
	frame0 := fmt.Sprintf("%s[0]", path)
	cmd := exec.Command("magick", frame0, "png:-")

	//Create buffers to capture the stdout and stderr
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	//Run the command and capture the output
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s failed: %w (stderr=%q)", magickPath, err, strings.TrimSpace(stderr.String()))
	}
	if stdout.Len() == 0 {
		return nil, fmt.Errorf("%s produced empty output", magickPath)
	}

	return stdout.Bytes(), nil
}

// BuildImagePaths builds a list of image paths from a directory.
func BuildImagePaths(directory string) ([]string, error) {
	//Get the list of files in the directory
	files, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("read directory: %w", err)
	}

	//Filter the files to only include images
	images := make([]string, 0)
	for _, file := range files {
		if ValidImageExtension(file.Name()) {
			images = append(images, filepath.Join(directory, file.Name()))
		}
	}

	return images, nil
}

// ValidImageExtension checks if the file extension is a valid image extension.
func ValidImageExtension(path string) bool {
	path = strings.ToLower(path)
	return filepath.Ext(path) == ".jpg" || filepath.Ext(path) == ".jpeg" || filepath.Ext(path) == ".png" || filepath.Ext(path) == ".webp" || filepath.Ext(path) == ".gif"
}
