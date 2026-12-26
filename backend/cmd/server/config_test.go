package main

import (
	"log/slog"
	"maps"
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/mail"
)

const serviceAccount = `{"type":"service_account","project_id":"combatkeys"}`

var accountEnv = map[string]string{
	"FIREBASE_PROJECT_ID":         "demo-combatkeys",
	"FIREBASE_AUTH_EMULATOR_HOST": "127.0.0.1:9099",
	"TURNSTILE_SECRET":            "1x0000000000000000000000000000000AA",
}

func envFrom(vars ...map[string]string) func(string) string {
	merged := map[string]string{}
	for _, v := range vars {
		maps.Copy(merged, v)
	}
	return func(key string) string { return merged[key] }
}

func TestLoadConfig(t *testing.T) {
	t.Parallel()

	cfg, err := loadConfig(envFrom(accountEnv, map[string]string{"DATABASE_URL": "postgres://db"}))
	want := config{
		databaseURL:     "postgres://db",
		addr:            ":8080",
		webOrigin:       "http://localhost:3000",
		logLevel:        slog.LevelInfo,
		firebase:        account.Settings{ProjectID: "demo-combatkeys", EmulatorHost: "127.0.0.1:9099"},
		turnstileSecret: "1x0000000000000000000000000000000AA",
	}
	if err != nil || cfg != want {
		t.Errorf("defaults: got %+v, %v; want %+v", cfg, err, want)
	}

	cfg, err = loadConfig(envFrom(map[string]string{
		"DATABASE_URL":             "postgres://db",
		"ADDR":                     "localhost:9000",
		"WEB_ORIGIN":               "https://combatkeys.com",
		"COOKIE_DOMAIN":            "combatkeys.com",
		"LOG_LEVEL":                "debug",
		"FIREBASE_PROJECT_ID":      "combatkeys",
		"FIREBASE_SERVICE_ACCOUNT": serviceAccount,
		"TURNSTILE_SECRET":         "real-secret",
		"SMTP_ADDRESS":             "smtp.example.com:587",
		"SMTP_USERNAME":            "support@example.com",
		"SMTP_PASSWORD":            "app-password",
		"SENTRY_DSN":               "https://public@o1.ingest.sentry.io/2",
		"FLY_IMAGE_REF":            "registry.fly.io/combatkeys:deployment-1",
	}))
	want = config{
		databaseURL:     "postgres://db",
		addr:            "localhost:9000",
		webOrigin:       "https://combatkeys.com",
		cookieDomain:    "combatkeys.com",
		logLevel:        slog.LevelDebug,
		firebase:        account.Settings{ProjectID: "combatkeys", ServiceAccount: serviceAccount},
		turnstileSecret: "real-secret",
		mail:            mail.Settings{Address: "smtp.example.com:587", Username: "support@example.com", Password: "app-password"},
		sentryDSN:       "https://public@o1.ingest.sentry.io/2",
		release:         "registry.fly.io/combatkeys:deployment-1",
	}
	if err != nil || cfg != want {
		t.Errorf("all set: got %+v, %v; want %+v", cfg, err, want)
	}

	if _, err := loadConfig(envFrom(accountEnv)); err == nil {
		t.Error("no DATABASE_URL: want an error")
	}
	if _, err := loadConfig(envFrom(accountEnv, map[string]string{"DATABASE_URL": "postgres://db", "LOG_LEVEL": "loud"})); err == nil {
		t.Error("LOG_LEVEL=loud: want an error")
	}
	if _, err := loadConfig(envFrom(accountEnv, map[string]string{"DATABASE_URL": "postgres://db", "SENTRY_DSN": "sentry"})); err == nil || !strings.Contains(err.Error(), "SENTRY_DSN") {
		t.Errorf("SENTRY_DSN=sentry: got %v, want an error that names SENTRY_DSN", err)
	}
}

