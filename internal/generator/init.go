package generator

import (
	"fmt"

	"github.com/beckn-one/mock-bpp/internal/model"
	"github.com/beckn-one/mock-bpp/internal/state"
	"github.com/google/uuid"
)

const sessionCtx = "https://raw.githubusercontent.com/beckn/protocol-specifications-v2/refs/heads/core-v2.0.0-rc/schema/EvChargingSession/v1/context.jsonld"

// Init builds an on_init response — draft order with payment link.
func (g *Generator) Init(req model.BecknRequest) interface{} {
	inOrder := mapVal(req.Message, "order")

	seller := strFromMap(inOrder, "beckn:seller")
	buyer := mapVal(inOrder, "beckn:buyer")
	orderItems := sliceVal(inOrder, "beckn:orderItems")
	orderAttrs := mapVal(inOrder, "beckn:orderAttributes")
	if orderAttrs == nil {
		orderAttrs = map[string]interface{}{
			"@context": sessionCtx,
			"@type":    "ChargingSession",
		}
	}
	inFulfillment := mapVal(inOrder, "beckn:fulfillment")

	itemId, connectorType, maxPowerKW, pricePerKWH := extractBecknItemDetails(orderItems)
	qty, unitCode, unitText := extractQuantity(orderItems)

	orderId := fmt.Sprintf("order-%s", uuid.New().String()[:12])
	orderNumber := fmt.Sprintf("ORD-%s", uuid.New().String()[:8])
	paymentId := fmt.Sprintf("payment-%s", uuid.New().String())
	txnRef := fmt.Sprintf("TXN-%s", uuid.New().String()[:12])

	g.store.Upsert(&state.OrderState{
		TransactionId: req.Context.TransactionId,
		OrderId:       orderId,
		ProviderId:    seller,
		ItemId:        itemId,
		ConnectorType: connectorType,
		MaxPowerKW:    maxPowerKW,
		Status:        state.StatusCreated,
	})

	baseValue := qty * pricePerKWH
	surcharge := baseValue * 0.20
	discount := baseValue * 0.15
	serviceFee := 10.0
	overcharge := 13.64
	total := baseValue + surcharge - discount + serviceFee + overcharge

	fulfillment := buildInitFulfillment(inFulfillment, connectorType, maxPowerKW)
	payment := buildInitPayment(paymentId, txnRef, total, req.Context.TransactionId)

	_ = unitCode
	_ = unitText

	return map[string]interface{}{
		"order": map[string]interface{}{
			"@context":          coreCtx,
			"@type":             "beckn:Order",
			"beckn:id":          orderId,
			"beckn:orderStatus": "PENDING",
			"beckn:orderNumber": orderNumber,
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
				},
			},
			"beckn:fulfillment":    fulfillment,
			"beckn:payment":        payment,
			"beckn:orderAttributes": orderAttrs,
		},
	}
}

func buildInitFulfillment(inFF map[string]interface{}, connectorType string, maxPowerKW float64) map[string]interface{} {
	ffId := "fulfillment-001"
	if inFF != nil {
		if id := strFromMap(inFF, "beckn:id"); id != "" {
			ffId = id
		}
	}
	return map[string]interface{}{
		"@context":    coreCtx,
		"@type":       "beckn:Fulfillment",
		"beckn:id":    ffId,
		"beckn:mode":  "RESERVATION",
		"beckn:fulfillmentStatus": "PENDING",
		"beckn:deliveryAttributes": map[string]interface{}{
			"@context":      sessionCtx,
			"@type":         "ChargingSession",
			"connectorType": connectorType,
			"maxPowerKW":    maxPowerKW,
			"sessionStatus": "PENDING",
		},
	}
}

func buildInitPayment(paymentId, txnRef string, amount float64, transactionId string) map[string]interface{} {
	return map[string]interface{}{
		"@context":   coreCtx,
		"@type":      "beckn:Payment",
		"beckn:id":            paymentId,
		"beckn:paymentStatus": "INITIATED",
		"beckn:amount": map[string]interface{}{
			"currency": "INR",
			"value":    roundVal(amount),
		},
		"beckn:paymentURL": fmt.Sprintf(
			"https://payments.mock-bpp.example.com/pay?transaction_id=%s&amount=%.2f",
			transactionId, amount),
		"beckn:txnRef":                txnRef,
		"beckn:beneficiary":           "BPP",
		"beckn:acceptedPaymentMethod": []string{"BANK_TRANSFER", "UPI", "WALLET"},
	}
}
