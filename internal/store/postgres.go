package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/warmulti/ibsx-bot/internal/models"
)

// PostgresStore connects directly to the remote (or local) IBS-Next PostgreSQL database.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore opens a resilient pgxpool connection tuned for remote WAN links.
func NewPostgresStore(ctx context.Context, databaseURL string) (*PostgresStore, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_URL: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.HealthCheckPeriod = 30 * time.Second
	cfg.ConnConfig.ConnectTimeout = 10 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.NewWithConfig: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres ping failed: %w", err)
	}

	ps := &PostgresStore{pool: pool}
	ps.ensureBotSchema(ctx)
	return ps, nil
}

// ensureBotSchema idempotently guarantees telegram columns & bot_settings exist on the target IBS-Next DB.
func (s *PostgresStore) ensureBotSchema(ctx context.Context) {
	const ddl = `
CREATE TABLE IF NOT EXISTS bot_settings (
    id                INT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    enabled           BOOLEAN NOT NULL DEFAULT FALSE,
    bot_token         TEXT NOT NULL DEFAULT '',
    api_base_url      TEXT NOT NULL DEFAULT 'https://api.telegram.org',
    proxy_url         TEXT NOT NULL DEFAULT '',
    admin_chat_ids    JSONB NOT NULL DEFAULT '[]'::jsonb,
    welcome_message   TEXT NOT NULL DEFAULT 'به ربات مدیریت و فروش سرویس IBS-Next خوش آمدید.',
    support_contact   TEXT NOT NULL DEFAULT '',
    payment_card_info TEXT NOT NULL DEFAULT '',
    username_prefix   TEXT NOT NULL DEFAULT 'vpn',
    username_mode     TEXT NOT NULL DEFAULT 'random_digits',
    username_length   INT NOT NULL DEFAULT 6,
    password_mode     TEXT NOT NULL DEFAULT 'random_digits',
    password_length   INT NOT NULL DEFAULT 6,
    bot_username      TEXT NOT NULL DEFAULT '',
    last_status       TEXT NOT NULL DEFAULT 'stopped',
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO bot_settings (id) VALUES (1) ON CONFLICT (id) DO NOTHING;
ALTER TABLE admins ADD COLUMN IF NOT EXISTS telegram_chat_id BIGINT;
ALTER TABLE users  ADD COLUMN IF NOT EXISTS telegram_chat_id BIGINT;
ALTER TABLE xui_panels ADD COLUMN IF NOT EXISTS api_key TEXT NOT NULL DEFAULT '';
`
	if _, err := s.pool.Exec(ctx, ddl); err != nil {
		log.Printf("[DB] warning ensuring telegram bot schema: %v", err)
	}
}

func (s *PostgresStore) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *PostgresStore) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
}

// --- Admins ---
func (s *PostgresStore) GetAdmin(ctx context.Context, id string) (*models.Admin, error) {
	var a models.Admin
	var permsRaw, grpRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, legacy_ibsng_id, username, password_hash, full_name, role, parent_id,
		       deposit_balance, deposit_limit, discount_percent, max_users, allowed_group_ids, telegram_chat_id,
		       permissions, comment, is_active, created_at, updated_at
		FROM admins WHERE id = $1`, id).
		Scan(&a.ID, &a.LegacyIBSngID, &a.Username, &a.PasswordHash, &a.FullName, &a.Role, &a.ParentID,
			&a.DepositBalance, &a.DepositLimit, &a.DiscountPercent, &a.MaxUsers, &grpRaw, &a.TelegramChatID,
			&permsRaw, &a.Comment, &a.IsActive, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(permsRaw, &a.Permissions)
	_ = json.Unmarshal(grpRaw, &a.AllowedGroupIDs)
	return &a, nil
}

func (s *PostgresStore) GetAdminByUsername(ctx context.Context, username string) (*models.Admin, error) {
	var a models.Admin
	var permsRaw, grpRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, legacy_ibsng_id, username, password_hash, full_name, role, parent_id,
		       deposit_balance, deposit_limit, discount_percent, max_users, allowed_group_ids, telegram_chat_id,
		       permissions, comment, is_active, created_at, updated_at
		FROM admins WHERE LOWER(username) = LOWER($1)`, username).
		Scan(&a.ID, &a.LegacyIBSngID, &a.Username, &a.PasswordHash, &a.FullName, &a.Role, &a.ParentID,
			&a.DepositBalance, &a.DepositLimit, &a.DiscountPercent, &a.MaxUsers, &grpRaw, &a.TelegramChatID,
			&permsRaw, &a.Comment, &a.IsActive, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(permsRaw, &a.Permissions)
	_ = json.Unmarshal(grpRaw, &a.AllowedGroupIDs)
	return &a, nil
}

