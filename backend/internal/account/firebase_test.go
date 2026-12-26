package account

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func newEmulatorFirebase(t *testing.T) *Firebase {
	t.Helper()
	if os.Getenv("FIREBASE_AUTH_EMULATOR_HOST") == "" {
		t.Skip("needs the Firebase Auth Emulator: task test:auth")
	}
	f, err := NewFirebase(t.Context(), Settings{ProjectID: "demo-combatkeys"})
	if err != nil {
		t.Fatalf("NewFirebase: %v", err)
	}
	return f
}

type emulatorUser struct {
	uid     string
	email   string
	idToken string
}

func signUp(t *testing.T) emulatorUser {
	t.Helper()
	email := "typist-" + strings.ToLower(rand.Text()[:10]) + "@example.com"
	body, err := json.Marshal(map[string]any{
		"email":             email,
		"password":          "Typist-123",
		"returnSecureToken": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	url := "http://" + os.Getenv("FIREBASE_AUTH_EMULATOR_HOST") + "/identitytoolkit.googleapis.com/v1/accounts:signUp?key=demo-key"
	res, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("sign up in the emulator: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	var got struct {
		IDToken string `json:"idToken"`
		LocalID string `json:"localId"`
	}
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil || res.StatusCode != http.StatusOK || got.IDToken == "" {
		t.Fatalf("sign up in the emulator: status %d, %v", res.StatusCode, err)
	}
	return emulatorUser{uid: got.LocalID, email: email, idToken: got.IDToken}
}

func TestVerify(t *testing.T) {
	t.Parallel()
	f := newEmulatorFirebase(t)
	user := signUp(t)

	got, err := f.Verify(t.Context(), user.idToken)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if got.UID != user.uid || got.Provider != "password" || got.Email != user.email {
		t.Errorf("Verify = %+v, want UID %s with provider password and email %s", got, user.uid, user.email)
	}
	if age := time.Since(got.SignedInAt); age < -5*time.Second || age > time.Minute {
		t.Errorf("signed in at %v, want within the last minute", got.SignedInAt)
	}
}

func TestVerifyRefusesBadTokens(t *testing.T) {
	t.Parallel()
	f := newEmulatorFirebase(t)
	token := signUp(t).idToken
	if !strings.HasPrefix(token, "e") {
		t.Fatalf("the token %.10s... doesn't start like a JWT", token)
	}

	for name, bad := range map[string]string{"changed": "f" + token[1:], "empty": "", "not a token": "not-a-token"} {
		if _, err := f.Verify(t.Context(), bad); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: Verify = %v, want ErrInvalidToken", name, err)
		}
	}
}

func TestRevokedSessionsAreRefused(t *testing.T) {
	t.Parallel()
	f := newEmulatorFirebase(t)
	user := signUp(t)
	time.Sleep(1100 * time.Millisecond)

	if err := f.RevokeSessions(t.Context(), user.uid); err != nil {
		t.Fatalf("RevokeSessions: %v", err)
	}
	if _, err := f.Verify(t.Context(), user.idToken); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("Verify after revoking = %v, want ErrInvalidToken", err)
	}
}

func TestSetDisabled(t *testing.T) {
	t.Parallel()
	f := newEmulatorFirebase(t)
	user := signUp(t)

	if err := f.SetDisabled(t.Context(), user.uid, true); err != nil {
		t.Fatalf("SetDisabled true: %v", err)
	}
	if _, err := f.Verify(t.Context(), user.idToken); !errors.Is(err, ErrDisabled) {
		t.Errorf("Verify a disabled user = %v, want ErrDisabled", err)
	}

	if err := f.SetDisabled(t.Context(), user.uid, false); err != nil {
		t.Fatalf("SetDisabled false: %v", err)
	}
	if got, err := f.Verify(t.Context(), user.idToken); err != nil || got.UID != user.uid {
		t.Errorf("Verify after enabling again = %+v, %v; want the user", got, err)
	}

	if err := f.SetDisabled(t.Context(), "nobody", true); !errors.Is(err, ErrNoUser) {
		t.Errorf("SetDisabled for a user that doesn't exist = %v, want ErrNoUser", err)
	}
}

func TestDeleteUser(t *testing.T) {
	t.Parallel()
	f := newEmulatorFirebase(t)
	user := signUp(t)

	for range 2 {
		if err := f.DeleteUser(t.Context(), user.uid); err != nil {
			t.Fatalf("DeleteUser: %v", err)
		}
	}
	if _, err := f.Verify(t.Context(), user.idToken); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("Verify a deleted user = %v, want ErrInvalidToken", err)
	}
}

func TestNewFirebaseWithAServiceAccount(t *testing.T) {
	t.Setenv("FIREBASE_AUTH_EMULATOR_HOST", "")
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	serviceAccount, err := json.Marshal(map[string]string{
		"type":           "service_account",
		"project_id":     "combatkeys-test",
		"private_key_id": "test-key",
		"private_key":    string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		"client_email":   "server@combatkeys-test.iam.gserviceaccount.com",
		"client_id":      "1",
		"token_uri":      "https://oauth2.googleapis.com/token",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := NewFirebase(t.Context(), Settings{ProjectID: "combatkeys-test", ServiceAccount: string(serviceAccount)}); err != nil {
		t.Errorf("NewFirebase with a service account: %v", err)
	}
	if _, err := NewFirebase(t.Context(), Settings{ProjectID: "combatkeys-test", ServiceAccount: "not json"}); err == nil {
		t.Error("NewFirebase with a broken key: want an error")
	}
}

func TestVerifyReportsAnOutage(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FIREBASE_AUTH_EMULATOR_HOST", closed)
	f, err := NewFirebase(t.Context(), Settings{ProjectID: "demo-combatkeys"})
	if err != nil {
		t.Fatalf("NewFirebase: %v", err)
	}
	now := time.Now().Unix()
	token := unsignedToken(t, map[string]any{
		"iss": "https://securetoken.google.com/demo-combatkeys", "aud": "demo-combatkeys",
		"sub": "ann", "iat": now, "exp": now + 3600, "auth_time": now,
	})

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if _, err := f.Verify(ctx, token); err == nil || errors.Is(err, ErrInvalidToken) || errors.Is(err, ErrDisabled) {
		t.Errorf("Verify while Firebase can't be reached = %v, want an error that blames neither the token nor the user", err)
	}
}

func unsignedToken(t *testing.T, claims map[string]any) string {
	t.Helper()
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	return header + "." + base64.RawURLEncoding.EncodeToString(payload) + "."
}
