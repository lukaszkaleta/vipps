package vipps

import (
	"fmt"
	"os"
)

func HeadersFromEnv() (Headers, error) {
	h := Headers{
		ClientId:             os.Getenv("CLIENT_ID"),
		ClientSecret:         os.Getenv("CLIENT_SECRET"),
		SubscriptionKey:      os.Getenv("OCP_APIM_SUBSCRIPTION_KEY"),
		MerchantSerialNumber: os.Getenv("MERCHANT_SERIAL_NUMBER"),
	}

	if h.ClientId == "" {
		return Headers{}, fmt.Errorf("CLIENT_ID is required")
	}
	if h.ClientSecret == "" {
		return Headers{}, fmt.Errorf("CLIENT_SECRET is required")
	}
	if h.SubscriptionKey == "" {
		return Headers{}, fmt.Errorf("OCP_APIM_SUBSCRIPTION_KEY is required")
	}
	if h.MerchantSerialNumber == "" {
		return Headers{}, fmt.Errorf("MERCHANT_SERIAL_NUMBER is required")
	}
	return h, nil
}

func UrlFromEnv() (string, error) {
	vippsUrl := os.Getenv("VIPPS_API_ENDPOINT")
	if vippsUrl == "" {
		return "", fmt.Errorf("VIPPS_API_ENDPOINT is required")
	}
	return vippsUrl, nil
}
