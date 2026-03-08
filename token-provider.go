package vipps

import "context"

type TokenProvider interface {
	Get(ctx context.Context) (Token, error)
}

type Headers struct {
	ClientId             string
	ClientSecret         string
	SubscriptionKey      string
	MerchantSerialNumber string
}

type Token struct {
	TokenType    string `json:"token_type"`
	ExpiresIn    string `json:"expires_in"`
	ExtExpiresIn string `json:"ext_expires_in"`
	AccessToken  string `json:"access_token"`
	ExpiresOn    string `json:"expires_on"`
	NotBefore    string `json:"not_before"`
	Resource     string `json:"resource"`
}
