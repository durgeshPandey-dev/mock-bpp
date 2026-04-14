package generator

import (
	"github.com/beckn-one/mock-bpp/internal/model"
	"github.com/google/uuid"
)

// Rating builds an on_rating response matching the request.json format.
func (g *Generator) Rating(req model.BecknRequest) interface{} {
	return map[string]interface{}{
		"received": true,
		"feedbackForm": map[string]interface{}{
			"@context":      coreCtx,
			"@type":         "beckn:Form",
			"url":           "https://feedback.mock-bpp.example.com/portal",
			"mime_type":     "application/xml",
			"submission_id": "feedback-" + uuid.New().String(),
		},
	}
}
