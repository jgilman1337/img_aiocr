# img_aiocr

`img_aiocr` is a small Go CLI that performs OCR on image files using an OpenAI vision model.

It uses structured JSON output to produce a `Result` with:
- `verdict` (whether any readable text was found)
- `text` (exact transcription when `verdict` is `true`, otherwise empty)

## Requirements

- Go 1.25+
- An OpenAI API key
- ImageMagick (`magick`) on your `PATH`  
  (used to extract the *first frame only* for animated inputs, then OCR runs on the extracted PNG)

## Configuration

`config.yaml` (default path: `~/img_aiocr.yaml`) supports:

- `endpoint`: OpenAI base URL (default: `https://api.openai.com/v1`)
- `api_key`: your OpenAI API key
- `model`: vision-capable model (e.g. `gpt-4o-mini`)
- `timeout`: request timeout in seconds
- `imagemagick_path`: usually `magick`

Environment variable overrides are supported:
- `ENDPOINT`, `API_KEY`, `MODEL`, `TIMEOUT`, `IMAGE_MAGICK_PATH`

## Usage

From the repo root:

```bash
go run ./cmd -c config.yaml -i ./test_images -o ./out -t 4
```

CLI flags:
- `-c, --config-file`: config YAML path (default: `~/img_aiocr.yaml`)
- `-i, --images-directory`: directory to scan for images
- `-o, --output-directory`: directory to write OCR results
- `-t, --threads`: number of concurrent workers

## Building a Binary

From the repo root:

```bash
go build -o img_aiocr ./cmd
```

Then run:

```bash
./img_aiocr -c config.yaml -i ./test_images -o ./out -t 4
```

## Cross-compiling

This project is pure Go, so cross-compiling is typically straightforward.

Examples:

```bash
# Windows x86_64
GOOS=windows GOARCH=amd64 go build -o img_aiocr.exe ./cmd

# Linux ARM64
GOOS=linux GOARCH=arm64 go build -o img_aiocr ./cmd

# (Optional) fully static-ish builds
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o img_aiocr ./cmd
```

Note: the runtime still needs ImageMagick (`magick`) available at `imagemagick_path` on the target system if you’re OCR’ing animated formats.

## Output

For each input image, the program writes:

`<output-directory>/<image-base-name>.txt`

Only images where the model returns `verdict=true` will produce a non-empty output file.

## Caching (skip work)

Before OCR runs, the CLI checks whether the expected `.txt` output file already exists.
- If it exists, the image is skipped and counted as “skipped”.
- If it doesn’t exist, OCR is performed and results are written (when `verdict=true`).

At the end you’ll see a summary of succeeded / failed / skipped images.

