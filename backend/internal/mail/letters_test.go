package mail_test

import (
	"html"
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/mail"
)

func TestLetters(t *testing.T) {
	t.Parallel()
	const address = "o'neil&co@example.com"
	const link = "https://combatkeys.test/account/email?mode=verifyEmail&oobCode=abc-123"
	for name, test := range map[string]struct {
		letter  func(address, link string) (mail.Message, error)
		subject string
		says    []string
	}{
		"confirm an email": {mail.ConfirmEmail, "Confirm your email for CombatKeys", []string{
			"confirm your email",
			"Press the button to confirm that " + address + " is your address.",
			"Confirm email",
			"Didn't make a CombatKeys account? You can ignore this email.",
		}},
		"reset a password": {mail.ResetPassword, "Reset your CombatKeys password", []string{
			"reset your password",
			"Press the button to choose a new password for " + address + ".",
			"Choose a new password",
			"Didn't ask for this? You can ignore this email. Your password stays the same.",
		}},
		"change an email": {mail.ChangeEmail, "Confirm your new email for CombatKeys", []string{
			"confirm your new email",
			"Press the button to use " + address + " for your CombatKeys account from now on.",
			"Confirm new email",
			"Didn't ask for this? You can ignore this email. Nothing changes.",
		}},
	} {
		got, err := test.letter(address, link)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got.To != address || got.Subject != test.subject {
			t.Errorf("%s: to %q, subject %q; want %q, %q", name, got.To, got.Subject, address, test.subject)
		}
		page := html.UnescapeString(withoutTags(got.HTML))
		for _, words := range test.says {
			if !strings.Contains(page, words) {
				t.Errorf("%s: the page doesn't say %q:\n%s", name, words, page)
			}
		}
		if want := `href="` + html.EscapeString(link) + `"`; strings.Count(got.HTML, want) != 1 {
			t.Errorf("%s: the page needs its link once, as %s", name, want)
		}
		if strings.Contains(got.HTML, "&co@") {
			t.Errorf("%s: the address isn't escaped in the page", name)
		}
		plain := strings.ReplaceAll(strings.Join(append(test.says[1:2:2], test.says[3]), "\n"), "Press the button", "Open the link")
		for words := range strings.SplitSeq(plain+"\n"+link, "\n") {
			if !strings.Contains(got.Text, words) {
				t.Errorf("%s: the plain text doesn't say %q:\n%s", name, words, got.Text)
			}
		}
	}
}

func withoutTags(page string) string {
	var text strings.Builder
	inTag := false
	for _, r := range page {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			text.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(text.String()), " ")
}
