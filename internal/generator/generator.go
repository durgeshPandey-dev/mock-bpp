// Package generator builds dynamic on_* Beckn responses from incoming requests.
package generator

import (
	"time"

	"github.com/beckn-one/mock-bpp/internal/config"
	"github.com/beckn-one/mock-bpp/internal/model"
	"github.com/beckn-one/mock-bpp/internal/state"
	"github.com/google/uuid"
)

// Generator holds shared dependencies used by all per-action generators.
type Generator struct {
	cfg   *config.Config
	store *state.Store
}

// New creates a Generator.
func New(cfg *config.Config, store *state.Store) *Generator {
	return &Generator{cfg: cfg, store: store}
}

// BuildCallbackContext constructs the Beckn context for an on_* callback.
// It echoes all fields from the original request context and flips the action.
func (g *Generator) BuildCallbackContext(req model.BecknRequest, callbackAction string) model.Context {
	bppId := req.Context.BppId
	if bppId == "" {
		bppId = g.cfg.Defaults.BppId
	}
	bppUri := req.Context.BppUri
	if bppUri == "" {
		bppUri = g.cfg.Defaults.BppUri
	}
	version := req.Context.Version
	if version == "" {
		version = g.cfg.Defaults.Version
	}
	domain := req.Context.Domain
	if domain == "" {
		domain = g.cfg.Defaults.Domain
	}

	loc := req.Context.Location
	if loc.Country.Code == "" {
		loc.Country.Code = g.cfg.Defaults.CountryCode
	}
	if loc.City.Code == "" {
		loc.City.Code = g.cfg.Defaults.CityCode
	}

	return model.Context{
		Domain:        domain,
		Action:        callbackAction,
		Location:      loc,
		Version:       version,
		CoreVersion:   req.Context.CoreVersion,
		BapId:         req.Context.BapId,
		BapUri:        req.Context.BapUri,
		BppId:         bppId,
		BppUri:        bppUri,
		TransactionId: req.Context.TransactionId,
		MessageId:     uuid.New().String(),
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
		TTL:           req.Context.TTL,
	}
}

// Generate dispatches to the appropriate per-action generator.
// It returns the message payload for the on_* response.
func (g *Generator) Generate(action string, req model.BecknRequest) interface{} {
	switch action {
	case "search":
		return g.Search(req)
	case "select":
		return g.Select(req)
	case "init":
		return g.Init(req)
	case "confirm":
		return g.Confirm(req)
	case "status":
		return g.Status(req)
	case "track":
		return g.Track(req)
	case "cancel":
		return g.Cancel(req)
	case "update":
		return g.Update(req)
	case "rating":
		return g.Rating(req)
	case "support":
		return g.Support(req)
	case "discover":
		return g.Discover(req)
	default:
		// Fallback: echo message back
		return req.Message
	}
}

// strFromMap is a helper that safely extracts a string from a nested map.
func strFromMap(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// mapVal safely dereferences a nested map key.
func mapVal(m map[string]interface{}, key string) map[string]interface{} {
	if m == nil {
		return nil
	}
	if v, ok := m[key]; ok {
		if sub, ok := v.(map[string]interface{}); ok {
			return sub
		}
	}
	return nil
}

// sliceVal safely extracts a []interface{} from a map.
func sliceVal(m map[string]interface{}, key string) []interface{} {
	if m == nil {
		return nil
	}
	if v, ok := m[key]; ok {
		if s, ok := v.([]interface{}); ok {
			return s
		}
	}
	return nil
}

func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func futureISO(d time.Duration) string {
	return time.Now().UTC().Add(d).Format(time.RFC3339)
}