func TestLoadConfigRefusesUnsafeAccountSettings(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		change  map[string]string
		mention string
	}{
		"no project":                       {map[string]string{"FIREBASE_PROJECT_ID": ""}, "FIREBASE_PROJECT_ID is not set"},
		"a password with no mail server":   {map[string]string{"SMTP_PASSWORD": "app-password"}, "SMTP_ADDRESS"},
		"no bot check secret":              {map[string]string{"TURNSTILE_SECRET": ""}, "TURNSTILE_SECRET is not set"},
		"no emulator and no key":           {map[string]string{"FIREBASE_AUTH_EMULATOR_HOST": ""}, "FIREBASE_SERVICE_ACCOUNT is not set"},
		"the emulator and a key":           {map[string]string{"FIREBASE_SERVICE_ACCOUNT": serviceAccount}, "can't both be set"},
		"the emulator with a real project": {map[string]string{"FIREBASE_PROJECT_ID": "combatkeys"}, "must start with demo-"},
	}
	for name, test := range tests {
		_, err := loadConfig(envFrom(accountEnv, map[string]string{"DATABASE_URL": "postgres://db"}, test.change))
		if err == nil || !strings.Contains(err.Error(), test.mention) {
			t.Errorf("%s: loadConfig = %v, want an error saying %q", name, err, test.mention)
		}
	}
}

func TestLoadConfigForTheFrontDoor(t *testing.T) {
	t.Parallel()
	const site, firebase = "https://combatkeys.vercel.app", "https://combatkeys.firebaseapp.com"
	load := func(site, firebase string) (config, error) {
		return loadConfig(envFrom(accountEnv, map[string]string{
			"DATABASE_URL": "postgres://db", "SITE_URL": site, "FIREBASE_AUTH_ORIGIN": firebase,
		}))
	}

	cfg, err := load(site, firebase)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.siteURL.String() != site || cfg.firebaseAuthOrigin.String() != firebase {
		t.Errorf("got %v and %v, want %s and %s", cfg.siteURL, cfg.firebaseAuthOrigin, site, firebase)
	}

	for name, test := range map[string]struct{ site, firebase, mention string }{
		"another kind of address": {"ftp://combatkeys.vercel.app", firebase, "SITE_URL"},
		"a name without https":    {"combatkeys.vercel.app", firebase, "SITE_URL"},
		"no name":                 {"https://", firebase, "SITE_URL"},
		"not an address":          {"https://combat keys", firebase, "SITE_URL"},
		"no Firebase":             {site, "", "FIREBASE_AUTH_ORIGIN"},
		"Firebase without https":  {site, "combatkeys.firebaseapp.com", "FIREBASE_AUTH_ORIGIN"},
	} {
		if _, err := load(test.site, test.firebase); err == nil || !strings.Contains(err.Error(), test.mention) {
			t.Errorf("%s: loadConfig = %v, want an error that names %s", name, err, test.mention)
		}
	}
}

func TestLoadConfigForLimits(t *testing.T) {
	t.Parallel()
	key := strings.Repeat("k", 32)
	load := func(header, key string) (config, error) {
		return loadConfig(envFrom(accountEnv, map[string]string{
			"DATABASE_URL": "postgres://db", "CLIENT_IP_HEADER": header, "VISITOR_KEY": key,
		}))
	}
	cfg, err := load("Fly-Client-IP", key)
	if err != nil || cfg.clientIPHeader != "Fly-Client-IP" || cfg.visitorKey != key {
		t.Errorf("got %q, %q, %v; want both settings", cfg.clientIPHeader, cfg.visitorKey, err)
	}
	for name, short := range map[string]string{"no key": "", "a short key": "only-31-characters-long-secret."} {
		_, err := load("Fly-Client-IP", short)
		if err == nil || !strings.Contains(err.Error(), "VISITOR_KEY") {
			t.Errorf("%s: loadConfig = %v, want an error that names VISITOR_KEY", name, err)
		}
		if err != nil && short != "" && strings.Contains(err.Error(), short) {
			t.Errorf("%s: the error shows the key: %v", name, err)
		}
	}
}
