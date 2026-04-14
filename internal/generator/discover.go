package generator

import (
	"fmt"
	"time"

	"github.com/beckn-one/mock-bpp/internal/model"
)

const (
	coreCtx  = "https://raw.githubusercontent.com/beckn/protocol-specifications-v2/refs/heads/core-v2.0.0-rc/schema/core/v2/context.jsonld"
	itemCtx  = "https://raw.githubusercontent.com/beckn/protocol-specifications-v2/refs/heads/core-v2.0.0-rc/schema/EvChargingService/v1/context.jsonld"
	offerCtx = "https://raw.githubusercontent.com/beckn/protocol-specifications-v2/refs/heads/core-v2.0.0-rc/schema/EvChargingOffer/v1/context.jsonld"
)

// connDef defines one connector slot at a station.
type connDef struct {
	slot          string  // A, B, C, D
	connectorType string  // CCS2, CHAdeMO, Type2, GB/T
	powerType     string  // DC / AC_3_PHASE / AC_1_PHASE
	maxPowerKW    int
	minPowerKW    int
	chargingSpeed string // ULTRAFAST / FAST / NORMAL
	format        string // CABLE / SOCKET
	pricePerKWH   float64
	amenities     []string
	availStart    string
	availEnd      string
	isActive      bool
	parkingType   string
	vehicleType   string
}

// stationDef defines one charging station.
type stationDef struct {
	stationID   string
	providerID  string
	providerName string
	stationCode string // short 3-letter code for evseId
	address     string
	locality    string
	city        string
	region      string
	postalCode  string
	lon         float64
	lat         float64
	rating      float64
	ratingCount int
	connectors  []connDef
}

