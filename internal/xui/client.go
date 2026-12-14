package xui

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/warmulti/ibsx-bot/internal/models"
)

var ErrPanelInactive = errors.New("3x-ui panel is inactive")

type FlexJSONString string

func (f *FlexJSONString) UnmarshalJSON(b []byte) error {
	trimmed := bytes.TrimSpace(b)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		*f = ""
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*f = FlexJSONString(s)
		return nil
	}
	*f = FlexJSONString(string(trimmed))
	return nil
}

type InboundSummary struct {
	ID             int            `json:"id"`
	Remark         string         `json:"remark"`
	Protocol       string         `json:"protocol"`
	Port           int            `json:"port"`
	Enable         bool           `json:"enable"`
	Listen         string         `json:"listen"`
	Settings       FlexJSONString `json:"settings"`
	StreamSettings FlexJSONString `json:"streamSettings"`
	ClientStats    []ClientStat   `json:"clientStats"`
	ClientCount    int            `json:"client_count"`
}

type ClientStat struct {
	ID         int    `json:"id"`
	InboundID  int    `json:"inboundId"`
	Enable     bool   `json:"enable"`
	Email      string `json:"email"`
	Up         int64  `json:"up"`
	Down       int64  `json:"down"`
	ExpiryTime int64  `json:"expiryTime"`
	Total      int64  `json:"total"`
}

type ClientSpec struct {
	ID         string `json:"id,omitempty"`
	Password   string `json:"password,omitempty"`
	Flow       string `json:"flow,omitempty"`
	Email      string `json:"email"`
	LimitIP    int    `json:"limitIp"`
	TotalGB    int64  `json:"totalGB"`
	ExpiryTime int64  `json:"expiryTime"`
	Enable     bool   `json:"enable"`
	TgID       string `json:"tgId"`
	SubID      string `json:"subId"`
	Reset      int    `json:"reset"`
}

type apiResp struct {
	Success bool            `json:"success"`
	Msg     string          `json:"msg"`
	Obj     json.RawMessage `json:"obj"`
}

type Client struct {
	panel      *models.XUIPanel
	httpClient *http.Client
	baseURL    string
	loggedIn   bool
}

func NewClient(panel *models.XUIPanel) *Client {
	jar, _ := cookiejar.New(nil)
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: panel.InsecureTLS},
	}
	return &Client{
		panel:   panel,
		baseURL: strings.TrimRight(strings.TrimSpace(panel.BaseURL), "/"),
		httpClient: &http.Client{
			Jar:       jar,
			Transport: tr,
			Timeout:   12 * time.Second,
		},
	}
}