func (s *PostgresStore) GetAdminByTelegramID(ctx context.Context, chatID int64) (*models.Admin, error) {
	var a models.Admin
	var permsRaw, grpRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, legacy_ibsng_id, username, password_hash, full_name, role, parent_id,
		       deposit_balance, deposit_limit, discount_percent, max_users, allowed_group_ids, telegram_chat_id,
		       permissions, comment, is_active, created_at, updated_at
		FROM admins WHERE telegram_chat_id = $1`, chatID).
		Scan(&a.ID, &a.LegacyIBSngID, &a.Username, &a.PasswordHash, &a.FullName, &a.Role, &a.ParentID,
			&a.DepositBalance, &a.DepositLimit, &a.DiscountPercent, &a.MaxUsers, &grpRaw, &a.TelegramChatID,
			&permsRaw, &a.Comment, &a.IsActive, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(permsRaw, &a.Permissions)
	_ = json.Unmarshal(grpRaw, &a.AllowedGroupIDs)
	return &a, nil
}

func (s *PostgresStore) ListAdmins(ctx context.Context) ([]*models.Admin, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, legacy_ibsng_id, username, full_name, role, parent_id,
		       deposit_balance, deposit_limit, discount_percent, max_users, allowed_group_ids, telegram_chat_id,
		       permissions, comment, is_active, created_at, updated_at
		FROM admins ORDER BY username ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*models.Admin
	for rows.Next() {
		var a models.Admin
		var permsRaw, grpRaw []byte
		if err := rows.Scan(&a.ID, &a.LegacyIBSngID, &a.Username, &a.FullName, &a.Role, &a.ParentID,
			&a.DepositBalance, &a.DepositLimit, &a.DiscountPercent, &a.MaxUsers, &grpRaw, &a.TelegramChatID,
			&permsRaw, &a.Comment, &a.IsActive, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(permsRaw, &a.Permissions)
		_ = json.Unmarshal(grpRaw, &a.AllowedGroupIDs)
		out = append(out, &a)
	}
	return out, nil
}

func (s *PostgresStore) UpdateAdmin(ctx context.Context, a *models.Admin) error {
	permsRaw, _ := json.Marshal(a.Permissions)
	grpRaw, _ := json.Marshal(a.AllowedGroupIDs)
	_, err := s.pool.Exec(ctx, `
		UPDATE admins
		SET password_hash=COALESCE(NULLIF($2,''), password_hash),
		    full_name=$3, role=$4, deposit_balance=$5, deposit_limit=$6,
		    discount_percent=$7, max_users=$8, allowed_group_ids=$9, telegram_chat_id=$10,
		    permissions=$11, comment=$12, is_active=$13, updated_at=NOW()
		WHERE id=$1`,
		a.ID, a.PasswordHash, a.FullName, a.Role, a.DepositBalance, a.DepositLimit,
		a.DiscountPercent, a.MaxUsers, grpRaw, a.TelegramChatID, permsRaw, a.Comment, a.IsActive)
	return err
}

// --- Groups ---
const groupSelectCols = `
	id, legacy_ibsng_id, name, charge_plan_id, ip_pool_id, owner_admin_id,
	duration_value, duration_unit, expire_mode, traffic_mode,
	monthly_traffic_bytes, total_traffic_bytes, time_limit_seconds,
	download_kbps, upload_kbps, burst_download_kbps, burst_upload_kbps,
	simultaneous_use, price, interim_interval_sec, rules_json,
	allowed_ras_ids, allowed_protocols, xui_panel_id, xui_inbound_id, attributes, description, created_at, updated_at`

func (s *PostgresStore) ListGroups(ctx context.Context) ([]*models.UserGroup, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+groupSelectCols+` FROM user_groups ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*models.UserGroup
	for rows.Next() {
		g, err := scanGroup(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, nil
}

func (s *PostgresStore) GetGroup(ctx context.Context, id string) (*models.UserGroup, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+groupSelectCols+` FROM user_groups WHERE id=$1`, id)
	g, err := scanGroup(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return g, err
}

// --- Users ---
const userSelectCols = `
	id, legacy_ibsng_id, username, password_plain, full_name, email, phone, group_id, charge_plan_id, owner_admin_id,
	status, lock_reason, credit_balance, traffic_mode, traffic_limit_bytes, traffic_used_bytes,
	monthly_traffic_limit_bytes, monthly_traffic_used_bytes, monthly_reset_at,
	time_limit_seconds, time_used_seconds, rel_exp_value, rel_exp_unit,
	first_login_at, expires_at, simultaneous_use, download_kbps, upload_kbps, COALESCE(host(static_ip),''),
	ip_pool_id, mac_binding, allowed_ras_ids, allowed_protocols,
	xui_panel_id, xui_inbound_id, xui_client_uuid, xui_sub_id, xui_email, xui_share_link, xui_sub_url, xui_last_synced_bytes,
	custom_attributes, comment, created_at, updated_at`

func (s *PostgresStore) ListUsers(ctx context.Context, search, status, groupID string) ([]*models.User, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+userSelectCols+`
		FROM users
		WHERE ($1 = '' OR username ILIKE '%'||$1||'%' OR full_name ILIKE '%'||$1||'%' OR phone ILIKE '%'||$1||'%' OR comment ILIKE '%'||$1||'%')
		  AND ($2 = '' OR status = $2)
		  AND ($3 = '' OR group_id::text = $3)
		ORDER BY created_at DESC LIMIT 500`, search, status, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*models.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, nil
}

func (s *PostgresStore) GetUser(ctx context.Context, id string) (*models.User, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+userSelectCols+` FROM users WHERE id=$1`, id)
	u, err := scanUser(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (s *PostgresStore) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+userSelectCols+` FROM users WHERE LOWER(username)=LOWER($1)`, username)
	u, err := scanUser(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (s *PostgresStore) CreateUser(ctx context.Context, u *models.User) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	if u.Status == "" {
		u.Status = "active"
	}
	if u.TrafficMode == "" {
		u.TrafficMode = "inherit"
	}
	rasRaw, _ := json.Marshal(u.AllowedRASIDs)
	protoRaw, _ := json.Marshal(u.AllowedProtocols)
	attrRaw, _ := json.Marshal(u.CustomAttributes)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO users (id, legacy_ibsng_id, username, password_plain, full_name, email, phone, group_id, charge_plan_id, owner_admin_id,
		                   status, lock_reason, credit_balance, traffic_mode, traffic_limit_bytes, traffic_used_bytes,
		                   monthly_traffic_limit_bytes, monthly_traffic_used_bytes, monthly_reset_at,
		                   time_limit_seconds, time_used_seconds, rel_exp_value, rel_exp_unit,
		                   first_login_at, expires_at, simultaneous_use, download_kbps, upload_kbps, static_ip,
		                   ip_pool_id, mac_binding, allowed_ras_ids, allowed_protocols,
		                   xui_panel_id, xui_inbound_id, xui_client_uuid, xui_sub_id, xui_email, xui_share_link, xui_sub_url, xui_last_synced_bytes,
		                   custom_attributes, comment)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,NULLIF($29,'')::inet,$30,$31,$32,$33,$34,$35,$36,$37,$38,$39,$40,$41,$42,$43)`,
		u.ID, u.LegacyIBSngID, u.Username, u.PasswordPlain, u.FullName, u.Email, u.Phone, u.GroupID, u.ChargePlanID, u.OwnerAdminID,
		u.Status, u.LockReason, u.CreditBalance, u.TrafficMode, u.TrafficLimitBytes, u.TrafficUsedBytes,
		u.MonthlyTrafficLimitBytes, u.MonthlyTrafficUsedBytes, u.MonthlyResetAt,
		u.TimeLimitSeconds, u.TimeUsedSeconds, u.RelExpValue, u.RelExpUnit,
		u.FirstLoginAt, u.ExpiresAt, u.SimultaneousUse, u.DownloadKbps, u.UploadKbps, u.StaticIP,
		u.IPPoolID, u.MACBinding, rasRaw, protoRaw,
		u.XUIPanelID, u.XUIInboundID, u.XUIClientUUID, u.XUISubID, u.XUIEmail, u.XUIShareLink, u.XUISubURL, u.XUILastSyncedBytes,
		attrRaw, u.Comment)
	return err
}

func (s *PostgresStore) UpdateUser(ctx context.Context, u *models.User) error {
	rasRaw, _ := json.Marshal(u.AllowedRASIDs)
	protoRaw, _ := json.Marshal(u.AllowedProtocols)
	attrRaw, _ := json.Marshal(u.CustomAttributes)
	_, err := s.pool.Exec(ctx, `
		UPDATE users
		SET password_plain=COALESCE(NULLIF($2,''), password_plain),
		    full_name=$3, email=$4, phone=$5, group_id=$6, charge_plan_id=$7, status=$8, lock_reason=$9,
		    credit_balance=$10, traffic_mode=$11, traffic_limit_bytes=$12, traffic_used_bytes=$13,
		    monthly_traffic_limit_bytes=$14, monthly_traffic_used_bytes=$15, monthly_reset_at=$16,
		    time_limit_seconds=$17, time_used_seconds=$18, rel_exp_value=$19, rel_exp_unit=$20,
		    first_login_at=$21, expires_at=$22, simultaneous_use=$23, download_kbps=$24, upload_kbps=$25,
		    static_ip=NULLIF($26,'')::inet, ip_pool_id=$27, mac_binding=$28,
		    allowed_ras_ids=$29, allowed_protocols=$30,
		    xui_panel_id=$31, xui_inbound_id=$32, xui_client_uuid=$33, xui_sub_id=$34,
		    xui_email=$35, xui_share_link=$36, xui_sub_url=$37, xui_last_synced_bytes=$38,
		    custom_attributes=$39, comment=$40, updated_at=NOW()
		WHERE id=$1`,
		u.ID, u.PasswordPlain, u.FullName, u.Email, u.Phone, u.GroupID, u.ChargePlanID, u.Status, u.LockReason,
		u.CreditBalance, u.TrafficMode, u.TrafficLimitBytes, u.TrafficUsedBytes,
		u.MonthlyTrafficLimitBytes, u.MonthlyTrafficUsedBytes, u.MonthlyResetAt,
		u.TimeLimitSeconds, u.TimeUsedSeconds, u.RelExpValue, u.RelExpUnit,
		u.FirstLoginAt, u.ExpiresAt, u.SimultaneousUse, u.DownloadKbps, u.UploadKbps,
		u.StaticIP, u.IPPoolID, u.MACBinding, rasRaw, protoRaw,
		u.XUIPanelID, u.XUIInboundID, u.XUIClientUUID, u.XUISubID,
		u.XUIEmail, u.XUIShareLink, u.XUISubURL, u.XUILastSyncedBytes,
		attrRaw, u.Comment)
	return err
}

// --- Add User Saves & Deposit Logs ---
func (s *PostgresStore) CreateAddUserSave(ctx context.Context, save *models.AddUserSave) error {
	if save.ID == "" {
		save.ID = uuid.NewString()
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `
		INSERT INTO add_user_saves (id, legacy_ibsng_id, admin_id, admin_username, group_id, group_name, user_count, comment)
		VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8)`,
		save.ID, save.LegacyIBSngID, save.AdminID, save.AdminUsername, save.GroupID, save.GroupName, save.UserCount, save.Comment)
	if err != nil {
		return err
	}
	for i := range save.Details {
		d := &save.Details[i]
		if d.ID == "" {
			d.ID = uuid.NewString()
		}
		d.SaveID = save.ID
		_, err = tx.Exec(ctx, `
			INSERT INTO add_user_save_details (id, save_id, user_id, username, password_plain)
			VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5)`,
			d.ID, d.SaveID, d.UserID, d.Username, d.PasswordPlain)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *PostgresStore) AppendDepositLog(ctx context.Context, l *models.DepositLog) error {
	if l.ID == "" {
		l.ID = uuid.NewString()
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO deposit_logs (id, admin_id, admin_username, actor_username, action, delta_deposit, balance_after, comment)
		VALUES ($1,NULLIF($2,'')::uuid,$3,$4,$5,$6,$7,$8)`,
		l.ID, l.AdminID, l.AdminUsername, l.ActorUsername, l.Action, l.DeltaDeposit, l.BalanceAfter, l.Comment)
	return err
}