// stations is the master list of 5 mock charging stations along the Bengaluru corridor.
var stations = []stationDef{
	{
		stationID:    "IN-ECO-BTM-STATION-01",
		providerID:   "ecopower-charging",
		providerName: "EcoPower Charging Pvt Ltd",
		stationCode:  "ECO",
		address:      "EcoPower BTM Hub, 100 Ft Road",
		locality:     "BTM Layout",
		city:         "Bengaluru",
		region:       "Karnataka",
		postalCode:   "560076",
		lon:          77.5946,
		lat:          12.9716,
		rating:       4.5,
		ratingCount:  128,
		connectors: []connDef{
			{
				slot: "A", connectorType: "CCS2", powerType: "DC",
				maxPowerKW: 60, minPowerKW: 5, chargingSpeed: "FAST",
				format: "CABLE", pricePerKWH: 45.0,
				amenities:   []string{"RESTAURANT", "RESTROOM", "WI-FI"},
				availStart:  "06:00:00", availEnd: "22:00:00",
				isActive: true, parkingType: "Mall", vehicleType: "4-WHEELER",
			},
			{
				slot: "B", connectorType: "CCS2", powerType: "DC",
				maxPowerKW: 120, minPowerKW: 10, chargingSpeed: "ULTRAFAST",
				format: "CABLE", pricePerKWH: 50.0,
				amenities:   []string{"RESTAURANT", "RESTROOM", "WI-FI", "PARKING"},
				availStart:  "00:00:00", availEnd: "23:59:59",
				isActive: true, parkingType: "Mall", vehicleType: "4-WHEELER",
			},
			{
				slot: "C", connectorType: "Type2", powerType: "AC_3_PHASE",
				maxPowerKW: 22, minPowerKW: 3, chargingSpeed: "NORMAL",
				format: "SOCKET", pricePerKWH: 15.0,
				amenities:   []string{"RESTROOM", "WI-FI"},
				availStart:  "08:00:00", availEnd: "20:00:00",
				isActive: true, parkingType: "Mall", vehicleType: "4-WHEELER",
			},
			{
				slot: "D", connectorType: "CHAdeMO", powerType: "DC",
				maxPowerKW: 50, minPowerKW: 5, chargingSpeed: "FAST",
				format: "CABLE", pricePerKWH: 42.0,
				amenities:   []string{"RESTROOM"},
				availStart:  "06:00:00", availEnd: "22:00:00",
				isActive: false, parkingType: "Mall", vehicleType: "4-WHEELER",
			},
		},
	},
	{
		stationID:    "IN-GC-KAN-STATION-01",
		providerID:   "greencharge-hub",
		providerName: "GreenCharge Energy Solutions",
		stationCode:  "GCH",
		address:      "GreenCharge Hub, Kanakapura Main Road",
		locality:     "Kanakapura Road",
		city:         "Bengaluru",
		region:       "Karnataka",
		postalCode:   "560062",
		lon:          77.5500,
		lat:          12.8500,
		rating:       4.2,
		ratingCount:  87,
		connectors: []connDef{
			{
				slot: "A", connectorType: "CCS2", powerType: "DC",
				maxPowerKW: 50, minPowerKW: 5, chargingSpeed: "FAST",
				format: "CABLE", pricePerKWH: 43.0,
				amenities:   []string{"RESTROOM", "WI-FI", "PARKING"},
				availStart:  "06:00:00", availEnd: "22:00:00",
				isActive: true, parkingType: "OffStreet", vehicleType: "4-WHEELER",
			},
			{
				slot: "B", connectorType: "Type2", powerType: "AC_3_PHASE",
				maxPowerKW: 22, minPowerKW: 3, chargingSpeed: "NORMAL",
				format: "SOCKET", pricePerKWH: 14.0,
				amenities:   []string{"PARKING"},
				availStart:  "07:00:00", availEnd: "21:00:00",
				isActive: true, parkingType: "OffStreet", vehicleType: "4-WHEELER",
			},
			{
				slot: "C", connectorType: "CHAdeMO", powerType: "DC",
				maxPowerKW: 50, minPowerKW: 5, chargingSpeed: "FAST",
				format: "CABLE", pricePerKWH: 40.0,
				amenities:   []string{"RESTROOM"},
				availStart:  "06:00:00", availEnd: "22:00:00",
				isActive: true, parkingType: "OffStreet", vehicleType: "4-WHEELER",
			},
		},
	},
	{
		stationID:    "IN-VW-RAM-STATION-01",
		providerID:   "voltway-energy",
		providerName: "Voltway Energy Pvt Ltd",
		stationCode:  "VWE",
		address:      "Voltway Charging, NH 275 Service Road",
		locality:     "Ramanagara",
		city:         "Ramanagara",
		region:       "Karnataka",
		postalCode:   "562159",
		lon:          77.2800,
		lat:          12.7200,
		rating:       4.7,
		ratingCount:  64,
		connectors: []connDef{
			{
				slot: "A", connectorType: "CCS2", powerType: "DC",
				maxPowerKW: 60, minPowerKW: 5, chargingSpeed: "FAST",
				format: "CABLE", pricePerKWH: 44.0,
				amenities:   []string{"RESTAURANT", "RESTROOM", "WI-FI", "PARKING"},
				availStart:  "00:00:00", availEnd: "23:59:59",
				isActive: true, parkingType: "FuelStation", vehicleType: "4-WHEELER",
			},
			{
				slot: "B", connectorType: "CCS2", powerType: "DC",
				maxPowerKW: 150, minPowerKW: 10, chargingSpeed: "ULTRAFAST",
				format: "CABLE", pricePerKWH: 52.0,
				amenities:   []string{"RESTAURANT", "RESTROOM", "WI-FI", "PARKING"},
				availStart:  "00:00:00", availEnd: "23:59:59",
				isActive: true, parkingType: "FuelStation", vehicleType: "4-WHEELER",
			},
			{
				slot: "C", connectorType: "Type2", powerType: "AC_3_PHASE",
				maxPowerKW: 22, minPowerKW: 3, chargingSpeed: "NORMAL",
				format: "SOCKET", pricePerKWH: 16.0,
				amenities:   []string{"RESTROOM", "PARKING"},
				availStart:  "06:00:00", availEnd: "22:00:00",
				isActive: true, parkingType: "FuelStation", vehicleType: "4-WHEELER",
			},
			{
				slot: "D", connectorType: "CHAdeMO", powerType: "DC",
				maxPowerKW: 50, minPowerKW: 5, chargingSpeed: "FAST",
				format: "CABLE", pricePerKWH: 41.0,
				amenities:   []string{"RESTROOM"},
				availStart:  "00:00:00", availEnd: "23:59:59",
				isActive: false, parkingType: "FuelStation", vehicleType: "4-WHEELER",
			},
		},
	},
	{
		stationID:    "IN-CP-CHA-STATION-01",
		providerID:   "charge-point-india",
		providerName: "ChargePoint India Pvt Ltd",
		stationCode:  "CPI",
		address:      "ChargePoint EV Hub, Channapatna Bypass",
		locality:     "Channapatna",
		city:         "Channapatna",
		region:       "Karnataka",
		postalCode:   "571501",
		lon:          77.2000,
		lat:          12.6500,
		rating:       4.1,
		ratingCount:  39,
		connectors: []connDef{
			{
				slot: "A", connectorType: "CCS2", powerType: "DC",
				maxPowerKW: 60, minPowerKW: 5, chargingSpeed: "FAST",
				format: "CABLE", pricePerKWH: 46.0,
				amenities:   []string{"RESTROOM", "WI-FI", "PARKING"},
				availStart:  "06:00:00", availEnd: "22:00:00",
				isActive: true, parkingType: "FuelStation", vehicleType: "4-WHEELER",
			},
			{
				slot: "B", connectorType: "Type2", powerType: "AC_3_PHASE",
				maxPowerKW: 22, minPowerKW: 3, chargingSpeed: "NORMAL",
				format: "SOCKET", pricePerKWH: 15.0,
				amenities:   []string{"PARKING"},
				availStart:  "08:00:00", availEnd: "20:00:00",
				isActive: true, parkingType: "FuelStation", vehicleType: "4-WHEELER",
			},
			{
				slot: "C", connectorType: "CHAdeMO", powerType: "DC",
				maxPowerKW: 50, minPowerKW: 5, chargingSpeed: "FAST",
				format: "CABLE", pricePerKWH: 40.0,
				amenities:   []string{"RESTROOM"},
				availStart:  "06:00:00", availEnd: "22:00:00",
				isActive: true, parkingType: "FuelStation", vehicleType: "4-WHEELER",
			},
		},
	},
	{
		stationID:    "IN-ZN-MAD-STATION-01",
		providerID:   "zeon-charging",
		providerName: "Zeon Charging Solutions",
		stationCode:  "ZCS",
		address:      "Zeon EV Charging, Maddur Bus Stand Road",
		locality:     "Maddur",
		city:         "Maddur",
		region:       "Karnataka",
		postalCode:   "571428",
		lon:          77.0500,
		lat:          12.5800,
		rating:       4.4,
		ratingCount:  52,
		connectors: []connDef{
			{
				slot: "A", connectorType: "CCS2", powerType: "DC",
				maxPowerKW: 60, minPowerKW: 5, chargingSpeed: "FAST",
				format: "CABLE", pricePerKWH: 44.0,
				amenities:   []string{"RESTAURANT", "RESTROOM", "WI-FI", "PARKING"},
				availStart:  "00:00:00", availEnd: "23:59:59",
				isActive: true, parkingType: "FuelStation", vehicleType: "4-WHEELER",
			},
			{
				slot: "B", connectorType: "CCS2", powerType: "DC",
				maxPowerKW: 120, minPowerKW: 10, chargingSpeed: "ULTRAFAST",
				format: "CABLE", pricePerKWH: 50.0,
				amenities:   []string{"RESTAURANT", "RESTROOM", "WI-FI", "PARKING"},
				availStart:  "00:00:00", availEnd: "23:59:59",
				isActive: true, parkingType: "FuelStation", vehicleType: "4-WHEELER",
			},
			{
				slot: "C", connectorType: "Type2", powerType: "AC_3_PHASE",
				maxPowerKW: 22, minPowerKW: 3, chargingSpeed: "NORMAL",
				format: "SOCKET", pricePerKWH: 15.0,
				amenities:   []string{"RESTROOM", "PARKING"},
				availStart:  "06:00:00", availEnd: "22:00:00",
				isActive: true, parkingType: "FuelStation", vehicleType: "4-WHEELER",
			},
		},
	},
}

