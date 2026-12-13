package bot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/warmulti/ibsx-bot/internal/config"
	"github.com/warmulti/ibsx-bot/internal/kicker"
	"github.com/warmulti/ibsx-bot/internal/models"
	"github.com/warmulti/ibsx-bot/internal/store"
	"github.com/warmulti/ibsx-bot/internal/xui"
	"golang.org/x/crypto/bcrypt"
)

func TestStandaloneBotFlows(t *testing.T) {
	ctx := context.Background()
	st := store.NewMemoryStore()

	// Seed admin, reseller, group, and sample user
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.MinCost)
	st.Admins["adm-1"] = &models.Admin{
		ID:           "adm-1",
		Username:     "admin",
		PasswordHash: string(adminHash),
		Role:         "superadmin",
		IsActive:     true,
	}
	resHash, _ := bcrypt.GenerateFromPassword([]byte("res123"), bcrypt.MinCost)
	st.Admins["res-1"] = &models.Admin{
		ID:              "res-1",
		Username:        "reseller1",
		PasswordHash:    string(resHash),
		Role:            "reseller",
		DepositBalance:  500000,
		DiscountPercent: 20,
		IsActive:        true,
	}
	st.Groups["grp-1"] = &models.UserGroup{
		ID:                  "grp-1",
		Name:                "1Month-50GB",
		DurationValue:       1,
		DurationUnit:        "months",
		TrafficMode:         "monthly",
		MonthlyTrafficBytes: 50 * 1024 * 1024 * 1024,
		Price:               100000,
	}
	gid := "grp-1"
	st.Users["usr-1"] = &models.User{
		ID:            "usr-1",
		Username:      "ali_vpn",
		PasswordPlain: "pass999",
		GroupID:       &gid,
		Status:        "active",
		XUIShareLink:  "vless://uuid-1@example.com:443?security=reality#demo",
	}

	var mu sync.Mutex
	var sent []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getMe") {
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": map[string]any{"username": "ibsx_test_bot"}})
			return
		}
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if txt, ok := payload["text"].(string); ok {
			mu.Lock()
			sent = append(sent, txt)
			mu.Unlock()
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": map[string]any{"message_id": 1}})
	}))
	defer ts.Close()

	env := config.Config{
		BotToken:     "TEST_TOKEN",
		AdminChatIDs: []int64{1001},
		TGAPIBaseURL: ts.URL,
	}
	cfg := env.EffectiveBotSettings(st.BotCfg)
	mgr := NewManager(env, st, xui.NewManager(st), kicker.NewRemoteKicker(st, "", "", ""))

	// 1. TestConfig via mock Telegram API
	me, err := mgr.TestConfig(ctx, cfg)
	if err != nil || me != "ibsx_test_bot" {
		t.Fatalf("TestConfig failed: me=%q err=%v", me, err)
	}

	// 2. Admin /start & stats
	mgr.HandleUpdate(ctx, ts.Client(), cfg, tgUpdate{Message: &tgMessage{Chat: tgChat{ID: 1001}, Text: "/start"}})
	mgr.HandleUpdate(ctx, ts.Client(), cfg, tgUpdate{CallbackQuery: &tgCallbackQuery{ID: "cb1", Message: &tgMessage{Chat: tgChat{ID: 1001}}, Data: "stats"}})

	// 3. Reseller /login & create 1 account (100,000 * 0.8 = 80,000 deducted -> 420,000 remaining)
	mgr.HandleUpdate(ctx, ts.Client(), cfg, tgUpdate{Message: &tgMessage{Chat: tgChat{ID: 2002}, Text: "/login reseller1 res123"}})
	mgr.HandleUpdate(ctx, ts.Client(), cfg, tgUpdate{CallbackQuery: &tgCallbackQuery{ID: "cb2", Message: &tgMessage{Chat: tgChat{ID: 2002}}, Data: "mk:grp-1:1"}})

	resAfter, _ := st.GetAdmin(ctx, "res-1")
	if resAfter.DepositBalance != 420000 {
		t.Fatalf("expected reseller balance 420000 after 20%% discount, got %.0f", resAfter.DepositBalance)
	}
	if resAfter.TelegramChatID == nil || *resAfter.TelegramChatID != 2002 {
		t.Fatalf("expected reseller telegram_chat_id=2002")
	}

	// 4. Customer /status check returns 3X-UI link
	mgr.HandleUpdate(ctx, ts.Client(), cfg, tgUpdate{Message: &tgMessage{Chat: tgChat{ID: 3003}, Text: "/status ali_vpn pass999"}})

	mu.Lock()
	joined := strings.Join(sent, "\n---\n")
	mu.Unlock()
	if !strings.Contains(joined, "vless://uuid-1@example.com:443") {
		t.Fatalf("expected customer status reply to include 3X-UI share link, got:\n%s", joined)
	}
}
