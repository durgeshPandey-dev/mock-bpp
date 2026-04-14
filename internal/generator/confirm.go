package generator

import (
	"fmt"
	"time"

	"github.com/beckn-one/mock-bpp/internal/model"
	"github.com/beckn-one/mock-bpp/internal/state"
	"github.com/google/uuid"
)

// Confirm builds an on_confirm response — order confirmed, session begins.
func (g *Generator) Confirm(req model.BecknRequest) interface{} {
	inOrder := mapVal(req.Message, "order")

	seller := strFromMap(inOrder, "beckn:seller")
	buyer := mapVal(inOrder, "beckn:buyer")
	orderItems := sliceVal(inOrder, "beckn:orderItems")

	// Reuse orderId from init if present, else generate
	orderId := strFromMap(inOrder, "beckn:id")
	if orderId == "" {
		orderId = fmt.Sprintf("order-%s", uuid.New().String()[:12])
	}

	itemId, connectorType, maxPowerKW, pricePerKWH := extractBecknItemDetails(orderItems)
	qty, _, _ := extractQuantity(orderItems)

	now := time.Now()
	txnRef := fmt.Sprintf("TXN-%s", uuid.New().String()[:12])
	paymentId := fmt.Sprintf("payment-%s", uuid.New().String())

	// Start the state machine clock from confirm time
	g.store.Upsert(&state.OrderState{
		TransactionId: req.Context.TransactionId,
		OrderId:       orderId,
		ProviderId:    seller,
		ItemId:        itemId,
		ConnectorType: connectorType,
		MaxPowerKW:    maxPowerKW,
		ConfirmedAt:   now,
		Status:        state.StatusInitiated,
	})

	baseValue := qty * pricePerKWH
	surcharge := baseValue * 0.20
	discount := baseValue * 0.15
	serviceFee := 10.0
	overcharge := 13.64
	bff := baseValue * 0.025
	total := baseValue + surcharge - discount + serviceFee + overcharge + bff

	return map[string]interface{}{
		"order": map[string]interface{}{
			"@context":          coreCtx,
			"@type":             "beckn:Order",
			"beckn:id":          orderId,
			"beckn:orderStatus": "CONFIRMED",
			"beckn:seller":      seller,
			"beckn:buyer":       buyer,
			"beckn:orderItems":  orderItems,
			"beckn:orderValue": map[string]interface{}{
				"currency": "INR",
				"value":    roundVal(total),
				"components": []interface{}{
					priceComponent("UNIT", baseValue, fmt.Sprintf("Base charging cost (%.0f INR/kWh × %.1f kWh)", pricePerKWH, qty)),
					priceComponent("SURCHARGE", surcharge, "Surge price (20%)"),
					priceComponent("DISCOUNT", -discount, "Offer discount (15%)"),
					priceComponent("FEE", serviceFee, "Service fee"),
					priceComponent("FEE", overcharge, "Overcharge estimation"),
					priceComponent("FEE", bff, "Buyer finder fee (2.5%)"),
				},
			},
			"beckn:fulfillment": map[string]interface{}{
				"@context":    coreCtx,
				"@type":       "beckn:Fulfillment",
				"beckn:id":    "fulfillment-001",
				"beckn:mode":  "RESERVATION",
				"beckn:deliveryAttributes": map[string]interface{}{
					"@context":      sessionCtx,
					"@type":         "ChargingSession",
					"connectorType": connectorType,
					"maxPowerKW":    maxPowerKW,
					"sessionStatus": "ACTIVE",
				},
			},
			"beckn:payment": map[string]interface{}{
				"@context":   coreCtx,
				"@type":      "beckn:Payment",
				"beckn:id":   paymentId,
				"beckn:amount": map[string]interface{}{
					"currency": "INR",
					"value":    roundVal(total),
				},
				"beckn:txnRef":          txnRef,
				"beckn:paidAt":          now.UTC().Format(time.RFC3339),
				"beckn:beneficiary":     "BPP",
				"beckn:paymentStatus":   "COMPLETED",
				"beckn:paymentURL": fmt.Sprintf(
					"https://payments.mock-bpp.example.com/pay?transaction_id=%s&amount=%.2f",
					req.Context.TransactionId, total),
			},
		},
	}
}
