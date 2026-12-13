package xui

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/warmulti/ibsx-bot/internal/models"
	"github.com/warmulti/ibsx-bot/internal/store"
)

// Manager provisions, updates, and resets Sanaei 3X-UI clients directly from IBSX_BOT.
type Manager struct {
	Store store.Repository
}

func NewManager(st store.Repository) *Manager {
	return &Manager{Store: st}
}

func (m *Manager) ProvisionUser(ctx context.Context, u *models.User, grp *models.UserGroup, panelID string, inboundID int) error {
	panel, err := m.Store.GetXUIPanel(ctx, panelID)
	if err != nil {
		return fmt.Errorf("3x-ui panel not found: %w", err)
	}
	if !panel.IsActive {
		return ErrPanelInactive
	}

	c := NewClient(panel)
	inb, err := c.GetInbound(ctx, inboundID)
	if err != nil {
		return err
	}

	isUpdate := u.XUIClientUUID != "" && u.XUIPanelID != nil && *u.XUIPanelID == panelID && u.XUIInboundID == inboundID
	clientKey := u.XUIClientUUID
	if clientKey == "" {
		clientKey = uuid.NewString()
	}
	subID := u.XUISubID
	if subID == "" {
		subID = randomHex(8)
	}
	email := u.XUIEmail
	if email == "" {
		email = u.Username
	}

	spec := m.buildClientSpec(u, grp, inb, clientKey, subID, email)
	if isUpdate {
		err = c.UpdateClient(ctx, clientKey, inboundID, spec)
	} else {
		err = c.AddClient(ctx, inboundID, spec)
	}
	if err != nil {
		return err
	}

	u.XUIPanelID = &panel.ID
	u.XUIInboundID = inboundID
	u.XUIClientUUID = clientKey
	u.XUISubID = subID
	u.XUIEmail = email
	u.XUIShareLink = BuildShareLink(panel, inb, clientKey, email, spec.Flow)
	u.XUISubURL = BuildSubURL(panel, subID)
	return m.Store.UpdateUser(ctx, u)
}

func (m *Manager) SyncUserState(ctx context.Context, u *models.User) error {
	if u.XUIPanelID == nil || *u.XUIPanelID == "" || u.XUIInboundID <= 0 || u.XUIClientUUID == "" {
		return nil
	}
	var grp *models.UserGroup
	if u.GroupID != nil && *u.GroupID != "" {
		grp, _ = m.Store.GetGroup(ctx, *u.GroupID)
	}
	return m.ProvisionUser(ctx, u, grp, *u.XUIPanelID, u.XUIInboundID)
}

func (m *Manager) ResetUserTraffic(ctx context.Context, u *models.User) error {
	if u.XUIPanelID == nil || *u.XUIPanelID == "" || u.XUIInboundID <= 0 || u.XUIEmail == "" {
		return nil
	}
	panel, err := m.Store.GetXUIPanel(ctx, *u.XUIPanelID)
	if err != nil {
		return err
	}
	c := NewClient(panel)
	if err := c.ResetClientTraffic(ctx, u.XUIInboundID, u.XUIEmail); err != nil {
		return err
	}
	u.XUILastSyncedBytes = 0
	return m.Store.UpdateUser(ctx, u)
}

func (m *Manager) buildClientSpec(u *models.User, grp *models.UserGroup, inb *InboundSummary, clientKey, subID, email string) ClientSpec {
	mode := u.TrafficMode
	if (mode == "" || mode == "inherit") && grp != nil {
		mode = grp.TrafficMode
	}
	var totalBytes int64
	switch mode {
	case "unlimited":
		totalBytes = 0
	case "monthly":
		totalBytes = u.MonthlyTrafficLimitBytes
		if totalBytes <= 0 && grp != nil {
			totalBytes = grp.MonthlyTrafficBytes
		}
	case "total":
		totalBytes = u.TrafficLimitBytes
		if totalBytes <= 0 && grp != nil {
			totalBytes = grp.TotalTrafficBytes
		}
	case "monthly_and_total":
		mLim := u.MonthlyTrafficLimitBytes
		if mLim <= 0 && grp != nil {
			mLim = grp.MonthlyTrafficBytes
		}
		tLim := u.TrafficLimitBytes
		if tLim <= 0 && grp != nil {
			tLim = grp.TotalTrafficBytes
		}
		if mLim > 0 && (tLim <= 0 || mLim < tLim) {
			totalBytes = mLim
		} else {
			totalBytes = tLim
		}
	}

	var expiryMs int64
	if u.ExpiresAt != nil {
		expiryMs = u.ExpiresAt.UnixMilli()
	} else if u.RelExpValue != nil && *u.RelExpValue > 0 {
		if target := models.AddDuration(time.Now(), *u.RelExpValue, u.RelExpUnit); target != nil {
			expiryMs = -time.Until(*target).Milliseconds()
		}
	} else if grp != nil && grp.DurationValue > 0 && grp.DurationUnit != "unlimited" {
		if target := models.AddDuration(time.Now(), grp.DurationValue, grp.DurationUnit); target != nil {
			if grp.ExpireMode == "first_login" {
				expiryMs = -time.Until(*target).Milliseconds()
			} else {
				expiryMs = target.UnixMilli()
			}
		}
	}

	limitIP := 0
	if u.SimultaneousUse != nil && *u.SimultaneousUse > 0 {
		limitIP = *u.SimultaneousUse
	} else if grp != nil && grp.SimultaneousUse != nil && *grp.SimultaneousUse > 0 {
		limitIP = *grp.SimultaneousUse
	}

	spec := ClientSpec{
		Email:      email,
		LimitIP:    limitIP,
		TotalGB:    totalBytes,
		ExpiryTime: expiryMs,
		Enable:     u.Status == "active",
		SubID:      subID,
	}
	if strings.EqualFold(inb.Protocol, "trojan") {
		spec.Password = clientKey
	} else {
		spec.ID = clientKey
		spec.Flow = DetectDefaultFlow(inb)
	}
	return spec
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
