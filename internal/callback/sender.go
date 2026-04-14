// Package callback handles async on_* callbacks to the ONIX adapter.
package callback

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/beckn-one/mock-bpp/internal/config"
	"github.com/beckn-one/mock-bpp/internal/generator"
	"github.com/beckn-one/mock-bpp/internal/model"
)

// Sender sends async Beckn on_* callbacks to the ONIX adapter.
type Sender struct {
	cfg *config.Config
	gen *generator.Generator
}

// New creates a new Sender.
func New(cfg *config.Config, gen *generator.Generator) *Sender {
	return &Sender{cfg: cfg, gen: gen}
}

// SendAsync fires the on_* callback in a goroutine after the configured delay.
func (s *Sender) SendAsync(action string, req model.BecknRequest) {
	if !s.cfg.CallbackEnabled(action) {
		log.Printf("[callback] disabled for action=%s", action)
		return
	}
	go func() {
		if s.cfg.Callback.DelayMs > 0 {
			time.Sleep(time.Duration(s.cfg.Callback.DelayMs) * time.Millisecond)
		}
		s.send(action, req)
	}()
}

func (s *Sender) send(action string, req model.BecknRequest) {
	callbackAction := "on_" + action
	url := s.buildURL(callbackAction)

	ctx := s.gen.BuildCallbackContext(req, callbackAction)
	msg := s.gen.Generate(action, req)

	resp := model.BecknResponse{
		Context: ctx,
		Message: msg,
	}

	body, err := json.Marshal(resp)
	if err != nil {
		log.Printf("[callback] marshal error action=%s: %v", callbackAction, err)
		return
	}

	log.Printf("[callback] POST %s  transaction_id=%s", url, req.Context.TransactionId)
	if prettyJSON, err := json.MarshalIndent(resp, "", "  "); err == nil {
		log.Printf("[callback] payload:\n%s", string(prettyJSON))
	}

	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		log.Printf("[callback] create request error action=%s: %v", callbackAction, err)
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: time.Duration(s.cfg.Callback.TimeoutMs) * time.Millisecond}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		log.Printf("[callback] send error action=%s url=%s: %v", callbackAction, url, err)
		return
	}
	defer httpResp.Body.Close()

	log.Printf("[callback] response action=%s status=%d", callbackAction, httpResp.StatusCode)
}

// buildURL constructs: {base_uri}/bpp/caller/on_{action}
func (s *Sender) buildURL(callbackAction string) string {
	base := strings.TrimSuffix(s.cfg.Callback.BaseURI, "/")
	if base == "" {
		base = "http://localhost:8002"
	}
	return fmt.Sprintf("%s/bpp/caller/%s", base, callbackAction)
}