// Discover builds a rich on_discover response matching the beckn JSON-LD format.
// It returns 5 stations × 3-4 connectors each as beckn:items in a single catalog.
func (g *Generator) Discover(req model.BecknRequest) interface{} {
	bppId := req.Context.BppId
	if bppId == "" {
		bppId = g.cfg.Defaults.BppId
	}
	bppUri := req.Context.BppUri
	if bppUri == "" {
		bppUri = g.cfg.Defaults.BppUri
	}

	validityStart := time.Now().UTC().Format(time.RFC3339)
	validityEnd := time.Now().UTC().AddDate(0, 6, 0).Format(time.RFC3339)

	items := []interface{}{}
	offers := []interface{}{}

	for _, st := range stations {
		for _, conn := range st.connectors {
			evseId := buildEvseId(st.stationCode, st.stationID, conn.slot, conn.connectorType)
			itemId := buildItemId(st.providerID, st.stationID, evseId, conn.slot, conn.connectorType)
			offerId := fmt.Sprintf("offer-%s-%s-%dkw-kwh", st.stationCode, conn.connectorType, conn.maxPowerKW)

			items = append(items, buildItem(itemId, evseId, st, conn, bppId, bppUri))
			offers = append(offers, buildOffer(offerId, itemId, st.providerID, conn, validityStart, validityEnd))
		}
	}

	catalog := map[string]interface{}{
		"@context":        coreCtx,
		"@type":           "beckn:Catalog",
		"beckn:id":        "catalog-ev-charging-blr-mys-corridor",
		"beckn:descriptor": map[string]interface{}{
			"@type":          "beckn:Descriptor",
			"schema:name":    "EV Charging Network – Bengaluru–Mysuru Corridor",
			"beckn:shortDesc": "5 charging stations with 17 connector slots along NH-275",
		},
		"beckn:bppId":  bppId,
		"beckn:bppUri": bppUri,
		"beckn:validity": map[string]interface{}{
			"@type":            "beckn:TimePeriod",
			"schema:startDate": validityStart,
			"schema:endDate":   validityEnd,
		},
		"beckn:items":  items,
		"beckn:offers": offers,
	}

	return map[string]interface{}{
		"catalogs": []interface{}{catalog},
	}
}

