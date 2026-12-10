package cmd

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/lehigh-university-libraries/htr/pkg/classification"
	"github.com/lehigh-university-libraries/htr/pkg/gemini"
	"github.com/lehigh-university-libraries/htr/pkg/providers"
	"github.com/spf13/cobra"
)

func init() { RootCmd.AddCommand(newClassificationEvalCommand()) }

func newClassificationEvalCommand() *cobra.Command {
	var input, model string
	c := &cobra.Command{Use: "classify-eval", Short: "Evaluate page classification against labeled images", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
		key := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
		if key == "" {
			return fmt.Errorf("GEMINI_API_KEY is required")
		}
		client, err := gemini.NewClient(gemini.Options{APIKey: func(context.Context) (string, error) { return key, nil }, ResponseJSONSchema: json.RawMessage(classification.Schema), MaxOutputTokens: 1024, ThinkingLevel: "minimal", OmitTemperature: true, Timeout: 2 * time.Minute, ErrorOutput: c.ErrOrStderr()})
		if err != nil {
			return err
		}
		return evaluatePageClasses(c.Context(), client, model, input, c.OutOrStdout(), c.ErrOrStderr())
	}}
	c.Flags().StringVar(&input, "csv", "", "CSV with image,material,layout,language columns")
	c.Flags().StringVar(&model, "model", "gemini-3.5-flash-lite", "Gemini model")
	_ = c.MarkFlagRequired("csv")
	return c
}

func evaluatePageClasses(ctx context.Context, client providers.Client, model, path string, out, summary io.Writer) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	reader := csv.NewReader(f)
	header, err := reader.Read()
	if err != nil {
		return err
	}
	if strings.Join(header, ",") != "image,material,layout,language" {
		return fmt.Errorf("expected CSV header image,material,layout,language")
	}
	// Validate every label before making any billable requests.
	type example struct {
		image string
		truth classification.Page
	}
	var examples []example
	for line := 2; ; line++ {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("row %d: %w", line, err)
		}
		truth := classification.Page{Material: row[1], Layout: row[2], Language: row[3]}
		if row[0] == "" || !classification.Valid(truth) {
			return fmt.Errorf("row %d: invalid image or label", line)
		}
		image := row[0]
		if !filepath.IsAbs(image) {
			image = filepath.Join(filepath.Dir(path), image)
		}
		examples = append(examples, example{image, truth})
	}
	if len(examples) == 0 {
		return fmt.Errorf("no labeled examples")
	}
	w := csv.NewWriter(out)
	_ = w.Write([]string{"image", "truth_material", "truth_layout", "truth_language", "predicted_material", "predicted_layout", "predicted_language", "input_tokens", "output_tokens", "thought_tokens", "effective_model"})
	var materialCorrect, layoutCorrect, languageCorrect, totalInput, totalOutput, totalThought int
	for _, e := range examples {
		data, err := readBoundedFile(e.image, 50<<20)
		if err != nil {
			return fmt.Errorf("read image %s: %w", e.image, err)
		}
		mime := http.DetectContentType(data)
		got, result, err := classification.Classify(ctx, client, model, providers.Image{Data: data, MediaType: mime})
		if err != nil {
			return fmt.Errorf("classify %s: %w", e.image, err)
		}
		if got.Layout == e.truth.Layout {
			layoutCorrect++
		}
		if got.Material == e.truth.Material {
			materialCorrect++
		}
		if got.Language == e.truth.Language {
			languageCorrect++
		}
		totalInput += result.Usage.InputTokens
		totalOutput += result.Usage.OutputTokens
		totalThought += result.Usage.ThoughtTokens
		if err := w.Write([]string{e.image, e.truth.Material, e.truth.Layout, e.truth.Language, got.Material, got.Layout, got.Language, strconv.Itoa(result.Usage.InputTokens), strconv.Itoa(result.Usage.OutputTokens), strconv.Itoa(result.Usage.ThoughtTokens), result.EffectiveModel}); err != nil {
			return err
		}
		w.Flush()
		if err := w.Error(); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(summary, "Pages: %d; material: %d/%d; layout: %d/%d; language: %d/%d; input/output/thinking tokens: %d/%d/%d\n", len(examples), materialCorrect, len(examples), layoutCorrect, len(examples), languageCorrect, len(examples), totalInput, totalOutput, totalThought)
	return err
}
