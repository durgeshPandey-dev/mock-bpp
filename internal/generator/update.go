package generator

import (
	"fmt"
	"time"

	"github.com/beckn-one/mock-bpp/internal/model"
	"github.com/beckn-one/mock-bpp/internal/state"
)

// Update builds an on_update response — reflects the current order state after
// the update is applied (e.g. session started, stopped, or quantity changed).
func (g *Generator) Update(req model.BecknRequest) interface{} {
	txId := req.Context.TransactionId
	chargingStatus, energyKWh, soc := g.store.ComputeStatus(txId)

	o := g.store.Get(txId)
	orderId := ""
	connectorType := "CCS2"
	maxPowerKW := 50.0
	providerId := ""
	itemId := ""
	var buyer interface{}

	if o != nil {
		orderId = o.OrderId
		if o.ConnectorType != "" {
			connectorType = o.ConnectorType
		}
		if o.MaxPowerKW > 0 {
			maxPowerKW = o.MaxPowerKW
		}
		providerId = o.ProviderId
		itemId = o.ItemId
	}

	// Echo orderId and buyer from inbound order if present
	if inOrder := mapVal(req.Message, "order"); inOrder != nil {
		if id := strFromMap(inOrder, "beckn:id"); id != "" {
			orderId = id
		}
		if b, ok := inOrder["beckn:buyer"]; ok {
			buyer = b
		}
	}

	if buyer == nil {
		buyer = map[string]interface{}{
			"@context": coreCtx,
			"@type":    "beckn:Buyer",
			"beckn:id": "consumer",
		}
	}

	sessionStatus := fulfillmentStateCode(chargingStatus)

	// Ensure the state machine progresses to CHARGING on update (start session)
	if chargingStatus == state.StatusCreated || chargingStatus == state.StatusInitiated {
		if o != nil && o.ConfirmedAt.IsZero() {
			g.store.Upsert(&state.OrderState{
				TransactionId: txId,
				ConfirmedAt:   time.Now(),
				Status:        state.StatusInitiated,
			})
		}
		sessionStatus = "INITIATED"
	}

	profile, ok := connectorProfiles[connectorType]
	if !ok {
		profile = defaultProfile
	}
	currentPowerKW, _, _ := computeElectrics(profile, maxPowerKW, soc, chargingStatus)

	return map[string]interface{}{
		"order": map[string]interface{}{
			"@context":          coreCtx,
			"@type":             "beckn:Order",
			"beckn:id":          orderId,
			"beckn:orderStatus": orderStatus(chargingStatus),
			"beckn:seller":      providerId,
			"beckn:buyer":       buyer,
			"beckn:orderItems": []interface{}{
				map[string]interface{}{"beckn:orderedItem": itemId},
			},
			"beckn:orderValue": map[string]interface{}{
				"currency": "INR",
				"value":    fmt.Sprintf("%.2f", roundMetric(energyKWh*45.0)),
			},
			"beckn:fulfillment": map[string]interface{}{
				"@context": coreCtx,
				"@type":    "beckn:Fulfillment",
				"beckn:id": "fulfillment-001",
				"beckn:mode": "RESERVATION",
				"beckn:fulfillmentStatus": sessionStatus,
				"beckn:deliveryAttributes": map[string]interface{}{
					"@context":      sessionCtx,
					"@type":         "ChargingSession",
					"connectorType": connectorType,
					"maxPowerKW":    maxPowerKW,
					"sessionStatus": sessionStatus,
					"chargingTelemetry": []interface{}{
						map[string]interface{}{
							"eventTime": time.Now().UTC().Format(time.RFC3339),
							"metrics": []interface{}{
								metric("STATE_OF_CHARGE", roundMetric(soc), "PERCENTAGE"),
								metric("POWER", roundMetric(currentPowerKW), "KW"),
								metric("ENERGY", roundMetric(energyKWh), "KWH"),
							},
						},
					},
				},
			},
			"beckn:payment": map[string]interface{}{
				"@context":            coreCtx,
				"@type":               "beckn:Payment",
				"beckn:paymentStatus": "COMPLETED",
				"beckn:amount": map[string]interface{}{
					"currency": "INR",
					"value":    fmt.Sprintf("%.2f", roundMetric(energyKWh*45.0)),
				},
			},
		},
	}
}