func (s *PostgresStore) ListDepositLogs(ctx context.Context, adminUsername string, limit int) ([]*models.DepositLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, COALESCE(admin_id::text,''), admin_username, actor_username, action, delta_deposit, balance_after, comment, created_at
		FROM deposit_logs
		WHERE ($1 = '' OR LOWER(admin_username)=LOWER($1))
		ORDER BY created_at DESC LIMIT $2`, adminUsername, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*models.DepositLog
	for rows.Next() {
		var l models.DepositLog
		if err := rows.Scan(&l.ID, &l.AdminID, &l.AdminUsername, &l.ActorUsername, &l.Action, &l.DeltaDeposit, &l.BalanceAfter, &l.Comment, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &l)
	}
	return out, nil
}

// --- Active Sessions ---
func (s *PostgresStore) ListActiveSessions(ctx context.Context) ([]*models.ActiveSession, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, acct_session_id, acct_unique_id, COALESCE(user_id::text,''), username, COALESCE(ras_id::text,''),
		       ras_name, host(nas_ip_address), nas_port_id, COALESCE(host(framed_ip_address),''), calling_station_id,
		       called_station_id, protocol, started_at, last_update_at, session_time_sec, input_octets, output_octets, current_rate_limit
		FROM active_sessions ORDER BY started_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*models.ActiveSession
	for rows.Next() {
		sess, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sess)
	}
	return out, nil
}

func (s *PostgresStore) ListUserActiveSessions(ctx context.Context, username string) ([]*models.ActiveSession, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, acct_session_id, acct_unique_id, COALESCE(user_id::text,''), username, COALESCE(ras_id::text,''),
		       ras_name, host(nas_ip_address), nas_port_id, COALESCE(host(framed_ip_address),''), calling_station_id,
		       called_station_id, protocol, started_at, last_update_at, session_time_sec, input_octets, output_octets, current_rate_limit
		FROM active_sessions WHERE LOWER(username)=LOWER($1)`, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*models.ActiveSession
	for rows.Next() {
		sess, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sess)
	}
	return out, nil
}

