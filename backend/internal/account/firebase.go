package account

import (
	"context"
	"errors"
	"fmt"
	"time"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

type Identity struct {
	UID        string
	Email      string
	Provider   string
	SignedInAt time.Time
}

var (
	ErrInvalidToken = errors.New("the sign-in token is invalid, expired or revoked")
	ErrDisabled     = errors.New("this sign-in has been disabled")
	ErrNoUser       = errors.New("firebase has no such user")
)

type Firebase struct {
	client *auth.Client
}

func NewFirebase(ctx context.Context, s Settings) (*Firebase, error) {
	var opts []option.ClientOption
	if s.ServiceAccount != "" {
		opts = append(opts, option.WithAuthCredentialsJSON(option.ServiceAccount, []byte(s.ServiceAccount)))
	}
	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: s.ProjectID}, opts...)
	if err != nil {
		return nil, fmt.Errorf("start firebase: %w", err)
	}
	client, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("start firebase auth: %w", err)
	}
	return &Firebase{client: client}, nil
}

func (f *Firebase) Verify(ctx context.Context, idToken string) (Identity, error) {
	token, err := f.client.VerifyIDTokenAndCheckRevoked(ctx, idToken)
	switch {
	case auth.IsUserDisabled(err):
		return Identity{}, ErrDisabled
	case auth.IsIDTokenInvalid(err), auth.IsUserNotFound(err):
		return Identity{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	case err != nil:
		return Identity{}, fmt.Errorf("verify a sign-in token: %w", err)
	}
	email, _ := token.Claims["email"].(string)
	return Identity{
		UID:        token.UID,
		Email:      email,
		Provider:   token.Firebase.SignInProvider,
		SignedInAt: time.Unix(token.AuthTime, 0),
	}, nil
}

func (f *Firebase) RevokeSessions(ctx context.Context, uid string) error {
	if err := f.client.RevokeRefreshTokens(ctx, uid); err != nil {
		return fmt.Errorf("revoke firebase sessions: %w", err)
	}
	return nil
}

func (f *Firebase) SetDisabled(ctx context.Context, uid string, disabled bool) error {
	_, err := f.client.UpdateUser(ctx, uid, (&auth.UserToUpdate{}).Disabled(disabled))
	switch {
	case auth.IsUserNotFound(err):
		return ErrNoUser
	case err != nil:
		return fmt.Errorf("set a firebase user's disabled flag: %w", err)
	}
	return nil
}

func (f *Firebase) DeleteUser(ctx context.Context, uid string) error {
	if err := f.client.DeleteUser(ctx, uid); err != nil && !auth.IsUserNotFound(err) {
		return fmt.Errorf("delete firebase user: %w", err)
	}
	return nil
}
