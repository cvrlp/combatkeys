package store_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

func newStore(t *testing.T) (*store.Store, *pgxpool.Pool) {
	t.Helper()
	pool := storetest.NewDB(t)
	return store.New(pool), pool
}

func createGuest(t *testing.T, s *store.Store, expiresAt time.Time) (store.Player, []byte) {
	t.Helper()
	_, hash := player.NewSessionToken()
	p, err := s.CreateGuest(t.Context(), "SwiftOtter42", hash, expiresAt)
	if err != nil {
		t.Fatalf("CreateGuest: %v", err)
	}
	return p, hash
}

func TestCreateGuestAndFindBySession(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	now := time.Now()

	created, hash := createGuest(t, s, now.Add(time.Hour))
	if created.Nickname != "SwiftOtter42" || created.Kind != "guest" || created.GhostConsent != nil {
		t.Fatalf("created %+v, want a guest named SwiftOtter42 with no ghost consent", created)
	}

	found, err := s.PlayerBySession(t.Context(), hash, now)
	if err != nil {
		t.Fatalf("PlayerBySession: %v", err)
	}
	if found.ID != created.ID {
		t.Errorf("found player %s, want %s", found.ID, created.ID)
	}
}

func TestCreateGuestIsAllOrNothing(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	expiresAt := time.Now().Add(time.Hour)

	_, hash := createGuest(t, s, expiresAt)
	if _, err := s.CreateGuest(t.Context(), "BraveFalcon07", hash, expiresAt); err == nil {
		t.Fatal("CreateGuest with a token hash already in use succeeded")
	}

	var players int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM players").Scan(&players); err != nil {
		t.Fatal(err)
	}
	if players != 1 {
		t.Errorf("%d players after the failed CreateGuest, want 1", players)
	}
}

func TestPlayerBySessionExpiredOrUnknown(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	expiresAt := time.Now().Add(time.Hour)
	_, hash := createGuest(t, s, expiresAt)

	if _, err := s.PlayerBySession(t.Context(), hash, expiresAt.Add(time.Second)); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("expired session: err = %v, want ErrNotFound", err)
	}
	if _, err := s.PlayerBySession(t.Context(), player.HashToken("unknown"), time.Now()); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("unknown session: err = %v, want ErrNotFound", err)
	}
}

func TestUpdatePlayer(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	p, _ := createGuest(t, s, time.Now().Add(time.Hour))

	got, err := s.UpdatePlayer(ctx, p.ID, store.PlayerUpdate{Nickname: new("Typist_1")})
	if err != nil {
		t.Fatal(err)
	}
	if got.Nickname != "Typist_1" || got.GhostConsent != nil || got.GhostConsentAt != nil {
		t.Errorf("after renaming: %+v, want nickname Typist_1 and no ghost consent", got)
	}

	got, err = s.UpdatePlayer(ctx, p.ID, store.PlayerUpdate{GhostConsent: new(true)})
	if err != nil {
		t.Fatal(err)
	}
	if got.GhostConsent == nil || !*got.GhostConsent || got.GhostConsentAt == nil || got.Nickname != "Typist_1" {
		t.Errorf("after consenting: %+v, want consent true with a time, nickname unchanged", got)
	}

	got, err = s.UpdatePlayer(ctx, p.ID, store.PlayerUpdate{GhostConsent: new(false)})
	if err != nil {
		t.Fatal(err)
	}
	if got.GhostConsent == nil || *got.GhostConsent {
		t.Errorf("after declining: GhostConsent = %v, want false", got.GhostConsent)
	}

	if _, err := s.UpdatePlayer(ctx, uuid.New(), store.PlayerUpdate{Nickname: new("Typist_2")}); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("unknown player: err = %v, want ErrNotFound", err)
	}
}

func TestDeletePlayerRemovesSessions(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	now := time.Now()
	p, hash := createGuest(t, s, now.Add(time.Hour))

	if err := s.DeletePlayer(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PlayerBySession(ctx, hash, now); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("session after delete: err = %v, want ErrNotFound", err)
	}
	if err := s.DeletePlayer(ctx, uuid.New()); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("unknown player: err = %v, want ErrNotFound", err)
	}
}
