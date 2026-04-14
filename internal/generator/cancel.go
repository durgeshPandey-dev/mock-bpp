package generator

import (
	"fmt"
	"time"

	"github.com/beckn-one/mock-bpp/internal/model"
	"github.com/beckn-one/mock-bpp/internal/state"
)

// Cancel builds an on_cancel response and marks the order as cancelled.
func (g *Generator) Cancel(req model.BecknRequest) interface{} {
	txId := req.Context.TransactionId

	o := g.store.Get(txId)
	orderId := ""
	providerId := ""
	connectorType := "CCS2"
	var priorStatus state.OrderStatus

	if o != nil {
		orderId = o.OrderId
		providerId = o.ProviderId
		connectorType = o.ConnectorType
		priorStatus = o.Status
	}

	// Echo orderId from request if present
	if inOrder := mapVal(req.Message, "order"); inOrder != nil {
		if id := strFromMap(inOrder, "beckn:id"); id != "" {
			orderId = id
		}
	}

	g.store.Cancel(txId)

	// Refund logic based on prior state
	refundAmount := 0.0
	refundDesc := "No refund — session was active"
	if priorStatus == state.StatusCreated || priorStatus == state.StatusInitiated || priorStatus == "" {
		refundAmount = 100.0
		refundDesc = "Full refund — charging session had not started"
	}

	return map[string]interface{}{
		"order": map[string]interface{}{
			"@context":          coreCtx,
			"@type":             "beckn:Order",
			"beckn:id":          orderId,
			"beckn:orderStatus": "CANCELLED",
			"beckn:seller":      providerId,
			"beckn:fulfillment": map[string]interface{}{
				"@context":     coreCtx,
				"@type":        "beckn:Fulfillment",
				"beckn:id":     "fulfillment-001",
				"beckn:mode":   "RESERVATION",
				"beckn:fulfillmentStatus": "CANCELLED",
				"beckn:deliveryAttributes": map[string]interface{}{
					"@context":      sessionCtx,
					"@type":         "ChargingSession",
					"connectorType": connectorType,
					"sessionStatus": "STOP",
				},
			},
			"beckn:cancellation": map[string]interface{}{
				"cancelledBy":   "CONSUMER",
				"cancelledAt":   time.Now().UTC().Format(time.RFC3339),
				"reason":        map[string]interface{}{"descriptor": map[string]interface{}{"name": "Consumer requested cancellation"}},
				"refund": map[string]interface{}{
					"currency":    "INR",
					"value":       fmt.Sprintf("%.2f", refundAmount),
					"description": refundDesc,
				},
			},
		},
	}
}