func buildEvseId(stationCode, stationID, slot, connType string) string {
	cTypeCode := connTypeCode(connType)
	_ = stationID
	return fmt.Sprintf("IN*%s*S01*0%s*%s*%s", stationCode, slot, cTypeCode, slot)
}

func buildItemId(providerID, stationID, evseId, slot, connType string) string {
	return fmt.Sprintf("IND*%s*%s*%s*%s-%s", providerID, stationID, evseId, connType, slot)
}

func connTypeCode(t string) string {
	switch t {
	case "CCS2":
		return "CCS2"
	case "CHAdeMO":
		return "CHMO"
	case "Type2":
		return "TYP2"
	case "GB/T":
		return "GBT"
	default:
		return t
	}
}

func buildItem(itemId, evseId string, st stationDef, conn connDef, bppId, bppUri string) map[string]interface{} {
	itemName := fmt.Sprintf("%s Charger - %s (%dkW)", chargingModeLabel(conn.powerType), conn.connectorType, conn.maxPowerKW)
	shortDesc := fmt.Sprintf("%s %s connector, max %dkW at %s", conn.chargingSpeed, conn.connectorType, conn.maxPowerKW, st.locality)
	longDesc := fmt.Sprintf("%s charging station with %s connector type, %dkW maximum power output. Located at %s, %s.",
		conn.chargingSpeed, conn.connectorType, conn.maxPowerKW, st.address, st.city)

	return map[string]interface{}{
		"@context": coreCtx,
		"@type":    "beckn:Item",
		"beckn:id": itemId,
		"beckn:descriptor": map[string]interface{}{
			"@type":          "beckn:Descriptor",
			"schema:name":    itemName,
			"beckn:shortDesc": shortDesc,
			"beckn:longDesc":  longDesc,
		},
		"beckn:category": map[string]interface{}{
			"@type":           "schema:CategoryCode",
			"schema:codeValue": "ev-charging",
			"schema:name":     "EV Charging",
		},
		"beckn:availabilityWindow": []interface{}{
			map[string]interface{}{
				"@type":            "beckn:TimePeriod",
				"schema:startTime": conn.availStart,
				"schema:endTime":   conn.availEnd,
			},
		},
		"beckn:rateable":  true,
		"beckn:isActive":  conn.isActive,
		"beckn:rating": map[string]interface{}{
			"@type":             "beckn:Rating",
			"beckn:ratingValue": st.rating,
			"beckn:ratingCount": st.ratingCount,
		},
		"beckn:provider": map[string]interface{}{
			"beckn:id": st.providerID,
			"beckn:descriptor": map[string]interface{}{
				"@type":       "beckn:Descriptor",
				"schema:name": st.providerName,
			},
		},
		"beckn:itemAttributes": map[string]interface{}{
			"@context":             itemCtx,
			"@type":                "ChargingService",
			"connectorType":        conn.connectorType,
			"maxPowerKW":           conn.maxPowerKW,
			"minPowerKW":           conn.minPowerKW,
			"reservationSupported": true,
			"chargingStation": map[string]interface{}{
				"id": st.stationID,
				"serviceLocation": map[string]interface{}{
					"@type": "beckn:Location",
					"geo": map[string]interface{}{
						"type":        "Point",
						"coordinates": []float64{st.lon, st.lat},
					},
					"address": map[string]interface{}{
						"streetAddress":   st.address,
						"addressLocality": st.locality,
						"addressRegion":   st.region,
						"postalCode":      st.postalCode,
						"addressCountry":  "IN",
					},
				},
			},
			"amenityFeature":  conn.amenities,
			"evseId":          evseId,
			"parkingType":     conn.parkingType,
			"powerType":       conn.powerType,
			"connectorFormat": conn.format,
			"chargingSpeed":   conn.chargingSpeed,
			"vehicleType":     conn.vehicleType,
		},
	}
}

