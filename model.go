package vipps

type PaymentResponse struct {
	PaymentID string `json:"paymentId"`
}

type PaymentPayload struct {
	Amount   Amount   `json:"amount"`
	Customer Customer `json:"customer"`
}

type Amount struct {
	Currency string `json:"currency"`
	Value    int    `json:"value"`
}

type Customer struct {
	PhoneNumber string `json:"phoneNumber"`
}

type Method struct {
	Type           string   `json:"type"`
	BlockedSources []string `json:"blockedSources"`
}
