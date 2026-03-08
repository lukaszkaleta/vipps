package http

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/lukaszkaleta/vipps"
)

type TokenProvider struct {
	client  *http.Client
	headers vipps.Headers
	url     string
}

func NewDefaultAccessToken() vipps.TokenProvider {
	headers, err := vipps.HeadersFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	url, err := vipps.UrlFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	return NewAccessToken(nil, headers, url)
}

func NewAccessToken(client *http.Client, headers vipps.Headers, url string) vipps.TokenProvider {
	if client == nil {
		client = http.DefaultClient
	}

	return &TokenProvider{
		client:  client,
		headers: headers,
		url:     url,
	}
}

const (
	HeaderClientID             = "client_id"
	HeaderClientSecret         = "client_secret"
	HeaderSubscriptionKey      = "Ocp-Apim-Subscription-Key"
	HeaderMerchantSerialNumber = "Merchant-Serial-Number"
)

func (h *TokenProvider) Get(ctx context.Context) (vipps.Token, error) {
	endpointUrl := h.url + "/accesstoken/get"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpointUrl, nil)
	if err != nil {
		return vipps.Token{}, err
	}

	req.Header.Set(HeaderClientID, h.headers.ClientId)
	req.Header.Set(HeaderClientSecret, h.headers.ClientSecret)
	req.Header.Set(HeaderSubscriptionKey, h.headers.SubscriptionKey)
	req.Header.Set(HeaderMerchantSerialNumber, h.headers.MerchantSerialNumber)

	resp, err := h.client.Do(req)
	if err != nil {
		return vipps.Token{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return vipps.Token{}, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, body)
	}

	var token vipps.Token
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return vipps.Token{}, err
	}

	return token, nil
}

func FillHeaders(ctx context.Context, tokenProvider TokenProvider) error {
	token, err := tokenProvider.Get(ctx)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token.AccessToken))
	req.Header.Set(HeaderClientID, tokenProvider.headers.ClientId)
	req.Header.Set(HeaderSubscriptionKey, tokenProvider.headers.SubscriptionKey)
	req.Header.Set(HeaderMerchantSerialNumber, tokenProvider.headers.MerchantSerialNumber)

}
