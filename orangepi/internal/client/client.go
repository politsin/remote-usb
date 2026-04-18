package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"remote-usb/internal/protocol"
	"remote-usb/internal/usbip"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
	usb        *usbip.Runner
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		usb: usbip.NewRunner(),
	}
}

func (c *Client) List(ctx context.Context) ([]protocol.Device, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/devices", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned %s", resp.Status)
	}

	var payload protocol.ListDevicesResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	return payload.Devices, nil
}

func (c *Client) Export(ctx context.Context, busID string) error {
	body, err := json.Marshal(protocol.ExportRequest{BusID: busID})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/export", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errPayload map[string]string
		_ = json.NewDecoder(resp.Body).Decode(&errPayload)
		if msg := errPayload["error"]; msg != "" {
			return errorsNew(msg)
		}
		return fmt.Errorf("server returned %s", resp.Status)
	}

	return nil
}

func (c *Client) Attach(ctx context.Context, busID string) error {
	if err := c.Export(ctx, busID); err != nil {
		return err
	}

	host, err := hostFromBaseURL(c.baseURL)
	if err != nil {
		return err
	}

	return c.usb.Attach(ctx, host, busID)
}

func hostFromBaseURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if u.Hostname() == "" {
		return "", fmt.Errorf("invalid server URL: %s", raw)
	}
	return u.Hostname(), nil
}

func errorsNew(msg string) error {
	return fmt.Errorf("%s", msg)
}