func (c *Client) Login(ctx context.Context) error {
	if strings.TrimSpace(c.panel.APIKey) != "" {
		c.loggedIn = true
		return nil
	}
	form := url.Values{}
	form.Set("username", c.panel.Username)
	form.Set("password", c.panel.Password)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/login", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("connect 3x-ui %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("3x-ui login HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var ar apiResp
	if err := json.Unmarshal(body, &ar); err != nil {
		return fmt.Errorf("3x-ui invalid login response: %s", truncateStr(string(body), 120))
	}
	if !ar.Success {
		return fmt.Errorf("3x-ui login failed: %s", ar.Msg)
	}
	c.loggedIn = true
	return nil
}

func (c *Client) ensureLogin(ctx context.Context) error {
	if strings.TrimSpace(c.panel.APIKey) != "" {
		return nil
	}
	if c.loggedIn {
		return nil
	}
	return c.Login(ctx)
}

func (c *Client) doJSON(ctx context.Context, method, path string, payload any) (*apiResp, error) {
	if err := c.ensureLogin(ctx); err != nil {
		return nil, err
	}
	var bodyReader io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if apiKey := strings.TrimSpace(c.panel.APIKey); apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusFound {
		if strings.TrimSpace(c.panel.APIKey) != "" {
			return nil, fmt.Errorf("3x-ui API key unauthorized (HTTP %d)", resp.StatusCode)
		}
		c.loggedIn = false
		if err := c.Login(ctx); err != nil {
			return nil, err
		}
		return c.doJSON(ctx, method, path, payload)
	}
	var ar apiResp
	if err := json.Unmarshal(raw, &ar); err != nil {
		return nil, fmt.Errorf("3x-ui decode error (HTTP %d): %s", resp.StatusCode, truncateStr(string(raw), 120))
	}
	if !ar.Success {
		return &ar, fmt.Errorf("3x-ui error: %s", ar.Msg)
	}
	return &ar, nil
}

func (c *Client) ListInbounds(ctx context.Context) ([]InboundSummary, error) {
	ar, err := c.doJSON(ctx, http.MethodGet, "/panel/api/inbounds/list", nil)
	if err != nil {
		return nil, err
	}
	var list []InboundSummary
	if err := json.Unmarshal(ar.Obj, &list); err != nil {
		return nil, err
	}
	for i := range list {
		list[i].ClientCount = len(list[i].ClientStats)
	}
	return list, nil
}

func (c *Client) GetInbound(ctx context.Context, inboundID int) (*InboundSummary, error) {
	list, err := c.ListInbounds(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == inboundID {
			return &list[i], nil
		}
	}
	return nil, fmt.Errorf("inbound %d not found on 3x-ui panel %s", inboundID, c.panel.Name)
}

func (c *Client) AddClient(ctx context.Context, inboundID int, spec ClientSpec) error {
	settingsJSON, err := json.Marshal(map[string]any{"clients": []ClientSpec{spec}})
	if err != nil {
		return err
	}
	_, err = c.doJSON(ctx, http.MethodPost, "/panel/api/inbounds/addClient", map[string]any{
		"id":       inboundID,
		"settings": string(settingsJSON),
	})
	return err
}

func (c *Client) UpdateClient(ctx context.Context, clientKey string, inboundID int, spec ClientSpec) error {
	settingsJSON, err := json.Marshal(map[string]any{"clients": []ClientSpec{spec}})
	if err != nil {
		return err
	}
	_, err = c.doJSON(ctx, http.MethodPost, "/panel/api/inbounds/updateClient/"+url.PathEscape(clientKey), map[string]any{
		"id":       inboundID,
		"settings": string(settingsJSON),
	})
	return err
}

func (c *Client) ResetClientTraffic(ctx context.Context, inboundID int, email string) error {
	_, err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/panel/api/inbounds/%d/resetClientTraffic/%s", inboundID, url.PathEscape(email)), nil)
	return err
}

func BuildShareLink(panel *models.XUIPanel, inb *InboundSummary, clientUUID, email, flow string) string {
	host := strings.TrimSpace(panel.PublicHost)
	if host == "" {
		if u, err := url.Parse(panel.BaseURL); err == nil {
			host = u.Hostname()
		}
	}
	if host == "" {
		host = "127.0.0.1"
	}

	var stream struct {
		Network         string `json:"network"`
		Security        string `json:"security"`
		RealitySettings struct {
			ServerNames []string `json:"serverNames"`
			ShortIDs    []string `json:"shortIds"`
			Settings    struct {
				PublicKey   string `json:"publicKey"`
				Fingerprint string `json:"fingerprint"`
				SpiderX     string `json:"spiderX"`
			} `json:"settings"`
		} `json:"realitySettings"`
		TLSSettings struct {
			ServerName string `json:"serverName"`
			Settings   struct {
				Fingerprint string `json:"fingerprint"`
			} `json:"settings"`
		} `json:"tlsSettings"`
		WSSettings struct {
			Path    string            `json:"path"`
			Host    string            `json:"host"`
			Headers map[string]string `json:"headers"`
		} `json:"wsSettings"`
		GRPCSettings struct {
			ServiceName string `json:"serviceName"`
		} `json:"grpcSettings"`
		HTTPUpgradeSettings struct {
			Path string `json:"path"`
			Host string `json:"host"`
		} `json:"httpupgradeSettings"`
	}
	_ = json.Unmarshal([]byte(inb.StreamSettings), &stream)
	if stream.Network == "" {
		stream.Network = "tcp"
	}
	if stream.Security == "" {
		stream.Security = "none"
	}

	remark := url.QueryEscape(fmt.Sprintf("%s-%s", inb.Remark, email))
	proto := strings.ToLower(inb.Protocol)

	switch proto {
	case "vless", "trojan":
		q := url.Values{}
		q.Set("type", stream.Network)
		q.Set("security", stream.Security)
		if proto == "vless" && flow != "" {
			q.Set("flow", flow)
		}
		switch stream.Security {
		case "reality":
			if stream.RealitySettings.Settings.PublicKey != "" {
				q.Set("pbk", stream.RealitySettings.Settings.PublicKey)
			}
			fp := stream.RealitySettings.Settings.Fingerprint
			if fp == "" {
				fp = "chrome"
			}
			q.Set("fp", fp)
			if len(stream.RealitySettings.ServerNames) > 0 {
				q.Set("sni", stream.RealitySettings.ServerNames[0])
			}
			if len(stream.RealitySettings.ShortIDs) > 0 {
				q.Set("sid", stream.RealitySettings.ShortIDs[0])
			}
			if stream.RealitySettings.Settings.SpiderX != "" {
				q.Set("spx", stream.RealitySettings.Settings.SpiderX)
			}
		case "tls":
			if stream.TLSSettings.ServerName != "" {
				q.Set("sni", stream.TLSSettings.ServerName)
			}
			if stream.TLSSettings.Settings.Fingerprint != "" {
				q.Set("fp", stream.TLSSettings.Settings.Fingerprint)
			}
		}
		switch stream.Network {
		case "ws":
			if stream.WSSettings.Path != "" {
				q.Set("path", stream.WSSettings.Path)
			}
			wsHost := stream.WSSettings.Host
			if wsHost == "" {
				wsHost = stream.WSSettings.Headers["Host"]
			}
			if wsHost != "" {
				q.Set("host", wsHost)
			}
		case "grpc":
			if stream.GRPCSettings.ServiceName != "" {
				q.Set("serviceName", stream.GRPCSettings.ServiceName)
			}
		case "httpupgrade":
			if stream.HTTPUpgradeSettings.Path != "" {
				q.Set("path", stream.HTTPUpgradeSettings.Path)
			}
			if stream.HTTPUpgradeSettings.Host != "" {
				q.Set("host", stream.HTTPUpgradeSettings.Host)
			}
		}
		return fmt.Sprintf("%s://%s@%s:%d?%s#%s", proto, clientUUID, host, inb.Port, q.Encode(), remark)

	case "vmess":
		vm := map[string]any{
			"v":    "2",
			"ps":   fmt.Sprintf("%s-%s", inb.Remark, email),
			"add":  host,
			"port": strconv.Itoa(inb.Port),
			"id":   clientUUID,
			"aid":  "0",
			"net":  stream.Network,
			"type": "none",
			"host": stream.WSSettings.Host,
			"path": stream.WSSettings.Path,
			"tls":  stream.Security,
			"sni":  stream.TLSSettings.ServerName,
		}
		raw, _ := json.Marshal(vm)
		return "vmess://" + base64.StdEncoding.EncodeToString(raw)

	default:
		return fmt.Sprintf("%s://%s@%s:%d#%s", proto, clientUUID, host, inb.Port, remark)
	}
}

func DetectDefaultFlow(inb *InboundSummary) string {
	if !strings.EqualFold(inb.Protocol, "vless") {
		return ""
	}
	lower := strings.ToLower(string(inb.StreamSettings))
	if strings.Contains(lower, `"reality"`) && (strings.Contains(lower, `"tcp"`) || !strings.Contains(lower, `"ws"`)) {
		return "xtls-rprx-vision"
	}
	return ""
}

func BuildSubURL(panel *models.XUIPanel, subID string) string {
	if strings.TrimSpace(panel.SubBaseURL) == "" || subID == "" {
		return ""
	}
	return strings.TrimRight(strings.TrimSpace(panel.SubBaseURL), "/") + "/" + subID
}

func truncateStr(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
