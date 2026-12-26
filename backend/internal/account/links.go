package account

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"firebase.google.com/go/v4/auth"
)

var ErrEmailTaken = errors.New("another firebase user has this email")

func (f *Firebase) VerificationCode(ctx context.Context, email string) (string, error) {
	return emailCode(f.client.EmailVerificationLink(ctx, email))
}

func (f *Firebase) PasswordResetCode(ctx context.Context, email string) (string, error) {
	link, err := f.client.PasswordResetLink(ctx, email)
	if err == nil && link == "" {
		return "", ErrNoUser
	}
	return emailCode(link, err)
}

func (f *Firebase) EmailChangeCode(ctx context.Context, email, newEmail string) (string, error) {
	return emailCode(f.client.VerifyAndChangeEmailLink(ctx, email, newEmail))
}

func emailCode(link string, err error) (string, error) {
	switch {
	case auth.IsEmailNotFound(err), auth.IsUserNotFound(err):
		return "", ErrNoUser
	case auth.IsEmailAlreadyExists(err):
		return "", ErrEmailTaken
	case err != nil:
		return "", fmt.Errorf("make a firebase email link: %w", err)
	}
	return codeIn(link)
}

func codeIn(link string) (string, error) {
	u, err := url.Parse(link)
	if err != nil {
		return "", errors.New("firebase's email link can't be read")
	}
	code := u.Query().Get("oobCode")
	if code == "" {
		return "", errors.New("firebase's email link has no code")
	}
	return code, nil
}
