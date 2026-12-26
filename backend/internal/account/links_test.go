package account

import (
	"errors"
	"testing"
)

func TestCodeInALink(t *testing.T) {
	t.Parallel()
	for link, want := range map[string]string{
		"https://combatkeys.firebaseapp.com/__/auth/action?mode=verifyEmail&oobCode=abc-123&apiKey=key&lang=en": "abc-123",
		"http://127.0.0.1:9099/emulator/action?mode=resetPassword&lang=en&oobCode=x_Y%2B9&apiKey=fake-api-key":  "x_Y+9",
	} {
		if got, err := codeIn(link); err != nil || got != want {
			t.Errorf("codeIn(%q) = %q, %v; want %q", link, got, err, want)
		}
	}
	for _, link := range []string{"https://combatkeys.firebaseapp.com/__/auth/action?mode=verifyEmail", "://"} {
		if got, err := codeIn(link); err == nil {
			t.Errorf("codeIn(%q) = %q, want an error", link, got)
		}
	}
}

func TestEmailCodes(t *testing.T) {
	t.Parallel()
	f := newEmulatorFirebase(t)
	user, other := signUp(t), signUp(t)

	verify, err := f.VerificationCode(t.Context(), user.email)
	if err != nil || verify == "" {
		t.Errorf("VerificationCode = %q, %v; want a code", verify, err)
	}
	reset, err := f.PasswordResetCode(t.Context(), user.email)
	if err != nil || reset == "" || reset == verify {
		t.Errorf("PasswordResetCode = %q, %v; want a code of its own", reset, err)
	}
	change, err := f.EmailChangeCode(t.Context(), user.email, "new-"+user.email)
	if err != nil || change == "" || change == reset {
		t.Errorf("EmailChangeCode = %q, %v; want a code of its own", change, err)
	}

	if _, err := f.PasswordResetCode(t.Context(), "nobody@example.com"); !errors.Is(err, ErrNoUser) {
		t.Errorf("PasswordResetCode for nobody = %v, want ErrNoUser", err)
	}
	if _, err := f.EmailChangeCode(t.Context(), user.email, other.email); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("EmailChangeCode to another account's email = %v, want ErrEmailTaken", err)
	}
}
