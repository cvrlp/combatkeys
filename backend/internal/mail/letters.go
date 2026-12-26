package mail

import (
	"embed"
	"fmt"
	htmltemplate "html/template"
	"strings"
	texttemplate "text/template"
)

//go:embed letter.html letter.txt
var templates embed.FS

var (
	page  = htmltemplate.Must(htmltemplate.ParseFS(templates, "letter.html"))
	plain = texttemplate.Must(texttemplate.ParseFS(templates, "letter.txt"))
)

type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
}

type letter struct {
	Subject string
	Heading string
	Before  string
	Address string
	After   string
	Button  string
	Link    string
	Footer  string
}

func ConfirmEmail(address, link string) (Message, error) {
	return write(letter{
		Subject: "Confirm your email for CombatKeys",
		Heading: "confirm your email",
		Before:  "to confirm that",
		Address: address,
		After:   " is your address.",
		Button:  "Confirm email",
		Link:    link,
		Footer:  "Didn't make a CombatKeys account? You can ignore this email.",
	})
}

func ResetPassword(address, link string) (Message, error) {
	return write(letter{
		Subject: "Reset your CombatKeys password",
		Heading: "reset your password",
		Before:  "to choose a new password for",
		Address: address,
		After:   ".",
		Button:  "Choose a new password",
		Link:    link,
		Footer:  "Didn't ask for this? You can ignore this email. Your password stays the same.",
	})
}

func ChangeEmail(address, link string) (Message, error) {
	return write(letter{
		Subject: "Confirm your new email for CombatKeys",
		Heading: "confirm your new email",
		Before:  "to use",
		Address: address,
		After:   " for your CombatKeys account from now on.",
		Button:  "Confirm new email",
		Link:    link,
		Footer:  "Didn't ask for this? You can ignore this email. Nothing changes.",
	})
}

func write(l letter) (Message, error) {
	var html, text strings.Builder
	if err := page.Execute(&html, l); err != nil {
		return Message{}, fmt.Errorf("write the email's page: %w", err)
	}
	if err := plain.Execute(&text, l); err != nil {
		return Message{}, fmt.Errorf("write the email's text: %w", err)
	}
	return Message{To: l.Address, Subject: l.Subject, Text: text.String(), HTML: html.String()}, nil
}