func (s *PostgresStore) DeleteActiveSession(ctx context.Context, uniqueID string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM active_sessions WHERE acct_unique_id=$1`, uniqueID)
	return err
}

// --- 3X-UI Panels ---
func (s *PostgresStore) GetXUIPanel(ctx context.Context, id string) (*models.XUIPanel, error) {
	var p models.XUIPanel
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, base_url, username, password, api_key, public_host, sub_base_url,
		       insecure_tls, is_active, sync_interval_sec, last_sync_at, last_status, description, created_at, updated_at
		FROM xui_panels WHERE id=$1`, id).
		Scan(&p.ID, &p.Name, &p.BaseURL, &p.Username, &p.Password, &p.APIKey, &p.PublicHost, &p.SubBaseURL,
			&p.InsecureTLS, &p.IsActive, &p.SyncIntervalSec, &p.LastSyncAt, &p.LastStatus, &p.Description, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &p, err
}

func (s *PostgresStore) ListXUIPanels(ctx context.Context) ([]*models.XUIPanel, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, base_url, username, password, api_key, public_host, sub_base_url,
		       insecure_tls, is_active, sync_interval_sec, last_sync_at, last_status, description, created_at, updated_at
		FROM xui_panels ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*models.XUIPanel
	for rows.Next() {
		var p models.XUIPanel
		if err := rows.Scan(&p.ID, &p.Name, &p.BaseURL, &p.Username, &p.Password, &p.APIKey, &p.PublicHost, &p.SubBaseURL,
			&p.InsecureTLS, &p.IsActive, &p.SyncIntervalSec, &p.LastSyncAt, &p.LastStatus, &p.Description, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &p)
	}
	return out, nil
}

