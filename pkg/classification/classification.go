// Package classification defines the page classification contract.
package classification

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/lehigh-university-libraries/htr/pkg/providers"
)

const Prompt = `Classify the visible page. Do not transcribe it. For material choose printed for mechanically printed text, typewritten for typewritten text, manuscript for handwritten text regardless of age, mixed if multiple materials are substantial, none if there is no visible text, or unknown if unsure. For layout choose simple, multi_column, complex, table, image_only, or unknown. For language return the ISO 639-3 three-letter code of the language visible on the page (for example eng or lat), mixed if multiple languages are present, or unknown if no language is visible or you are unsure. Do not infer language from script alone. Return only the requested JSON.`

const Schema = `{"type":"object","properties":{"material":{"type":"string","enum":["printed","typewritten","manuscript","mixed","none","unknown"]},"layout":{"type":"string","enum":["simple","multi_column","complex","table","image_only","unknown"]},"language":{"type":"string"}},"required":["material","layout","language"]}`

type Page struct {
	Material string `json:"material"`
	Layout   string `json:"layout"`
	Language string `json:"language"`
}

func Valid(p Page) bool {
	validLanguage := p.Language == "unknown" || p.Language == "mixed" || (len(p.Language) == 3 && p.Language[0] >= 'a' && p.Language[0] <= 'z' && p.Language[1] >= 'a' && p.Language[1] <= 'z' && p.Language[2] >= 'a' && p.Language[2] <= 'z')
	return validLanguage && containsClass([]string{"printed", "typewritten", "manuscript", "mixed", "none", "unknown"}, p.Material) && containsClass([]string{"simple", "multi_column", "complex", "table", "image_only", "unknown"}, p.Layout)
}

func containsClass(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}

// Classify requests and validates a page classification. The caller configures
// the provider's structured output with Schema before using this function.
func Classify(ctx context.Context, client providers.Client, model string, image providers.Image) (Page, providers.Result, error) {
	result, err := client.Extract(ctx, providers.Request{Model: model, Prompt: Prompt, Image: image})
	if err != nil {
		return Page{}, result, err
	}
	var page Page
	if err := json.Unmarshal([]byte(result.Text), &page); err != nil || !Valid(page) {
		return Page{}, result, errors.New("invalid structured classification response")
	}
	return page, result, nil
}