func buildOffer(offerId, itemId, providerID string, conn connDef, validityStart, validityEnd string) map[string]interface{} {
	offerName := fmt.Sprintf("Per-kWh Tariff – %s %dkW", conn.connectorType, conn.maxPowerKW)
	return map[string]interface{}{
		"@context": coreCtx,
		"@type":    "beckn:Offer",
		"beckn:id": offerId,
		"beckn:descriptor": map[string]interface{}{
			"@type":       "beckn:Descriptor",
			"schema:name": offerName,
		},
		"beckn:items": []interface{}{itemId},
		"beckn:price": map[string]interface{}{
			"currency": "INR",
			"value":    conn.pricePerKWH,
			"applicableQuantity": map[string]interface{}{
				"unitText":     "Kilowatt Hour",
				"unitCode":     "KWH",
				"unitQuantity": 1,
			},
		},
		"beckn:validity": map[string]interface{}{
			"@type":            "beckn:TimePeriod",
			"schema:startDate": validityStart,
			"schema:endDate":   validityEnd,
		},
		"beckn:acceptedPaymentMethod": []string{"UPI", "CREDIT_CARD", "WALLET", "BANK_TRANSFER"},
		"beckn:offerAttributes": map[string]interface{}{
			"@context":   offerCtx,
			"@type":      "ChargingOffer",
			"tariffModel": "PER_KWH",
			"idleFeePolicy": map[string]interface{}{
				"currency": "INR",
				"value":    2.0,
				"applicableQuantity": map[string]interface{}{
					"unitCode":     "MIN",
					"unitText":     "minutes",
					"unitQuantity": 10,
				},
			},
		},
		"beckn:provider": providerID,
	}
}

func chargingModeLabel(powerType string) string {
	switch powerType {
	case "DC":
		return "DC Fast"
	case "AC_3_PHASE":
		return "AC Fast"
	case "AC_1_PHASE":
		return "AC"
	default:
		return "EV"
	}
}