// --- Bot Settings & Dashboard Stats ---
func (s *PostgresStore) GetBotSettings(ctx context.Context) (*models.BotSettings, error) {
	var cfg models.BotSettings
	var idsRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT enabled, bot_token, api_base_url, proxy_url, admin_chat_ids, welcome_message,
		       support_contact, payment_card_info, username_prefix, username_mode, username_length,
		       password_mode, password_length, bot_username, last_status, updated_at
		FROM bot_settings WHERE id = 1`).
		Scan(&cfg.Enabled, &cfg.BotToken, &cfg.APIBaseURL, &cfg.ProxyURL, &idsRaw, &cfg.WelcomeMessage,
			&cfg.SupportContact, &cfg.PaymentCardInfo, &cfg.UsernamePrefix, &cfg.UsernameMode, &cfg.UsernameLength,
			&cfg.PasswordMode, &cfg.PasswordLength, &cfg.BotUsername, &cfg.LastStatus, &cfg.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return &models.BotSettings{
			APIBaseURL:     "https://api.telegram.org",
			WelcomeMessage: "به ربات مدیریت و فروش سرویس IBS-Next خوش آمدید.",
			UsernamePrefix: "vpn",
			UsernameMode:   "random_digits",
			UsernameLength: 6,
			PasswordMode:   "random_digits",
			PasswordLength: 6,
			LastStatus:     "stopped",
		}, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(idsRaw, &cfg.AdminChatIDs)
	return &cfg, nil
}

func (s *PostgresStore) UpdateBotRuntimeStatus(ctx context.Context, botUsername, status string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE bot_settings
		SET bot_username = COALESCE(NULLIF($1,''), bot_username),
		    last_status  = $2,
		    updated_at   = NOW()
		WHERE id = 1`, botUsername, status)
	return err
}

