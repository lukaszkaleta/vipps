package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/lukaszkaleta/vipps"
)

type HttpPayments struct {
	client        *http.Client
	headers       vipps.Headers
	url           string
	tokenProvider vipps.TokenProvider
}

func NewDefaultHttpPayments() vipps.Payments {
	headers, err := vipps.HeadersFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	url, err := vipps.UrlFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	client := http.DefaultClient
	tokenProvider := NewAccessToken(client, headers, url)
	return NewHttpPayments(client, headers, url, tokenProvider)
}

func NewHttpPayments(client *http.Client, headers vipps.Headers, url string, tokenProvider vipps.TokenProvider) vipps.Payments {
	return &HttpPayments{
		client:        client,
		headers:       headers,
		url:           url,
		tokenProvider: tokenProvider,
	}
}

func (h *HttpPayments) Create(ctx context.Context, payload vipps.PaymentPayload) (vipps.PaymentResponse, error) {
	endpointUrl := h.url + "/epayment/v1/payments"

	body, err := json.Marshal(payload)
	if err != nil {
		return vipps.PaymentResponse{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpointUrl, bytes.NewReader(body))
	if err != nil {
		return vipps.PaymentResponse{}, err
	}

	token, err := h.tokenProvider.Get(ctx)
	if err != nil {
		return vipps.PaymentResponse{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token.AccessToken))
	req.Header.Set(HeaderClientID, h.headers.ClientId)
	req.Header.Set(HeaderSubscriptionKey, h.headers.SubscriptionKey)
	req.Header.Set(HeaderMerchantSerialNumber, h.headers.MerchantSerialNumber)
	req.Header.Set("Vipps-System-Name", "acme")
	req.Header.Set("Vipps-System-Version", "3.1.2")
	req.Header.Set("Vipps-System-Plugin-Name", "acme-webshop")
	req.Header.Set("Vipps-System-Plugin-Version", "4.5.6")

	resp, err := h.client.Do(req)
	if err != nil {
		return vipps.PaymentResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(resp.Body)
		return vipps.PaymentResponse{}, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, body)
	}

	var paymentResponse vipps.PaymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&paymentResponse); err != nil {
		return vipps.PaymentResponse{}, err
	}

	return paymentResponse, nil
}
