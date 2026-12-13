package kicker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/warmulti/ibsx-bot/internal/models"
	"github.com/warmulti/ibsx-bot/internal/store"
)

// Kicker disconnects a subscriber's active RADIUS/MikroTik sessions.
// When IBS_API_URL is configured, it invokes IBS-Next's POST /api/v1/users/{id}/kick
// (executing real RADIUS CoA/PoD & RouterOS API disconnect). Otherwise it falls back
// to removing active session records directly in PostgreSQL.
type Kicker interface {
	KickUser(ctx context.Context, u *models.User) (int, error)
}

type RemoteKicker struct {
	Store   store.Repository
	APIURL  string
	APIUser string
	APIPass string
	client  *http.Client

	mu    sync.Mutex
	token string
}

func NewRemoteKicker(st store.Repository, apiURL, apiUser, apiPass string) *RemoteKicker {
	return &RemoteKicker{
		Store:   st,
		APIURL:  strings.TrimRight(strings.TrimSpace(apiURL), "/"),
		APIUser: strings.TrimSpace(apiUser),
		APIPass: strings.TrimSpace(apiPass),
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (k *RemoteKicker) KickUser(ctx context.Context, u *models.User) (int, error) {
	sessions, _ := k.Store.ListUserActiveSessions(ctx, u.Username)
	count := len(sessions)

	if k.APIURL != "" && k.APIUser != "" && k.APIPass != "" {
		if err := k.kickViaAPI(ctx, u.ID); err == nil {
			return count, nil
		}
	}

	// Fallback: clean active session rows in shared PostgreSQL DB
	for _, s := range sessions {
		_ = k.Store.DeleteActiveSession(ctx, s.AcctUniqueID)
	}
	return count, nil
}

func (k *RemoteKicker) kickViaAPI(ctx context.Context, userID string) error {
	tok, err := k.getToken(ctx, false)
	if err != nil {
		return err
	}
	status, err := k.doKick(ctx, tok, userID)
	if err == nil && status == http.StatusUnauthorized {
		tok, err = k.getToken(ctx, true)
		if err != nil {
			return err
		}
		status, err = k.doKick(ctx, tok, userID)
	}
	if err != nil {
		return err
	}
	if status >= 400 {
		return fmt.Errorf("ibs-next kick HTTP %d", status)
	}
	return nil
}

func (k *RemoteKicker) doKick(ctx context.Context, token, userID string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, k.APIURL+"/api/v1/users/"+userID+"/kick", nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := k.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, nil
}

func (k *RemoteKicker) getToken(ctx context.Context, force bool) (string, error) {
	k.mu.Lock()
	if !force && k.token != "" {
		t := k.token
		k.mu.Unlock()
		return t, nil
	}
	k.mu.Unlock()

	body, _ := json.Marshal(map[string]string{
		"username": k.APIUser,
		"password": k.APIPass,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, k.APIURL+"/api/v1/auth/login", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := k.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("ibs-next login failed HTTP %d", resp.StatusCode)
	}
	var res struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &res); err != nil || res.Token == "" {
		return "", fmt.Errorf("invalid login token response")
	}
	k.mu.Lock()
	k.token = res.Token
	k.mu.Unlock()
	return res.Token, nil
}