func (s *PostgresStore) GetDashboardStats(ctx context.Context) (*models.DashboardStats, error) {
	st := &models.DashboardStats{}
	_ = s.pool.QueryRow(ctx, `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE status='active'),
		       COUNT(*) FILTER (WHERE status='expired'),
		       COUNT(*) FILTER (WHERE status IN ('locked','disabled'))
		FROM users`).
		Scan(&st.TotalUsers, &st.ActiveUsers, &st.ExpiredUsers, &st.LockedUsers)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*), COALESCE(SUM(input_octets),0), COALESCE(SUM(output_octets),0) FROM active_sessions`).
		Scan(&st.OnlineSessions, &st.LiveUploadBytes, &st.LiveDownloadBytes)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE is_active) FROM ras_devices`).
		Scan(&st.TotalRAS, &st.ActiveRAS)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM user_groups`).Scan(&st.TotalGroups)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM admins`).Scan(&st.TotalAdmins)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM xui_panels WHERE is_active`).Scan(&st.TotalXUIPanels)
	_ = s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FILTER (WHERE result='ACCEPT'), COUNT(*) FILTER (WHERE result='REJECT')
		FROM auth_logs WHERE created_at >= $1`, time.Now().Add(-24*time.Hour)).
		Scan(&st.RecentAuthAccepts, &st.RecentAuthRejects)
	return st, nil
}

