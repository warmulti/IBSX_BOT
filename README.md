# 🤖 IBSX_BOT — ربات تلگرام مستقل برای سیستم اکانتینگ IBS-Next

ربات تلگرام مستقل، سبک و پرسرعت (نوشته‌شده به زبان Go) که می‌توانید آن را روی **یک سرور جداگانه (مثلاً سرور خارج از کشور با دسترسی مستقیم به API تلگرام)** اجرا کنید و به **دیتابیس مرکزی PostgreSQL سرور IBS-Next** و **پنل‌های سنایی 3X-UI** متصل نمایید.

---

## ✨ امکانات کلیدی

- **اتصال مستقیم به دیتابیس مشترک PostgreSQL سرور IBS-Next** (بدون نیاز به دیتابیس دوم یا سینک دستی).
- **هماهنگی زنده با پنل وب IBS-Next:** تغییرات متن خوش‌آمدگویی، شماره کارت، آیدی پشتیبانی، لیست ادمین‌ها و الگوی ساخت نام کاربری در پنل وب (`SETTING → 🤖 ربات تلگرام`) هر ۳۰ ثانیه به‌صورت خودکار در ربات اعمال می‌شود (و با `.env` نیز قابل override است).
- **۳ سطح دسترسی مجزا:**
  1. **👑 ادمین کل:** آمار لحظه‌ای، کاربران آنلاین، ساخت سریع تکی و تعدادی (`1 / 5 / 10`) با الگوی Account Creator + ساخت همزمان در 3X-UI، جستجوی کاربر، تمدید ۱ ماهه، ریست حجم ماهانه، قفل/بازکردن، قطع اتصال (Kick) و مدیریت/شارژ اعتبار نمایندگان.
  2. **💼 پنل نمایندگان (Reseller):** ورود امن با `/login username password`، کیف پول و تاریخچه تراکنش، ساخت اکانت با کسر خودکار اعتبار و اعمال درصد تخفیف، محدود به گروه‌های مجاز و کاربران خود نماینده.
  3. **👤 پنل مشترکین (Customer):** استعلام وضعیت سرویس (`/status user pass`)، نمایش حجم ماهانه/کل و تاریخ انقضا، دریافت مجدد لینک اتصال (`vless://` / `vmess://` / `trojan://`) و سابسکریپشن 3X-UI، و مشاهده تعرفه‌ها.
- **اتصال مستقیم به پنل‌های سنایی 3X-UI** برای ساخت، ریست حجم و فعال/غیرفعال کردن کلاینت‌ها.
- **قطع نشست زنده (RADIUS / MikroTik CoA Kick)** از طریق API سرور اصلی IBS-Next (`IBS_API_URL`) با fallback خودکار روی دیتابیس.

---

## 🚀 نصب سریع روی سرور جداگانه (Ubuntu 22.04 / 24.04)

روی سرور جدید (سرور ربات) دستور زیر را اجرا کنید:

```bash
curl -fsSL https://raw.githubusercontent.com/warmulti/IBSX_BOT/main/scripts/install-ubuntu.sh | sudo bash
```

یا به‌صورت دستی با Docker Compose:

```bash
git clone https://github.com/warmulti/IBSX_BOT.git /opt/ibsx-bot
cd /opt/ibsx-bot
cp .env.example .env
nano .env   # اطلاعات DATABASE_URL و BOT_TOKEN و ADMIN_CHAT_IDS را وارد کنید
docker compose up -d --build
docker logs -f ibsx-bot
```

---

## 🔐 اتصال امن به دیتابیس PostgreSQL سرور اصلی IBS-Next

به‌صورت پیش‌فرض در `IBS-Next`، پورت `5432` دیتابیس PostgreSQL برای امنیت بیشتر فقط روی `127.0.0.1` بسته شده است. برای اتصال سرور ربات به دیتابیس سرور اصلی دو روش امن دارید:

### روش ۱ (توصیه‌شده): باز کردن پورت 5432 **فقط برای IP سرور ربات** با فایروال UFW

روی **سرور اصلی IBS-Next** اجرا کنید:

1. در فایل `/opt/ibs-next/deploy/docker-compose.yml` خط پورت `postgres` را از `"127.0.0.1:${POSTGRES_PORT:-5432}:5432"` به `"0.0.0.0:${POSTGRES_PORT:-5432}:5432"` تغییر دهید و کانتینر را آپدیت کنید:
   ```bash
   cd /opt/ibs-next/deploy && sudo docker compose --env-file .env up -d postgres
   ```
2. با UFW اجازه اتصال به پورت `5432` را **فقط و فقط به IP سرور ربات** بدهید:
   ```bash
   sudo ufw allow from <BOT_SERVER_IP> to any port 5432 proto tcp
   sudo ufw deny 5432/tcp
   ```
3. پسورد دیتابیس را از `/opt/ibs-next/deploy/.env` برداشته و در `.env` سرور ربات قرار دهید:
   ```env
   DATABASE_URL=postgres://ibsnext:<POSTGRES_PASSWORD>@<IBS_MAIN_IP>:5432/ibsnext?sslmode=disable
   ```

### روش ۲ (حداکثر امنیت بدون باز کردن پورت 5432): تونل SSH

روی **سرور ربات** یک تونل SSH پایدار (مثلاً با `autossh`) بزنید:

```bash
autossh -M 0 -f -N -o "ServerAliveInterval=30" -o "ServerAliveCountMax=3" \
  -L 127.0.0.1:5432:127.0.0.1:5432 user@<IBS_MAIN_IP>
```

سپس در `docker-compose.yml` خط `network_mode: host` را از حالت کامنت خارج کنید و در `.env` بنویسید:

```env
DATABASE_URL=postgres://ibsnext:<POSTGRES_PASSWORD>@127.0.0.1:5432/ibsnext?sslmode=disable
```

---

## 🛠 مانیتورینگ و سلامت سرویس

```bash
curl -s http://127.0.0.1:8090/health
```

خروجی نمونه:
```json
{"bot_username":"my_ibs_bot","db_ok":true,"last_error":"","running":true,"service":"ibsx-bot"}
```
