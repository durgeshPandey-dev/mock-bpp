package generator

import (
	"fmt"

	"github.com/beckn-one/mock-bpp/internal/model"
)

// stationSeed defines the static attributes of each mock charging station.
type stationSeed struct {
	id         string
	providerID string
	name       string
	address    string
	dLat       float64
	dLon       float64
	rating     float64
	connectors []connectorSeed
}

type connectorSeed struct {
	id            string
	connectorType string
	maxPowerKW    int
	available     bool
}

// seeds defines 5 stations each with 3–4 connectors.
var seeds = []stationSeed{
	{
		id:         "CS-BTM-001",
		providerID: "ecopower-charging",
		name:       "EcoPower – BTM Layout",
		address:    "No. 12, 100 Feet Road, BTM Layout, Bengaluru – 560076",
		dLat:       0.000, dLon: 0.000,
		rating: 4.5,
		connectors: []connectorSeed{
			{"BTM-CCS2-A", "CCS2", 60, true},
			{"BTM-CCS2-B", "CCS2", 60, false},
			{"BTM-TYPE2-A", "TYPE2", 22, true},
			{"BTM-CHADEMO-A", "CHAdeMO", 50, true},
		},
	},
	{
		id:         "CS-KRM-001",
		providerID: "greencharge-hub",
		name:       "GreenCharge – Koramangala",
		address:    "5th Block, Koramangala, Bengaluru – 560034",
		dLat:       0.012, dLon: -0.015,
		rating: 4.2,
		connectors: []connectorSeed{
			{"KRM-CCS2-A", "CCS2", 50, true},
			{"KRM-TYPE2-A", "TYPE2", 22, true},
			{"KRM-CHADEMO-A", "CHAdeMO", 50, false},
		},
	},
	{
		id:         "CS-HSR-001",
		providerID: "voltway-energy",
		name:       "Voltway – HSR Layout",
		address:    "Sector 2, HSR Layout, Bengaluru – 560102",
		dLat:       -0.020, dLon: 0.010,
		rating: 4.7,
		connectors: []connectorSeed{
			{"HSR-CCS2-A", "CCS2", 120, true},
			{"HSR-CCS2-B", "CCS2", 120, true},
			{"HSR-TYPE2-A", "TYPE2", 22, true},
			{"HSR-CHADEMO-A", "CHAdeMO", 50, true},
		},
	},
	{
		id:         "CS-INR-001",
		providerID: "charge-point-india",
		name:       "ChargePoint – Indiranagar",
		address:    "100 Feet Road, Indiranagar, Bengaluru – 560038",
		dLat:       0.030, dLon: 0.025,
		rating: 4.1,
		connectors: []connectorSeed{
			{"INR-CCS2-A", "CCS2", 60, true},
			{"INR-TYPE2-A", "TYPE2", 22, false},
			{"INR-CHADEMO-A", "CHAdeMO", 50, true},
		},
	},
	{
		id:         "CS-WTF-001",
		providerID: "zeon-charging",
		name:       "Zeon – Whitefield",
		address:    "ITPL Main Road, Whitefield, Bengaluru – 560066",
		dLat:       -0.010, dLon: -0.030,
		rating: 4.4,
		connectors: []connectorSeed{
			{"WTF-CCS2-A", "CCS2", 150, true},
			{"WTF-CCS2-B", "CCS2", 150, false},
			{"WTF-TYPE2-A", "TYPE2", 22, true},
			{"WTF-CHADEMO-A", "CHAdeMO", 50, true},
		},
	},
}

// Search builds a dynamic on_search response with 5 charging stations,
// each having 3–4 connectors. Geo coordinates are derived from the
// incoming request when available, otherwise Bengaluru city centre is used.
func (g *Generator) Search(req model.BecknRequest) interface{} {
	lat, lon := extractGeo(req.Message)
	bppId := req.Context.BppId
	if bppId == "" {
		bppId = g.cfg.Defaults.BppId
	}
	bppUri := req.Context.BppUri
	if bppUri == "" {
		bppUri = g.cfg.Defaults.BppUri
	}

	providers := make([]interface{}, 0, len(seeds))
	for _, s := range seeds {
		providers = append(providers, buildProvider(s, lat+s.dLat, lon+s.dLon, bppId, bppUri))
	}

	return map[string]interface{}{
		"catalog": map[string]interface{}{
			"bpp/providers": providers,
		},
	}
}

func extractGeo(msg map[string]interface{}) (float64, float64) {
	intent := mapVal(msg, "intent")
	if intent != nil {
		ff := mapVal(intent, "fulfillment")
		if ff != nil {
			start := mapVal(ff, "start")
			if start != nil {
				loc := mapVal(start, "location")
				if loc != nil {
					if gps, ok := loc["gps"].(string); ok && gps != "" {
						var lat, lon float64
						n, _ := fmt.Sscanf(gps, "%f,%f", &lat, &lon)
						if n == 2 {
							return lat, lon
						}
					}
				}
			}
		}
	}
	return 12.9716, 77.5946 // default: Bengaluru
}

func buildProvider(s stationSeed, lat, lon float64, bppId, bppUri string) map[string]interface{} {
	items := make([]interface{}, 0, len(s.connectors))
	for _, c := range s.connectors {
		availability := "AVAILABLE"
		if !c.available {
			availability = "BUSY"
		}
		items = append(items, map[string]interface{}{
			"id": fmt.Sprintf("%s-%s-%s", s.providerID, s.id, c.connectorType),
			"descriptor": map[string]interface{}{
				"name":      fmt.Sprintf("DC Fast Charger – %s (%dkW)", c.connectorType, c.maxPowerKW),
				"shortDesc": fmt.Sprintf("%s connector, %dkW max power", c.connectorType, c.maxPowerKW),
			},
			"price": map[string]interface{}{
				"currency": "INR",
				"value":    "12.50",
			},
			"fulfillment_id": s.id,
			"category_id":    "ev-charging",
			"tags": []interface{}{
				map[string]interface{}{
					"code": "connector_info",
					"list": []interface{}{
						map[string]interface{}{"code": "type", "value": c.connectorType},
						map[string]interface{}{"code": "connector_id", "value": c.id},
						map[string]interface{}{"code": "max_power_kw", "value": fmt.Sprintf("%d", c.maxPowerKW)},
						map[string]interface{}{"code": "availability", "value": availability},
					},
				},
			},
		})
	}

	return map[string]interface{}{
		"id":      s.providerID,
		"bpp_id":  bppId,
		"bpp_uri": bppUri,
		"descriptor": map[string]interface{}{
			"name": s.name,
		},
		"rating": s.rating,
		"locations": []interface{}{
			map[string]interface{}{
				"id":      s.id,
				"address": s.address,
				"gps":     fmt.Sprintf("%.4f,%.4f", lat, lon),
			},
		},
		"fulfillments": []interface{}{
			map[string]interface{}{
				"id":   s.id,
				"type": "EV_CHARGING",
				"start": map[string]interface{}{
					"location": map[string]interface{}{
						"id":      s.id,
						"address": s.address,
						"gps":     fmt.Sprintf("%.4f,%.4f", lat, lon),
					},
				},
			},
		},
		"items": items,
	}
}
