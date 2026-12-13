package store

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/warmulti/ibsx-bot/internal/models"
)

// MemoryStore is a thread-safe in-memory Repository used for unit testing IBSX_BOT without PostgreSQL.
type MemoryStore struct {
	mu          sync.RWMutex
	Admins      map[string]*models.Admin
	Groups      map[string]*models.UserGroup
	Users       map[string]*models.User
	Sessions    map[string]*models.ActiveSession
	XUIPanels   map[string]*models.XUIPanel
	DepositLogs []*models.DepositLog
	UserSaves   []*models.AddUserSave
	BotCfg      *models.BotSettings
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		Admins:    make(map[string]*models.Admin),
		Groups:    make(map[string]*models.UserGroup),
		Users:     make(map[string]*models.User),
		Sessions:  make(map[string]*models.ActiveSession),
		XUIPanels: make(map[string]*models.XUIPanel),
		BotCfg: &models.BotSettings{
			APIBaseURL:     "https://api.telegram.org",
			WelcomeMessage: "به ربات IBS-Next خوش آمدید.",
			UsernamePrefix: "vpn",
			UsernameMode:   "random_digits",
			UsernameLength: 6,
			PasswordMode:   "random_digits",
			PasswordLength: 6,
		},
	}
}

func (m *MemoryStore) Ping(context.Context) error { return nil }
func (m *MemoryStore) Close()                     {}

func (m *MemoryStore) GetAdmin(_ context.Context, id string) (*models.Admin, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.Admins[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *a
	return &cp, nil
}

func (m *MemoryStore) GetAdminByUsername(_ context.Context, username string) (*models.Admin, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, a := range m.Admins {
		if strings.EqualFold(a.Username, username) {
			cp := *a
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) GetAdminByTelegramID(_ context.Context, chatID int64) (*models.Admin, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, a := range m.Admins {
		if a.TelegramChatID != nil && *a.TelegramChatID == chatID {
			cp := *a
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) ListAdmins(_ context.Context) ([]*models.Admin, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*models.Admin
	for _, a := range m.Admins {
		cp := *a
		out = append(out, &cp)
	}
	return out, nil
}

func (m *MemoryStore) UpdateAdmin(_ context.Context, a *models.Admin) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *a
	cp.UpdatedAt = time.Now()
	m.Admins[a.ID] = &cp
	return nil
}

func (m *MemoryStore) ListGroups(_ context.Context) ([]*models.UserGroup, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*models.UserGroup
	for _, g := range m.Groups {
		cp := *g
		out = append(out, &cp)
	}
	return out, nil
}

func (m *MemoryStore) GetGroup(_ context.Context, id string) (*models.UserGroup, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	g, ok := m.Groups[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *g
	return &cp, nil
}

func (m *MemoryStore) ListUsers(_ context.Context, search, status, groupID string) ([]*models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*models.User
	for _, u := range m.Users {
		if status != "" && u.Status != status {
			continue
		}
		if groupID != "" && (u.GroupID == nil || *u.GroupID != groupID) {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(u.Username), strings.ToLower(search)) {
			continue
		}
		cp := *u
		out = append(out, &cp)
	}
	return out, nil
}

func (m *MemoryStore) GetUser(_ context.Context, id string) (*models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.Users[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *MemoryStore) GetUserByUsername(_ context.Context, username string) (*models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, u := range m.Users {
		if strings.EqualFold(u.Username, username) {
			cp := *u
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) CreateUser(_ context.Context, u *models.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	cp := *u
	cp.CreatedAt = time.Now()
	m.Users[u.ID] = &cp
	return nil
}

func (m *MemoryStore) UpdateUser(_ context.Context, u *models.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *u
	cp.UpdatedAt = time.Now()
	m.Users[u.ID] = &cp
	return nil
}

func (m *MemoryStore) CreateAddUserSave(_ context.Context, save *models.AddUserSave) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if save.ID == "" {
		save.ID = uuid.NewString()
	}
	cp := *save
	m.UserSaves = append(m.UserSaves, &cp)
	return nil
}

func (m *MemoryStore) AppendDepositLog(_ context.Context, l *models.DepositLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if l.ID == "" {
		l.ID = uuid.NewString()
	}
	cp := *l
	cp.CreatedAt = time.Now()
	m.DepositLogs = append(m.DepositLogs, &cp)
	return nil
}

func (m *MemoryStore) ListDepositLogs(_ context.Context, adminUsername string, limit int) ([]*models.DepositLog, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*models.DepositLog
	for i := len(m.DepositLogs) - 1; i >= 0; i-- {
		l := m.DepositLogs[i]
		if adminUsername != "" && !strings.EqualFold(l.AdminUsername, adminUsername) {
			continue
		}
		cp := *l
		out = append(out, &cp)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (m *MemoryStore) ListActiveSessions(_ context.Context) ([]*models.ActiveSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*models.ActiveSession
	for _, s := range m.Sessions {
		cp := *s
		out = append(out, &cp)
	}
	return out, nil
}

func (m *MemoryStore) ListUserActiveSessions(_ context.Context, username string) ([]*models.ActiveSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*models.ActiveSession
	for _, s := range m.Sessions {
		if strings.EqualFold(s.Username, username) {
			cp := *s
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (m *MemoryStore) DeleteActiveSession(_ context.Context, uniqueID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.Sessions, uniqueID)
	return nil
}

func (m *MemoryStore) GetXUIPanel(_ context.Context, id string) (*models.XUIPanel, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.XUIPanels[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (m *MemoryStore) ListXUIPanels(_ context.Context) ([]*models.XUIPanel, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*models.XUIPanel
	for _, p := range m.XUIPanels {
		cp := *p
		out = append(out, &cp)
	}
	return out, nil
}

func (m *MemoryStore) GetBotSettings(_ context.Context) (*models.BotSettings, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cp := *m.BotCfg
	return &cp, nil
}

func (m *MemoryStore) UpdateBotRuntimeStatus(_ context.Context, botUsername, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if botUsername != "" {
		m.BotCfg.BotUsername = botUsername
	}
	m.BotCfg.LastStatus = status
	m.BotCfg.UpdatedAt = time.Now()
	return nil
}

func (m *MemoryStore) GetDashboardStats(_ context.Context) (*models.DashboardStats, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := &models.DashboardStats{
		TotalUsers:     int64(len(m.Users)),
		OnlineSessions: int64(len(m.Sessions)),
		TotalGroups:    int64(len(m.Groups)),
		TotalAdmins:    int64(len(m.Admins)),
		TotalXUIPanels: int64(len(m.XUIPanels)),
	}
	for _, u := range m.Users {
		switch u.Status {
		case "active":
			st.ActiveUsers++
		case "expired":
			st.ExpiredUsers++
		case "locked", "disabled":
			st.LockedUsers++
		}
	}
	return st, nil
}
