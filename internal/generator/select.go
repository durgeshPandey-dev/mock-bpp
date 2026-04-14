package generator

import (
	"github.com/beckn-one/mock-bpp/internal/model"
	"github.com/beckn-one/mock-bpp/internal/state"
)

// Select builds an on_select response — echoes back the order with pricing quote.
func (g *Generator) Select(req model.BecknRequest) interface{} {
	inOrder := mapVal(req.Message, "order")

	// Echo back context fields from inbound order
	seller := strFromMap(inOrder, "beckn:seller")
	buyer := mapVal(inOrder, "beckn:buyer")
	orderItems := sliceVal(inOrder, "beckn:orderItems")
	orderAttrs := mapVal(inOrder, "beckn:orderAttributes")
	if orderAttrs == nil {
		orderAttrs = map[string]interface{}{
			"@context": "https://raw.githubusercontent.com/beckn/protocol-specifications-v2/refs/heads/core-v2.0.0-rc/schema/EvChargingSession/v1/context.jsonld",
			"@type":    "ChargingSession",
		}
	}

	// Extract item + connector details for state store
	itemId, connectorType, maxPowerKW, pricePerKWH := extractBecknItemDetails(orderItems)

	g.store.Upsert(&state.OrderState{
		TransactionId: req.Context.TransactionId,
		ItemId:        itemId,
		ProviderId:    seller,
		ConnectorType: connectorType,
		MaxPowerKW:    maxPowerKW,
		Status:        state.StatusCreated,
	})

	// Compute order value (quantity × price)
	qty, unitCode, unitText := extractQuantity(orderItems)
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
			"beckn:orderStatus": "CREATED",
			"beckn:seller":      seller,
			"beckn:buyer":       buyer,
			"beckn:orderItems":  buildSelectedItems(orderItems, pricePerKWH, qty, unitCode, unitText),
			"beckn:orderValue": map[string]interface{}{
				"currency": "INR",
				"value":    roundVal(total),
				"components": []interface{}{
					priceComponent("UNIT", baseValue, "Base charging cost"),
					priceComponent("SURCHARGE", surcharge, "Surge price (20%)"),
					priceComponent("DISCOUNT", -discount, "Offer discount (15%)"),
					priceComponent("FEE", serviceFee, "Service fee"),
					priceComponent("FEE", overcharge, "Overcharge estimation"),
					priceComponent("FEE", bff, "Buyer finder fee (2.5%)"),
				},
			},
			"beckn:orderAttributes": orderAttrs,
		},
	}
}

func extractBecknItemDetails(items []interface{}) (itemId, connectorType string, maxPowerKW, pricePerKWH float64) {
	maxPowerKW = 50
	connectorType = "CCS2"
	pricePerKWH = 45.0
	if len(items) == 0 {
		return
	}
	first, ok := items[0].(map[string]interface{})
	if !ok {
		return
	}
	itemId = strFromMap(first, "beckn:orderedItem")

	// Try to get price from accepted offer
	if offer := mapVal(first, "beckn:acceptedOffer"); offer != nil {
		if p := mapVal(offer, "beckn:price"); p != nil {
			if v, ok := p["value"].(float64); ok {
				pricePerKWH = v
			}
		}
	}
	// Try price directly
	if p := mapVal(first, "beckn:price"); p != nil {
		if v, ok := p["value"].(float64); ok && v > 0 {
			pricePerKWH = v
		}
	}
	return
}

func extractQuantity(items []interface{}) (qty float64, unitCode, unitText string) {
	qty = 2.5
	unitCode = "KWH"
	unitText = "Kilowatt Hour"
	if len(items) == 0 {
		return
	}
	first, ok := items[0].(map[string]interface{})
	if !ok {
		return
	}
	if q := mapVal(first, "beckn:quantity"); q != nil {
		if v, ok := q["unitQuantity"].(float64); ok && v > 0 {
			qty = v
		}
		if c, ok := q["unitCode"].(string); ok {
			unitCode = c
		}
		if t, ok := q["unitText"].(string); ok {
			unitText = t
		}
	} else if v, ok := first["beckn:quantity"].(float64); ok && v > 0 {
		qty = v
	}
	return
}

func buildSelectedItems(items []interface{}, pricePerKWH, qty float64, unitCode, unitText string) []interface{} {
	if len(items) > 0 {
		return items // echo back as-is
	}
	return []interface{}{
		map[string]interface{}{
			"beckn:orderedItem": "default-item",
			"beckn:quantity": map[string]interface{}{
				"unitText":     unitText,
				"unitCode":     unitCode,
				"unitQuantity": qty,
			},
			"beckn:price": map[string]interface{}{
				"currency": "INR",
				"value":    pricePerKWH,
				"applicableQuantity": map[string]interface{}{
					"unitText":     unitText,
					"unitCode":     unitCode,
					"unitQuantity": 1,
				},
			},
		},
	}
}

func priceComponent(typ string, value float64, desc string) map[string]interface{} {
	return map[string]interface{}{
		"type":        typ,
		"value":       roundVal(value),
		"currency":    "INR",
		"description": desc,
	}
}

func roundVal(v float64) float64 {
	return float64(int(v*100)) / 100
}
