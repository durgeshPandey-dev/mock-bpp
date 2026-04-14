package generator

import "github.com/beckn-one/mock-bpp/internal/model"

// Support builds an on_support response matching the request.json format.
func (g *Generator) Support(req model.BecknRequest) interface{} {
	o := g.store.Get(req.Context.TransactionId)
	providerId := ""
	if o != nil {
		providerId = o.ProviderId
	}

	s := providerSupportDetails(providerId)
	return map[string]interface{}{
		"support": s,
	}
}

func providerSupportDetails(providerId string) map[string]interface{} {
	contacts := map[string]map[string]interface{}{
		"ecopower-charging": {
			"@context": coreCtx,
			"@type":    "beckn:SupportInfo",
			"name":     "EcoPower Support Team",
			"phone":    "18001080",
			"email":    "support@ecopower-charging.in",
			"url":      "https://support.ecopower-charging.in/ticket",
			"hours":    "Mon–Sun 24/7 IST",
			"channels": []string{"PHONE", "EMAIL", "WEB", "CHAT"},
		},
		"greencharge-hub": {
			"@context": coreCtx,
			"@type":    "beckn:SupportInfo",
			"name":     "GreenCharge Support",
			"phone":    "18001234",
			"email":    "help@greencharge.in",
			"url":      "https://support.greencharge.in/ticket",
			"hours":    "Mon–Sat 07:00–21:00 IST",
			"channels": []string{"PHONE", "EMAIL", "WEB"},
		},
		"voltway-energy": {
			"@context": coreCtx,
			"@type":    "beckn:SupportInfo",
			"name":     "Voltway Customer Care",
			"phone":    "18005678",
			"email":    "care@voltway.in",
			"url":      "https://support.voltway.in/ticket",
			"hours":    "24/7",
			"channels": []string{"PHONE", "EMAIL", "WEB", "CHAT"},
		},
		"charge-point-india": {
			"@context": coreCtx,
			"@type":    "beckn:SupportInfo",
			"name":     "ChargePoint India Support",
			"phone":    "18009012",
			"email":    "support@chargepoint.in",
			"url":      "https://support.chargepoint.in/ticket",
			"hours":    "Mon–Sun 08:00–20:00 IST",
			"channels": []string{"PHONE", "EMAIL", "WEB"},
		},
		"zeon-charging": {
			"@context": coreCtx,
			"@type":    "beckn:SupportInfo",
			"name":     "Zeon Charging Support",
			"phone":    "18003456",
			"email":    "help@zeoncharging.in",
			"url":      "https://support.zeoncharging.in/ticket",
			"hours":    "24/7",
			"channels": []string{"PHONE", "EMAIL", "WEB", "CHAT"},
		},
	}

	if c, ok := contacts[providerId]; ok {
		return c
	}
	return map[string]interface{}{
		"@context": coreCtx,
		"@type":    "beckn:SupportInfo",
		"name":     "Mock BPP Support Team",
		"phone":    "18001080",
		"email":    "support@mock-bpp.example.com",
		"url":      "https://support.mock-bpp.example.com/ticket",
		"hours":    "Mon–Sun 24/7 IST",
		"channels": []string{"PHONE", "EMAIL", "WEB", "CHAT"},
	}
}
