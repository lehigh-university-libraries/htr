package classification

import (
	"context"
	"errors"
	"testing"

	"github.com/lehigh-university-libraries/htr/pkg/providers"
)

type client struct {
	response string
	request  providers.Request
}

func (*client) Name() string { return "test" }
func (c *client) Extract(_ context.Context, request providers.Request) (providers.Result, error) {
	c.request = request
	return providers.Result{Text: c.response, EffectiveModel: "model"}, nil
}

func TestClassify(t *testing.T) {
	c := &client{response: `{"material":"manuscript","layout":"simple","language":"lat"}`}
	page, result, err := Classify(context.Background(), c, "model", providers.Image{Data: []byte("image"), MediaType: "image/jpeg"})
	if err != nil || page.Material != "manuscript" || page.Language != "lat" || result.EffectiveModel != "model" || c.request.Prompt != Prompt || c.request.Model != "model" {
		t.Fatalf("page=%+v result=%+v request=%+v err=%v", page, result, c.request, err)
	}
	c.response = `{"material":"modern manuscript","layout":"simple","language":"latin"}`
	if _, _, err := Classify(context.Background(), c, "model", providers.Image{}); err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("invalid classification accepted: %v", err)
	}
}
