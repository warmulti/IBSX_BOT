package store

import (
	"context"
	"errors"

	"github.com/warmulti/ibsx-bot/internal/models"
)

var ErrNotFound = errors.New("not found")

// Repository defines the exact subset of IBS-Next database operations required by IBSX_BOT.
type Repository interface {
	Ping(ctx context.Context) error
	Close()

	// Admins & Resellers
	GetAdmin(ctx context.Context, id string) (*models.Admin, error)
	GetAdminByUsername(ctx context.Context, username string) (*models.Admin, error)
	GetAdminByTelegramID(ctx context.Context, chatID int64) (*models.Admin, error)
	ListAdmins(ctx context.Context) ([]*models.Admin, error)
	UpdateAdmin(ctx context.Context, a *models.Admin) error

	// Groups
	ListGroups(ctx context.Context) ([]*models.UserGroup, error)
	GetGroup(ctx context.Context, id string) (*models.UserGroup, error)

	// Users
	ListUsers(ctx context.Context, search, status, groupID string) ([]*models.User, error)
	GetUser(ctx context.Context, id string) (*models.User, error)
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	CreateUser(ctx context.Context, u *models.User) error
	UpdateUser(ctx context.Context, u *models.User) error

	// Add User Saves & Deposit Logs
	CreateAddUserSave(ctx context.Context, save *models.AddUserSave) error
	AppendDepositLog(ctx context.Context, l *models.DepositLog) error
	ListDepositLogs(ctx context.Context, adminUsername string, limit int) ([]*models.DepositLog, error)

	// Active Sessions
	ListActiveSessions(ctx context.Context) ([]*models.ActiveSession, error)
	ListUserActiveSessions(ctx context.Context, username string) ([]*models.ActiveSession, error)
	DeleteActiveSession(ctx context.Context, uniqueID string) error

	// 3X-UI Panels
	GetXUIPanel(ctx context.Context, id string) (*models.XUIPanel, error)
	ListXUIPanels(ctx context.Context) ([]*models.XUIPanel, error)

	// Bot Settings & Stats
	GetBotSettings(ctx context.Context) (*models.BotSettings, error)
	UpdateBotRuntimeStatus(ctx context.Context, botUsername, status string) error
	GetDashboardStats(ctx context.Context) (*models.DashboardStats, error)
}
