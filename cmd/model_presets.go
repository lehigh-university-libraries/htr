package cmd

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// Presets select request defaults, not weights or a model server lifecycle.
type transcriptionPreset struct {
	model, prompt, normalize, endpoint string
	tokens                             int
	imageOnly                          bool
}

const diplomaticPrompt = "Transcribe the visible text in natural reading order. Preserve spelling, punctuation, line breaks and original character forms. Do not translate, correct, complete or describe the text. Return only the transcription."

var transcriptionPresets = map[string]transcriptionPreset{
	"genizah-v21b":      {model: "isaacmg/qwen3-vl-8b-hebrew-v21b-ckpt", prompt: diplomaticPrompt, tokens: 3072, endpoint: "http://localhost:8085/v1/chat/completions"},
	"genizah-v22a":      {model: "isaacmg/qwen3-vl-8b-hebrew-v22a-ckpt", prompt: diplomaticPrompt, tokens: 3072, endpoint: "http://localhost:8085/v1/chat/completions"},
	"glm-ocr":           {model: "glm-ocr", prompt: "Text Recognition:", tokens: 2048},
	"chandra2-q4":       {model: "chandra2-q4", prompt: "OCR this image to HTML.", normalize: "markdown", tokens: 8192},
	"chandra2-q8":       {model: "chandra2-q8", prompt: "OCR this image to HTML.", normalize: "markdown", tokens: 8192},
	"lightonocr3-1b-q8": {model: "lightonocr3-1b-q8", imageOnly: true, normalize: "markdown", tokens: 8192},
	"lightonocr3-4b-q4": {model: "lightonocr3-4b-q4", imageOnly: true, normalize: "markdown", tokens: 4096},
	"lightonocr3-4b-q8": {model: "lightonocr3-4b-q8", imageOnly: true, normalize: "markdown", tokens: 4096},
	"lightonocr3-0.8b":  {model: "lightonai/LightOnOCR-3-0.8B", imageOnly: true, normalize: "markdown", tokens: 8192, endpoint: "http://localhost:8086/v1/chat/completions"},
	"lightonocr3-1b":    {model: "lightonai/LightOnOCR-3-1B", imageOnly: true, normalize: "markdown", tokens: 8192, endpoint: "http://localhost:8087/v1/chat/completions"},
	"ovisocr3":          {model: "ovisocr3-f16", prompt: "Read all text in natural reading order. Preserve it exactly. Output plain text only, without markup, coordinates or commentary.", tokens: 2048},
	"qwen35-4b":         {model: "qwen35-4b-q8", prompt: diplomaticPrompt, tokens: 3072},
	"dots-mocr":         {model: "dots-mocr-q8", prompt: "Extract the text content from this image.", normalize: "markdown", tokens: 8192},
	"paddleocr-vl":      {model: "OpenGryd/PaddleOCR-VL-1.6-MLX-16bit", prompt: "OCR:", tokens: 2048, endpoint: "http://localhost:8081/v1/chat/completions"},
	"rapidocr":          {model: "rapidocr:en", prompt: "OCR", tokens: 4096, endpoint: "http://localhost:8771/v1/chat/completions"},
	"tesseract":         {model: "tesseract:eng", prompt: "OCR", tokens: 8192, endpoint: "http://localhost:8771/v1/chat/completions"},
	"kotenocr":          {model: "ndlkotenocr-lite", prompt: "OCR", tokens: 4096, endpoint: "http://localhost:8770/v1/chat/completions"},
	"nemotron-parse":    {model: "geoHeil/Nemotron-3.5-Parse-MLX-bf16", prompt: "</s><s><predict_bbox><predict_classes><output_markdown><predict_text_in_pic>", normalize: "markdown", tokens: 8192, endpoint: "http://localhost:8083/v1/chat/completions"},
	"mineru":            {model: "mineru-vlm", prompt: "OCR", tokens: 8192, endpoint: "http://localhost:8772/v1/chat/completions"},
}

var evalPreset string

func init() {
	names := make([]string, 0, len(transcriptionPresets))
	for name := range transcriptionPresets {
		names = append(names, name)
	}
	slices.Sort(names)
	evalCmd.Flags().StringVar(&evalPreset, "preset", "", "Transcription defaults: "+strings.Join(names, ", "))
	evalCmd.MarkFlagsMutuallyExclusive("preset", "config")
}

func applyEvalPreset(cmd *cobra.Command, config *EvalConfig) error {
	if evalPreset == "" {
		return nil
	}
	preset, ok := transcriptionPresets[evalPreset]
	if !ok {
		return fmt.Errorf("unknown transcription preset %q (see eval --help)", evalPreset)
	}
	if cmd.Flags().Changed("provider") && config.Provider != "openai-compatible" {
		return fmt.Errorf("--preset requires provider openai-compatible")
	}
	config.Provider = "openai-compatible"
	if !cmd.Flags().Changed("model") {
		config.Model = preset.model
	}
	if !cmd.Flags().Changed("prompt") {
		config.Prompt = preset.prompt
		config.ImageOnly = preset.imageOnly
	}
	if !cmd.Flags().Changed("normalize") {
		config.Normalize = preset.normalize
		if config.Normalize == "" {
			config.Normalize = "none"
		}
	}
	if !cmd.Flags().Changed("max-output-tokens") && !cmd.Flags().Changed("gemini-max-output-tokens") {
		config.MaxOutputTokens = preset.tokens
	}
	if !cmd.Flags().Changed("endpoint") {
		config.Endpoint = preset.endpoint
		if config.Endpoint == "" {
			config.Endpoint = "http://localhost:8090/v1/chat/completions"
		}
	}
	if !cmd.Flags().Changed("timeout") {
		config.Timeout = 15 * time.Minute
	}
	return nil
}

// applySegmentationPreset resolves named experiment inputs to existing adapters.
func applySegmentationPreset(c *cobra.Command, name string, provider, model *string) error {
	if name == "" {
		return nil
	}
	var p, m string
	switch name {
	case "ppdoclayout-v3":
		p, m = "ppdoclayout", "PP-DocLayoutV3"
	case "kraken-blla-2026":
		p, m = "kraken", "models/blla-general-2026.mlmodel"
	case "kraken-genizah":
		p, m = "kraken", "models/genizah-ktivseg-e10.safetensors"
	case "layout+kraken-2026":
		p, m = "layout+kraken", "models/blla-general-2026.mlmodel"
	default:
		return fmt.Errorf("unknown segmentation preset %q", name)
	}
	if c.Flags().Changed("provider") && *provider != p {
		return fmt.Errorf("preset %s requires provider %s", name, p)
	}
	*provider = p
	if !c.Flags().Changed("model") {
		*model = m
	}
	return nil
}

func addSegmentationPreset(c *cobra.Command, value *string) {
	c.Flags().StringVar(value, "preset", "", "Segmentation defaults: ppdoclayout-v3, kraken-blla-2026, kraken-genizah, layout+kraken-2026")
}
