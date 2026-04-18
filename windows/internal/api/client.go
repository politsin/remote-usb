package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"remote-usb-windows/internal/protocol"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (c *Client) ListDevices(ctx context.Context) (protocol.ListDevicesResponse, error) {
	var response protocol.ListDevicesResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/v1/devices", nil, &response)
	return response, err
}

func (c *Client) AcquireLease(ctx context.Context, request protocol.LeaseAcquireRequest) (protocol.LeaseAcquireResponse, error) {
	var response protocol.LeaseAcquireResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/v1/leases", request, &response)
	return response, err
}

func (c *Client) ReleaseLease(ctx context.Context, request protocol.LeaseReleaseRequest) (protocol.LeaseReleaseResponse, error) {
	var response protocol.LeaseReleaseResponse
	err := c.doJSON(ctx, http.MethodDelete, "/api/v1/leases", request, &response)
	return response, err
}

func (c *Client) ServerState(ctx context.Context) (protocol.ServerStateResponse, error) {
	var response protocol.ServerStateResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/v1/server", nil, &response)
	return response, err
}

func (c *Client) Heartbeat(ctx context.Context, request protocol.ClientHeartbeatRequest) (protocol.ClientHeartbeatResponse, error) {
	var response protocol.ClientHeartbeatResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/usb/clients/heartbeat", request, &response)
	return response, err
}

func (c *Client) doJSON(ctx context.Context, method, path string, requestBody any, responseBody any) error {
	var bodyReader *bytes.Reader

	if requestBody == nil {
		bodyReader = bytes.NewReader(nil)
	} else {
		body, err := json.Marshal(requestBody)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return err
	}
	if requestBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errPayload struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errPayload)
		if errPayload.Error != "" {
			return fmt.Errorf("%s", errPayload.Error)
		}
		return fmt.Errorf("server returned %s", resp.Status)
	}

	if responseBody == nil {
		return nil
	}

	return json.NewDecoder(resp.Body).Decode(responseBody)
}
