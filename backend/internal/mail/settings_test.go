package mail_test

import (
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/mail"
)

func TestLoadSettings(t *testing.T) {
	t.Parallel()
	complete := mail.Settings{Address: "smtp.example.com:587", Username: "support@example.com", Password: "app-password"}
	for name, test := range map[string]struct {
		env     map[string]string
		want    mail.Settings
		problem string
	}{
		"all set": {
			env:  map[string]string{"SMTP_ADDRESS": "smtp.example.com:587", "SMTP_USERNAME": "support@example.com", "SMTP_PASSWORD": "app-password"},
			want: complete,
		},
		"nothing set": {},
		"no password turns emails off": {
			env: map[string]string{"SMTP_ADDRESS": "smtp.example.com:587", "SMTP_USERNAME": "support@example.com"},
		},
		"no address": {
			env:     map[string]string{"SMTP_USERNAME": "support@example.com", "SMTP_PASSWORD": "app-password"},
			problem: "SMTP_ADDRESS",
		},
		"no port": {
			env:     map[string]string{"SMTP_ADDRESS": "smtp.example.com", "SMTP_USERNAME": "support@example.com", "SMTP_PASSWORD": "app-password"},
			problem: "SMTP_ADDRESS",
		},
		"a username that isn't an address": {
			env:     map[string]string{"SMTP_ADDRESS": "smtp.example.com:587", "SMTP_USERNAME": "support", "SMTP_PASSWORD": "app-password"},
			problem: "SMTP_USERNAME",
		},
	} {
		got, err := mail.LoadSettings(func(key string) string { return test.env[key] })
		if test.problem != "" {
			if err == nil || !strings.Contains(err.Error(), test.problem) {
				t.Errorf("%s: LoadSettings = %v, want an error that names %s", name, err, test.problem)
			}
			if err != nil && strings.Contains(err.Error(), "app-password") {
				t.Errorf("%s: the error shows the password", name)
			}
			continue
		}
		if err != nil || got != test.want {
			t.Errorf("%s: LoadSettings = %+v, %v; want %+v", name, got, err, test.want)
		}
	}
}

func TestValidAddress(t *testing.T) {
	t.Parallel()
	for _, address := range []string{"ann@example.com", "ann.k+keys@mail.example.co", "o'neil@example.com"} {
		if !mail.ValidAddress(address) {
			t.Errorf("ValidAddress(%q) = false, want true", address)
		}
	}
	for _, address := range []string{
		"", "ann", "ann@", "@example.com", "ann@example", "Ann <ann@example.com>", "ann@example.com, bob@example.com",
		" ann@example.com", "ann@example.com\r\nBcc: bob@example.com", "änn@example.com", "ann@exämple.com",
		strings.Repeat("a", 250) + "@example.com",
	} {
		if mail.ValidAddress(address) {
			t.Errorf("ValidAddress(%q) = true, want false", address)
		}
	}
}