// --- Scanners ---
type scanner interface {
	Scan(dest ...any) error
}

func scanGroup(sc scanner) (*models.UserGroup, error) {
	var g models.UserGroup
	var rulesRaw, rasRaw, protoRaw, attrRaw []byte
	if err := sc.Scan(&g.ID, &g.LegacyIBSngID, &g.Name, &g.ChargePlanID, &g.IPPoolID, &g.OwnerAdminID,
		&g.DurationValue, &g.DurationUnit, &g.ExpireMode, &g.TrafficMode,
		&g.MonthlyTrafficBytes, &g.TotalTrafficBytes, &g.TimeLimitSeconds,
		&g.DownloadKbps, &g.UploadKbps, &g.BurstDownloadKbps, &g.BurstUploadKbps,
		&g.SimultaneousUse, &g.Price, &g.InterimIntervalSec, &rulesRaw,
		&rasRaw, &protoRaw, &g.XUIPanelID, &g.XUIInboundID, &attrRaw, &g.Description, &g.CreatedAt, &g.UpdatedAt); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(rulesRaw, &g.Rules)
	_ = json.Unmarshal(rasRaw, &g.AllowedRASIDs)
	_ = json.Unmarshal(protoRaw, &g.AllowedProtocols)
	_ = json.Unmarshal(attrRaw, &g.Attributes)
	return &g, nil
}

func scanUser(sc scanner) (*models.User, error) {
	var u models.User
	var rasRaw, protoRaw, attrRaw []byte
	if err := sc.Scan(&u.ID, &u.LegacyIBSngID, &u.Username, &u.PasswordPlain, &u.FullName, &u.Email, &u.Phone, &u.GroupID, &u.ChargePlanID, &u.OwnerAdminID,
		&u.Status, &u.LockReason, &u.CreditBalance, &u.TrafficMode, &u.TrafficLimitBytes, &u.TrafficUsedBytes,
		&u.MonthlyTrafficLimitBytes, &u.MonthlyTrafficUsedBytes, &u.MonthlyResetAt,
		&u.TimeLimitSeconds, &u.TimeUsedSeconds, &u.RelExpValue, &u.RelExpUnit,
		&u.FirstLoginAt, &u.ExpiresAt, &u.SimultaneousUse, &u.DownloadKbps, &u.UploadKbps, &u.StaticIP,
		&u.IPPoolID, &u.MACBinding, &rasRaw, &protoRaw,
		&u.XUIPanelID, &u.XUIInboundID, &u.XUIClientUUID, &u.XUISubID, &u.XUIEmail, &u.XUIShareLink, &u.XUISubURL, &u.XUILastSyncedBytes,
		&attrRaw, &u.Comment, &u.CreatedAt, &u.UpdatedAt); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(rasRaw, &u.AllowedRASIDs)
	_ = json.Unmarshal(protoRaw, &u.AllowedProtocols)
	_ = json.Unmarshal(attrRaw, &u.CustomAttributes)
	return &u, nil
}

func scanSession(sc scanner) (*models.ActiveSession, error) {
	var sess models.ActiveSession
	if err := sc.Scan(&sess.ID, &sess.AcctSessionID, &sess.AcctUniqueID, &sess.UserID, &sess.Username, &sess.RASID,
		&sess.RASName, &sess.NASIPAddress, &sess.NASPortID, &sess.FramedIPAddress, &sess.CallingStationID,
		&sess.CalledStationID, &sess.Protocol, &sess.StartedAt, &sess.LastUpdateAt, &sess.SessionTimeSec,
		&sess.InputOctets, &sess.OutputOctets, &sess.CurrentRateLimit); err != nil {
		return nil, err
	}
	return &sess, nil
}
