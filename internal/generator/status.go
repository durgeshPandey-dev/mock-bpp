package generator

import (
	"fmt"
	"time"

	"github.com/beckn-one/mock-bpp/internal/model"
)

// Status builds an on_status response using the same JSON-LD order format.
func (g *Generator) Status(req model.BecknRequest) interface{} {
	txId := req.Context.TransactionId
	chargingStatus, energyKWh, soc := g.store.ComputeStatus(txId)

	o := g.store.Get(txId)
	orderId := ""
	connectorType := "CCS2"
	maxPowerKW := 50.0
	providerId := ""
	itemId := ""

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

	profile, ok := connectorProfiles[connectorType]
	if !ok {
		profile = defaultProfile
	}
	currentPowerKW, voltage, currentA := computeElectrics(profile, maxPowerKW, soc, chargingStatus)

	return map[string]interface{}{
		"order": map[string]interface{}{
			"@context":          coreCtx,
			"@type":             "beckn:Order",
			"beckn:id":          orderId,
			"beckn:orderStatus": orderStatus(chargingStatus),
			"beckn:seller":      providerId,
			"beckn:orderItems": []interface{}{
				map[string]interface{}{"beckn:orderedItem": itemId},
			},
			"beckn:fulfillment": map[string]interface{}{
				"@context":     coreCtx,
				"@type":        "beckn:Fulfillment",
				"beckn:id":     "fulfillment-001",
				"beckn:mode":   "RESERVATION",
				"beckn:fulfillmentStatus": fulfillmentStateCode(chargingStatus),
				"beckn:deliveryAttributes": map[string]interface{}{
					"@context":      sessionCtx,
					"@type":         "ChargingSession",
					"connectorType": connectorType,
					"maxPowerKW":    maxPowerKW,
					"sessionStatus": fulfillmentStateCode(chargingStatus),
					"chargingTelemetry": []interface{}{
						map[string]interface{}{
							"eventTime": time.Now().UTC().Format(time.RFC3339),
							"metrics": []interface{}{
								metric("STATE_OF_CHARGE", roundMetric(soc), "PERCENTAGE"),
								metric("POWER", roundMetric(currentPowerKW), "KW"),
								metric("ENERGY", roundMetric(energyKWh), "KWH"),
								metric("VOLTAGE", roundMetric(voltage), "VLT"),
								metric("CURRENT", roundMetric(currentA), "AMP"),
							},
						},
					},
				},
			},
			"beckn:payment": map[string]interface{}{
				"@context":            coreCtx,
				"@type":               "beckn:Payment",
				"beckn:paymentStatus": paymentStatusStr(chargingStatus),
				"beckn:amount": map[string]interface{}{
					"currency": "INR",
					"value":    fmt.Sprintf("%.2f", roundMetric(energyKWh*45.0)),
				},
			},
		},
	}
}

func paymentStatusStr(s interface{}) string {
	return "COMPLETED"
}
