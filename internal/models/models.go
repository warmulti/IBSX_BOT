package models

import "time"

// Admin represents an IBS-Next system administrator or reseller.
type Admin struct {
	ID              string    `json:"id"`
	LegacyIBSngID   *int      `json:"legacy_ibsng_id,omitempty"`
	Username        string    `json:"username"`
	PasswordHash    string    `json:"-"`
	FullName        string    `json:"full_name"`
	Role            string    `json:"role"` // superadmin, admin, reseller, operator
	ParentID        *string   `json:"parent_id,omitempty"`
	DepositBalance  float64   `json:"deposit_balance"`
	DepositLimit    float64   `json:"deposit_limit"`
	DiscountPercent float64   `json:"discount_percent"`
	MaxUsers        int       `json:"max_users"`
	AllowedGroupIDs []string  `json:"allowed_group_ids"`
	TelegramChatID  *int64    `json:"telegram_chat_id,omitempty"`
	Permissions     []string  `json:"permissions"`
	Comment         string    `json:"comment"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// XUIPanel represents a connected Sanaei 3X-UI server stored in IBS-Next PostgreSQL.
type XUIPanel struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	BaseURL         string     `json:"base_url"`
	Username        string     `json:"username"`
	Password        string     `json:"password,omitempty"`
	APIKey          string     `json:"api_key,omitempty"`
	PublicHost      string     `json:"public_host"`
	SubBaseURL      string     `json:"sub_base_url"`
	InsecureTLS     bool       `json:"insecure_tls"`
	IsActive        bool       `json:"is_active"`
	SyncIntervalSec int        `json:"sync_interval_sec"`
	LastSyncAt      *time.Time `json:"last_sync_at,omitempty"`
	LastStatus      string     `json:"last_status"`
	Description     string     `json:"description"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// BotSettings mirrors the `bot_settings` table in IBS-Next PostgreSQL.
type BotSettings struct {
	Enabled         bool      `json:"enabled"`
	BotToken        string    `json:"bot_token"`
	APIBaseURL      string    `json:"api_base_url"`
	ProxyURL        string    `json:"proxy_url"`
	AdminChatIDs    []int64   `json:"admin_chat_ids"`
	WelcomeMessage  string    `json:"welcome_message"`
	SupportContact  string    `json:"support_contact"`
	PaymentCardInfo string    `json:"payment_card_info"`
	UsernamePrefix  string    `json:"username_prefix"`
	UsernameMode    string    `json:"username_mode"`
	UsernameLength  int       `json:"username_length"`
	PasswordMode    string    `json:"password_mode"`
	PasswordLength  int       `json:"password_length"`
	BotUsername     string    `json:"bot_username"`
	LastStatus      string    `json:"last_status"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ChargeRules captures IBS-Next group billing rules.
type ChargeRules struct {
	DownloadMultiplier float64 `json:"download_multiplier,omitempty"`
	UploadMultiplier   float64 `json:"upload_multiplier,omitempty"`
	NightFreeEnabled   bool    `json:"night_free_enabled,omitempty"`
	NightStartHour     int     `json:"night_start_hour,omitempty"`
	NightEndHour       int     `json:"night_end_hour,omitempty"`
	NightMultiplier    float64 `json:"night_multiplier,omitempty"`
	FUPEnabled         bool    `json:"fup_enabled,omitempty"`
	FUPThresholdBytes  int64   `json:"fup_threshold_bytes,omitempty"`
	FUPDownloadKbps    int     `json:"fup_download_kbps,omitempty"`
	FUPUploadKbps      int     `json:"fup_upload_kbps,omitempty"`
	AllowedStartHour   *int    `json:"allowed_start_hour,omitempty"`
	AllowedEndHour     *int    `json:"allowed_end_hour,omitempty"`
}

// UserGroup represents an IBS-Next group (1/3/6/12 month, monthly/unlimited/total traffic, optional 3X-UI binding).
type UserGroup struct {
	ID                  string            `json:"id"`
	LegacyIBSngID       *int              `json:"legacy_ibsng_id,omitempty"`
	Name                string            `json:"name"`
	ChargePlanID        *string           `json:"charge_plan_id,omitempty"`
	IPPoolID            *string           `json:"ip_pool_id,omitempty"`
	OwnerAdminID        *string           `json:"owner_admin_id,omitempty"`
	DurationValue       int               `json:"duration_value"`
	DurationUnit        string            `json:"duration_unit"`
	ExpireMode          string            `json:"expire_mode"`
	TrafficMode         string            `json:"traffic_mode"`
	MonthlyTrafficBytes int64             `json:"monthly_traffic_bytes"`
	TotalTrafficBytes   int64             `json:"total_traffic_bytes"`
	TimeLimitSeconds    int64             `json:"time_limit_seconds"`
	DownloadKbps        int               `json:"download_kbps"`
	UploadKbps          int               `json:"upload_kbps"`
	BurstDownloadKbps   int               `json:"burst_download_kbps"`
	BurstUploadKbps     int               `json:"burst_upload_kbps"`
	SimultaneousUse     *int              `json:"simultaneous_use,omitempty"`
	Price               float64           `json:"price"`
	InterimIntervalSec  int               `json:"interim_interval_sec"`
	Rules               ChargeRules       `json:"rules"`
	AllowedRASIDs       []string          `json:"allowed_ras_ids"`
	AllowedProtocols    []string          `json:"allowed_protocols"`
	XUIPanelID          *string           `json:"xui_panel_id,omitempty"`
	XUIInboundID        int               `json:"xui_inbound_id"`
	Attributes          map[string]string `json:"attributes"`
	Description         string            `json:"description"`
	CreatedAt           time.Time         `json:"created_at"`
	UpdatedAt           time.Time         `json:"updated_at"`
}

// AddDuration adds a relative duration (1/3/6/12 months, days, hours, years) to a base timestamp.
func AddDuration(base time.Time, value int, unit string) *time.Time {
	if value <= 0 || unit == "" || unit == "unlimited" || unit == "never" {
		return nil
	}
	var exp time.Time
	switch unit {
	case "hours", "hour", "Hours":
		exp = base.Add(time.Duration(value) * time.Hour)
	case "days", "day", "Days":
		exp = base.AddDate(0, 0, value)
	case "months", "month", "Months":
		exp = base.AddDate(0, value, 0)
	case "years", "year", "Years":
		exp = base.AddDate(value, 0, 0)
	default:
		exp = base.AddDate(0, value, 0)
	}
	return &exp
}

// User represents an IBS-Next subscriber account.
type User struct {
	ID                       string            `json:"id"`
	LegacyIBSngID            *int              `json:"legacy_ibsng_id,omitempty"`
	Username                 string            `json:"username"`
	PasswordPlain            string            `json:"password_plain,omitempty"`
	FullName                 string            `json:"full_name"`
	Email                    string            `json:"email"`
	Phone                    string            `json:"phone"`
	GroupID                  *string           `json:"group_id,omitempty"`
	ChargePlanID             *string           `json:"charge_plan_id,omitempty"`
	OwnerAdminID             *string           `json:"owner_admin_id,omitempty"`
	Status                   string            `json:"status"`
	LockReason               string            `json:"lock_reason,omitempty"`
	CreditBalance            float64           `json:"credit_balance"`
	TrafficMode              string            `json:"traffic_mode"`
	TrafficLimitBytes        int64             `json:"traffic_limit_bytes"`
	TrafficUsedBytes         int64             `json:"traffic_used_bytes"`
	MonthlyTrafficLimitBytes int64             `json:"monthly_traffic_limit_bytes"`
	MonthlyTrafficUsedBytes  int64             `json:"monthly_traffic_used_bytes"`
	MonthlyResetAt           *time.Time        `json:"monthly_reset_at,omitempty"`
	TimeLimitSeconds         int64             `json:"time_limit_seconds"`
	TimeUsedSeconds          int64             `json:"time_used_seconds"`
	RelExpValue              *int              `json:"rel_exp_value,omitempty"`
	RelExpUnit               string            `json:"rel_exp_unit,omitempty"`
	FirstLoginAt             *time.Time        `json:"first_login_at,omitempty"`
	ExpiresAt                *time.Time        `json:"expires_at,omitempty"`
	SimultaneousUse          *int              `json:"simultaneous_use,omitempty"`
	DownloadKbps             *int              `json:"download_kbps,omitempty"`
	UploadKbps               *int              `json:"upload_kbps,omitempty"`
	StaticIP                 string            `json:"static_ip,omitempty"`
	IPPoolID                 *string           `json:"ip_pool_id,omitempty"`
	MACBinding               string            `json:"mac_binding,omitempty"`
	AllowedRASIDs            []string          `json:"allowed_ras_ids,omitempty"`
	AllowedProtocols         []string          `json:"allowed_protocols,omitempty"`
	XUIPanelID               *string           `json:"xui_panel_id,omitempty"`
	XUIInboundID             int               `json:"xui_inbound_id"`
	XUIClientUUID            string            `json:"xui_client_uuid,omitempty"`
	XUISubID                 string            `json:"xui_sub_id,omitempty"`
	XUIEmail                 string            `json:"xui_email,omitempty"`
	XUIShareLink             string            `json:"xui_share_link,omitempty"`
	XUISubURL                string            `json:"xui_sub_url,omitempty"`
	XUILastSyncedBytes       int64             `json:"xui_last_synced_bytes"`
	TelegramChatID           *int64            `json:"telegram_chat_id,omitempty"`
	CustomAttributes         map[string]string `json:"custom_attributes"`
	Comment                  string            `json:"comment"`
	CreatedAt                time.Time         `json:"created_at"`
	UpdatedAt                time.Time         `json:"updated_at"`
}

// AddUserSave records a batch user creation event ("Add User Saves").
type AddUserSave struct {
	ID            string              `json:"id"`
	LegacyIBSngID *int                `json:"legacy_ibsng_id,omitempty"`
	AdminID       string              `json:"admin_id"`
	AdminUsername string              `json:"admin_username"`
	GroupID       *string             `json:"group_id,omitempty"`
	GroupName     string              `json:"group_name"`
	UserCount     int                 `json:"user_count"`
	Comment       string              `json:"comment"`
	CreatedAt     time.Time           `json:"created_at"`
	Details       []AddUserSaveDetail `json:"details,omitempty"`
}

// AddUserSaveDetail stores each generated username/password pair in a batch save.
type AddUserSaveDetail struct {
	ID            string `json:"id"`
	SaveID        string `json:"save_id"`
	UserID        string `json:"user_id"`
	Username      string `json:"username"`
	PasswordPlain string `json:"password_plain"`
}

// ActiveSession tracks a currently connected RADIUS session.
type ActiveSession struct {
	ID               string    `json:"id"`
	AcctSessionID    string    `json:"acct_session_id"`
	AcctUniqueID     string    `json:"acct_unique_id"`
	UserID           string    `json:"user_id"`
	Username         string    `json:"username"`
	RASID            string    `json:"ras_id"`
	RASName          string    `json:"ras_name"`
	NASIPAddress     string    `json:"nas_ip_address"`
	NASPortID        string    `json:"nas_port_id"`
	FramedIPAddress  string    `json:"framed_ip_address"`
	CallingStationID string    `json:"calling_station_id"`
	CalledStationID  string    `json:"called_station_id"`
	Protocol         string    `json:"protocol"`
	StartedAt        time.Time `json:"started_at"`
	LastUpdateAt     time.Time `json:"last_update_at"`
	SessionTimeSec   int64     `json:"session_time_sec"`
	InputOctets      int64     `json:"input_octets"`
	OutputOctets     int64     `json:"output_octets"`
	CurrentRateLimit string    `json:"current_rate_limit"`
}

// DepositLog tracks admin/reseller wallet deposit changes.
type DepositLog struct {
	ID            string    `json:"id"`
	AdminID       string    `json:"admin_id"`
	AdminUsername string    `json:"admin_username"`
	ActorUsername string    `json:"actor_username"`
	Action        string    `json:"action"`
	DeltaDeposit  float64   `json:"delta_deposit"`
	BalanceAfter  float64   `json:"balance_after"`
	Comment       string    `json:"comment"`
	CreatedAt     time.Time `json:"created_at"`
}

// DashboardStats summarizes real-time IBS-Next metrics.
type DashboardStats struct {
	TotalUsers        int64 `json:"total_users"`
	ActiveUsers       int64 `json:"active_users"`
	ExpiredUsers      int64 `json:"expired_users"`
	LockedUsers       int64 `json:"locked_users"`
	OnlineSessions    int64 `json:"online_sessions"`
	TotalRAS          int64 `json:"total_ras"`
	ActiveRAS         int64 `json:"active_ras"`
	TotalGroups       int64 `json:"total_groups"`
	TotalAdmins       int64 `json:"total_admins"`
	TotalXUIPanels    int64 `json:"total_xui_panels"`
	RecentAuthAccepts int64 `json:"recent_auth_accepts"`
	RecentAuthRejects int64 `json:"recent_auth_rejects"`
	LiveUploadBytes   int64 `json:"live_upload_bytes"`
	LiveDownloadBytes int64 `json:"live_download_bytes"`
}
