package img_aiocr

import (
	"encoding/json"
	"fmt"

	"github.com/invopop/jsonschema"
	"github.com/tidwall/gjson"
)

// ResultSchemaJSON is the JSON Schema for the Result struct. This is computed once and cached for performance.
var ResultSchemaJSON, _ = ResultSchema()

// Result represents the result of an OCR operation.
type Result struct {
	Verdict bool   `json:"verdict" jsonschema_description:"True when readable text exists in the image"`
	Text    string `json:"text" jsonschema_description:"Exact text transcribed from the image; empty when verdict is false"`
}

// ResultSchema returns the JSON Schema for the Result struct.
func ResultSchema() (map[string]any, error) {
	//Create the JSON Schema from the Result Go struct
	reflector := jsonschema.Reflector{
		DoNotReference: true,
	}
	reflectedSchema := reflector.Reflect(Result{})

	// Convert schema struct -> JSON -> tidwall gjson -> map[string]any,
	// which is the type the OpenAI Go SDK expects
	schemaJSON, err := json.Marshal(reflectedSchema)
	if err != nil {
		return nil, fmt.Errorf("marshal result schema: %w", err)
	}

	return gjson.ParseBytes(schemaJSON).Value().(map[string]any), nil
}
