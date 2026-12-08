package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	yaml "go.yaml.in/yaml/v3"
)

func TestEvalPresets(t *testing.T) {
	old := evalPreset
	t.Cleanup(func() { evalPreset = old })
	for name, preset := range transcriptionPresets {
		t.Run(name, func(t *testing.T) {
			evalPreset = name
			c := &cobra.Command{}
			var config EvalConfig
			if err := applyEvalPreset(c, &config); err != nil {
				t.Fatal(err)
			}
			if config.Provider != "openai-compatible" || config.Model != preset.model || config.MaxOutputTokens <= 0 || config.Endpoint == "" {
				t.Fatalf("incomplete preset: %+v", config)
			}
			if config.ImageOnly != (config.Prompt == "") {
				t.Fatalf("invalid prompt mode: %+v", config)
			}
			if err := validateNormalization(config.Normalize); err != nil {
				t.Fatal(err)
			}
		})
	}
	t.Run("explicit overrides", func(t *testing.T) {
		evalPreset = "lightonocr3-4b-q8"
		c := &cobra.Command{}
		for _, name := range []string{"prompt", "model", "endpoint", "normalize", "max-output-tokens"} {
			c.Flags().String(name, "", "")
			if err := c.Flags().Set(name, "override"); err != nil {
				t.Fatal(err)
			}
		}
		config := EvalConfig{Prompt: "custom", Model: "custom", Endpoint: "https://example.org/v1/chat/completions", Normalize: "none", MaxOutputTokens: 123}
		if err := applyEvalPreset(c, &config); err != nil {
			t.Fatal(err)
		}
		if config.ImageOnly || config.Prompt != "custom" || config.Model != "custom" || config.MaxOutputTokens != 123 || config.Normalize != "none" || config.Endpoint != "https://example.org/v1/chat/completions" {
			t.Fatalf("overrides lost: %+v", config)
		}
	})
	t.Run("unknown", func(t *testing.T) {
		evalPreset = "missing"
		if applyEvalPreset(&cobra.Command{}, &EvalConfig{}) == nil {
			t.Fatal("accepted missing preset")
		}
	})
}

func TestSegmentationPresets(t *testing.T) {
	for _, tt := range []struct{ name, provider, model string }{
		{"ppdoclayout-v3", "ppdoclayout", "PP-DocLayoutV3"},
		{"kraken-blla-2026", "kraken", "models/blla-general-2026.mlmodel"},
		{"kraken-genizah", "kraken", "models/genizah-ktivseg-e10.safetensors"},
		{"layout+kraken-2026", "layout+kraken", "models/blla-general-2026.mlmodel"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := &cobra.Command{}
			var provider, model string
			if err := applySegmentationPreset(c, tt.name, &provider, &model); err != nil {
				t.Fatal(err)
			}
			if provider != tt.provider || model != tt.model {
				t.Fatalf("%s %s", provider, model)
			}
			if _, err := segmentationProvider(provider, model); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestImageOnlyPresetConfigReplay(t *testing.T) {
	old := evalPreset
	t.Cleanup(func() { evalPreset = old })
	evalPreset = "lightonocr3-4b-q8"
	config := EvalConfig{CSVPath: "pages.csv"}
	if err := applyEvalPreset(&cobra.Command{}, &config); err != nil {
		t.Fatal(err)
	}
	data, err := yaml.Marshal(EvalSummary{Config: config})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "eval.yaml")
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	restored, err := loadEvalConfig(file)
	if err != nil {
		t.Fatal(err)
	}
	if !restored.ImageOnly || restored.Prompt != "" || restored.Model != config.Model || restored.Endpoint != config.Endpoint || restored.Normalize != config.Normalize || restored.MaxOutputTokens != config.MaxOutputTokens {
		t.Fatalf("settings lost on replay: %+v", restored)
	}
}
