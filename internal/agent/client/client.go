package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type RegisterRequest struct {
	RegistrationToken string `json:"registration_token"`
	Hostname          string `json:"hostname"`
	IP                string `json:"ip"`
	OS                string `json:"os"`
	OSVersion         string `json:"os_version"`
	Arch              string `json:"arch"`
	K8sNodeName       string `json:"k8s_node_name"`
	AgentVersion      string `json:"agent_version"`
	NodeType          string `json:"node_type"`
}

type RegisterResponse struct {
	NodeID                   string `json:"node_id"`
	AgentToken               string `json:"agent_token"`
	HeartbeatIntervalSeconds int64  `json:"heartbeat_interval_seconds"`
	MetricsIntervalSeconds   int64  `json:"metrics_interval_seconds"`
	TopologyIntervalSeconds  int64  `json:"topology_interval_seconds"`
}

type envelope struct {
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type Client struct {
	server     string
	httpClient *http.Client
}

func New(server string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &Client{server: trimSlash(server), httpClient: httpClient}
}

func (c *Client) Server() string {
	if c == nil {
		return ""
	}
	return c.server
}

func (c *Client) SetServer(server string) {
	if c == nil {
		return
	}
	c.server = trimSlash(server)
}

func (c *Client) Post(path string, payload any, auth string, out any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, c.server+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("content-type", "application/json")
	if auth != "" {
		req.Header.Set("authorization", auth)
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		if env.Error != nil && env.Error.Message != "" {
			return errors.New(env.Error.Message)
		}
		return fmt.Errorf("request failed: %s", res.Status)
	}
	if out != nil && len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("decode data: %w", err)
		}
	}
	return nil
}

func trimSlash(value string) string {
	return strings.TrimRight(strings.TrimSpace(value), "/")
}
