package generator

import (
	"fmt"
	"math"
	"time"

	"github.com/beckn-one/mock-bpp/internal/model"
	"github.com/beckn-one/mock-bpp/internal/state"
)

// connectorProfile holds the electrical characteristics of a connector type.
type connectorProfile struct {
	chargingMode string  // "DC" or "AC"
	nominalV     float64 // nominal voltage V
	maxCurrentA  float64 // max current A
	phases       int     // 1 or 3 (AC)
	fadeSOC      float64 // SOC% where power starts to taper (CC→CV)
}

var connectorProfiles = map[string]connectorProfile{
	"CCS2":    {chargingMode: "DC", nominalV: 750, maxCurrentA: 200, phases: 1, fadeSOC: 80},
	"CHAdeMO": {chargingMode: "DC", nominalV: 400, maxCurrentA: 125, phases: 1, fadeSOC: 75},
	"CCS1":    {chargingMode: "DC", nominalV: 500, maxCurrentA: 150, phases: 1, fadeSOC: 80},
	"GB/T":    {chargingMode: "DC", nominalV: 750, maxCurrentA: 200, phases: 1, fadeSOC: 80},
	"Type2":   {chargingMode: "AC", nominalV: 400, maxCurrentA: 32, phases: 3, fadeSOC: 95},
	"TYPE2":   {chargingMode: "AC", nominalV: 400, maxCurrentA: 32, phases: 3, fadeSOC: 95},
	"Type1":   {chargingMode: "AC", nominalV: 230, maxCurrentA: 32, phases: 1, fadeSOC: 95},
}

var defaultProfile = connectorProfile{
	chargingMode: "DC", nominalV: 500, maxCurrentA: 100, phases: 1, fadeSOC: 80,
}

// Track builds a rich on_track response with live connector-specific telemetry.
// Structure follows ubc-tsd Example-schemas/12_on_track/ev-charging-on_track.json.
func (g *Generator) Track(req model.BecknRequest) interface{} {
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

	// Build 2 telemetry snapshots: current + 5min ago (realistic time series)
	now := time.Now().UTC()
	t0 := now.Add(-5 * time.Minute)

	// 5-min-ago metrics (slightly lower SOC/energy)
	soc0 := math.Max(0, soc-2.5)
	energy0 := math.Max(0, energyKWh-roundMetric(currentPowerKW*5.0/60.0))

	telemetry := []interface{}{
		buildTelemetrySnapshot(t0.Format(time.RFC3339), voltage, currentA, currentPowerKW, energy0, soc0),
		buildTelemetrySnapshot(now.Format(time.RFC3339), voltage, currentA, currentPowerKW, energyKWh, soc),
	}

	trackURL := fmt.Sprintf("https://track.mock-bpp.example.com/session/%s", orderId)

	return map[string]interface{}{
		"order": map[string]interface{}{
			"@context":          coreCtx,
			"@type":             "beckn:Order",
			"beckn:id":          orderId,
			"beckn:orderStatus": orderStatus(chargingStatus),
			"beckn:seller":      providerId,
			"beckn:buyer": map[string]interface{}{
				"@context": coreCtx,
				"@type":    "beckn:Buyer",
				"beckn:id": "consumer",
			},
			"beckn:orderItems": []interface{}{
				map[string]interface{}{"beckn:orderedItem": itemId},
			},
			"beckn:fulfillment": map[string]interface{}{
				"@context":   coreCtx,
				"@type":      "beckn:Fulfillment",
				"beckn:id":   "fulfillment-001",
				"beckn:mode": "RESERVATION",
				"trackingAction": map[string]interface{}{
					"@type": "beckn:TrackAction",
					"target": map[string]interface{}{
						"@type": "schema:EntryPoint",
						"url":   trackURL,
					},
				},
				"beckn:fulfillmentStatus": fulfillmentStateCode(chargingStatus),
				"beckn:deliveryAttributes": map[string]interface{}{
					"@context":          sessionCtx,
					"@type":             "ChargingSession",
					"chargingTelemetry": telemetry,
				},
			},
		},
	}
}

func buildTelemetrySnapshot(eventTime string, voltage, currentA, powerKW, energyKWh, soc float64) map[string]interface{} {
	return map[string]interface{}{
		"eventTime": eventTime,
		"metrics": []interface{}{
			metric("STATE_OF_CHARGE", roundMetric(soc), "PERCENTAGE"),
			metric("POWER", roundMetric(powerKW), "KW"),
			metric("ENERGY", roundMetric(energyKWh), "KWH"),
			metric("VOLTAGE", roundMetric(voltage), "VLT"),
			metric("CURRENT", roundMetric(currentA), "AMP"),
		},
	}
}

func metric(name string, value float64, unitCode string) map[string]interface{} {
	return map[string]interface{}{
		"name":     name,
		"value":    value,
		"unitCode": unitCode,
	}
}

// computeElectrics returns instantaneous power, voltage and current.
// Models a simplified CC→CV charging curve.
func computeElectrics(p connectorProfile, maxPowerKW, soc float64, status state.OrderStatus) (powerKW, voltage, currentA float64) {
	if status != state.StatusCharging {
		return 0, p.nominalV, 0
	}

	currentFraction := 1.0
	if soc > p.fadeSOC {
		fade := (soc - p.fadeSOC) / (100 - p.fadeSOC)
		currentFraction = 1.0 - 0.9*fade
	}

	currentA = p.maxCurrentA * currentFraction
	// Terminal voltage rises slightly as battery charges
	voltage = p.nominalV * (1 + 0.05*(soc/100))
	powerKW = (voltage * currentA) / 1000

	if powerKW > maxPowerKW {
		powerKW = maxPowerKW
		currentA = (maxPowerKW * 1000) / voltage
	}
	return roundMetric(powerKW), roundMetric(voltage), roundMetric(currentA)
}

func estimateRemainingMinutes(currentPowerKW, energyDelivered, maxPowerKW float64) int {
	if currentPowerKW <= 0 {
		return 0
	}
	target := maxPowerKW * (110.0 / 3600.0)
	remaining := target - energyDelivered
	if remaining <= 0 {
		return 0
	}
	return int(math.Ceil((remaining / currentPowerKW) * 60))
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	m := int(d.Minutes())
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%dm %ds", m, s)
}

func orderStatus(s state.OrderStatus) string {
	switch s {
	case state.StatusCharging:
		return "INPROGRESS"
	case state.StatusCompleted:
		return "COMPLETED"
	case state.StatusCancelled:
		return "CANCELLED"
	default:
		return "CREATED"
	}
}

func fulfillmentStateCode(s state.OrderStatus) string {
	switch s {
	case state.StatusInitiated:
		return "INITIATED"
	case state.StatusCharging:
		return "ACTIVE"
	case state.StatusCompleted:
		return "COMPLETED"
	case state.StatusCancelled:
		return "CANCELLED"
	default:
		return "CREATED"
	}
}

func roundMetric(v float64) float64 {
	return math.Round(v*100) / 100
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
