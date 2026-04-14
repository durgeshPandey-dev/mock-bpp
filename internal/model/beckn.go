package model

// Context is the Beckn protocol context shared across all actions.
type Context struct {
	Domain        string   `json:"domain,omitempty"`
	Action        string   `json:"action,omitempty"`
	Location      Location `json:"location,omitempty"`
	Version       string   `json:"version,omitempty"`
	CoreVersion   string   `json:"core_version,omitempty"`
	BapId         string   `json:"bap_id,omitempty"`
	BapUri        string   `json:"bap_uri,omitempty"`
	BppId         string   `json:"bpp_id,omitempty"`
	BppUri        string   `json:"bpp_uri,omitempty"`
	TransactionId string   `json:"transaction_id,omitempty"`
	MessageId     string   `json:"message_id,omitempty"`
	Timestamp     string   `json:"timestamp,omitempty"`
	TTL           string   `json:"ttl,omitempty"`
	SchemaContext []string `json:"schema_context,omitempty"`
}

type Location struct {
	Country Country `json:"country,omitempty"`
	City    City    `json:"city,omitempty"`
}

type Country struct {
	Code string `json:"code,omitempty"`
}

type City struct {
	Code string `json:"code,omitempty"`
}

// BecknRequest is the envelope for any inbound Beckn request.
type BecknRequest struct {
	Context Context                `json:"context"`
	Message map[string]interface{} `json:"message"`
}

// BecknResponse is the envelope for any outbound Beckn callback.
type BecknResponse struct {
	Context Context     `json:"context"`
	Message interface{} `json:"message"`
}

// AckResponse is the synchronous ACK/NACK returned immediately to the caller.
type AckResponse struct {
	Message AckMessage `json:"message"`
}

type AckMessage struct {
	Ack   AckStatus   `json:"ack"`
	Error *AckError   `json:"error,omitempty"`
}

type AckStatus struct {
	Status string `json:"status"` // "ACK" or "NACK"
}

type AckError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
