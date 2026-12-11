package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lehigh-university-libraries/htr/pkg/providers"
)

type classificationTestClient struct{ calls int }

func (*classificationTestClient) Name() string { return "test" }
func (c *classificationTestClient) Extract(_ context.Context, _ providers.Request) (providers.Result, error) {
	c.calls++
	return providers.Result{Text: `{"material":"none","layout":"image_only","language":"unknown"}`, EffectiveModel: "test", Usage: providers.UsageInfo{InputTokens: 100, OutputTokens: 10, ThoughtTokens: 2}}, nil
}

func TestClassificationEvaluation(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "page.png"), []byte("image"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "truth.csv")
	if err := os.WriteFile(path, []byte("image,material,layout,language\npage.png,printed,simple,eng\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var output, summary bytes.Buffer
	client := &classificationTestClient{}
	if err := evaluatePageClasses(context.Background(), client, "test", path, &output, &summary); err != nil {
		t.Fatal(err)
	}
	if client.calls != 1 || !strings.Contains(output.String(), "printed,simple,eng,none,image_only,unknown,100,10,2,test") || !strings.Contains(summary.String(), "material: 0/1; layout: 0/1; language: 0/1") {
		t.Fatalf("output %q summary %q", output.String(), summary.String())
	}
	if err := os.WriteFile(path, []byte("image,material,layout,language\npage.png,printed,simple,invalid\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := evaluatePageClasses(context.Background(), client, "test", path, &output, &summary); err == nil || client.calls != 1 {
		t.Fatal("invalid truth accepted or sent to provider")
	}
}

func TestClassificationSampleContainsImages(t *testing.T) {
	var output, summary bytes.Buffer
	client := &classificationTestClient{}
	if err := evaluatePageClasses(context.Background(), client, "test", "../fixtures/classification/scribe-local.csv", &output, &summary); err != nil {
		t.Fatal(err)
	}
	if client.calls != 13 || !strings.Contains(summary.String(), "Pages: 13;") {
		t.Fatalf("calls=%d summary=%q", client.calls, summary.String())
	}
}
