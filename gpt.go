package img_aiocr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

// DefaultSystemPrompt is the default system prompt for the OpenAI API.
const DefaultSystemPrompt = `
You are given an image as a base64 encoded string. Your task is to scan it for readable text.

Set verdict to true if any readable text is visible. When verdict is true, text must be an exact transcription of the visible text. Using newlines is allowed to break up the text into multiple lines and is very much encouraged.
Set verdict to false if no readable text is visible. When verdict is false, text must be an empty string.

Do not infer, summarize, translate, correct, or invent text that does not exist in the image.
`

// NewClient creates a new client for the OpenAI API.
func NewClient(config *Config) *openai.Client {
	client := openai.NewClient(
		option.WithAPIKey(config.APIKey),
		option.WithBaseURL(config.Endpoint),
	)
	return &client
}

// OCRParams contains the parameters for the OCR operation.
type OCRParams struct {
	Client  *openai.Client
	Model   string
	Image   *Image
	Timeout time.Duration
}

// OCRImageWithParams OCRs an image and returns a Result object.
func OCRImage(params *OCRParams) (*Result, error) {
	//Validate the inputs
	if params.Client == nil {
		return nil, errors.New("nil openai client")
	}
	if params.Model == "" {
		return nil, errors.New("missing model")
	}
	if params.Image == nil {
		return nil, errors.New("nil image")
	}
	if params.Timeout == 0 {
		return nil, errors.New("missing timeout")
	}

	//Ask the model to OCR the image and return ONLY JSON matching ResultSchemaJSON
	ctx, cancel := context.WithTimeout(context.Background(), params.Timeout)
	defer cancel()

	resp, err := params.Client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: openai.ChatModel(params.Model),

		//Define the messages to send to the model: system prompt and the image
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(DefaultSystemPrompt),
			openai.UserMessage([]openai.ChatCompletionContentPartUnionParam{
				openai.TextContentPart("OCR this image."),
				openai.ImageContentPart(openai.ChatCompletionContentPartImageImageURLParam{
					URL:    params.Image.B64,
					Detail: "auto",
				}),
			}),
		},

		//Enforce the JSON Schema for the response
		ResponseFormat: openai.ChatCompletionNewParamsResponseFormatUnion{
			OfJSONSchema: &openai.ResponseFormatJSONSchemaParam{
				JSONSchema: openai.ResponseFormatJSONSchemaJSONSchemaParam{
					Name:   "ocr_result",
					Schema: ResultSchemaJSON,
					Strict: openai.Bool(true),
				},
			},
		},
	})

	//Ensure the model returned a valid response and nothing went wrong
	if err != nil {
		return nil, fmt.Errorf("openai ocr request: %w", err)
	}
	if len(resp.Choices) == 0 {
		return nil, errors.New("openai ocr: empty choices")
	}

	//Get the content of the response
	content := resp.Choices[0].Message.Content
	if content == "" {
		return nil, errors.New("openai ocr: empty message content")
	}

	//Unmarshal the content into a Result object
	var out Result
	if err := json.Unmarshal([]byte(content), &out); err != nil {
		return nil, fmt.Errorf("unmarshal ocr result: %w (raw=%q)", err, content)
	}

	//Enforce schema intent to prevent accidental leakage
	if !out.Verdict {
		out.Text = ""
	}

	return &out, nil
}
