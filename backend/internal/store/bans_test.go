package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func ban(t *testing.T, s *store.Store, name string, now time.Time) store.Player {
	t.Helper()
	p, err := s.BanAccount(t.Context(), name, now)
	if err != nil {
		t.Fatalf("BanAccount(%q): %v", name, err)
	}
	return p
}

func wantSession(t *testing.T, s *store.Store, name string, hash []byte, want error) {
	t.Helper()
	if _, err := s.PlayerBySession(t.Context(), hash, time.Now()); !errors.Is(err, want) {
		t.Errorf("%s: PlayerBySession = %v, want %v", name, err, want)
	}
}

func TestBanAccount(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	ann, bob := placedAccount(t, s, "Ann"), placedAccount(t, s, "Bob")
	saveTest(t, s, ann.ID, "time", 60, 100, 0.97)
	saveTest(t, s, bob.ID, "time", 60, 90, 0.97)
	laptop, phone := startSession(t, s, ann.ID, nil), startSession(t, s, ann.ID, nil)
	bobs := startSession(t, s, bob.ID, nil)

	if got := ban(t, s, "aNN", raceStart); got.ID != ann.ID || got.BannedAt == nil || !got.BannedAt.Equal(raceStart) {
		t.Errorf("BanAccount = %+v, want Ann banned at %v", got, raceStart)
	}
	wantSession(t, s, "Ann's laptop", laptop, store.ErrNotFound)
	wantSession(t, s, "Ann's phone", phone, store.ErrNotFound)
	wantSession(t, s, "Ann's session started during the ban", startSession(t, s, ann.ID, nil), store.ErrNotFound)
	wantSession(t, s, "Bob", bobs, nil)
	if _, err := s.Profile(ctx, "Ann"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Profile of a banned account = %v, want ErrNotFound", err)
	}
	wantLeaderboard(t, s, sixtySeconds, "#1 Bob 90")
	wantPlaces(t, s, ann)
	wantPlaces(t, s, bob, "time 60 #1")
	if taken, err := s.NameTaken(ctx, "ann"); err != nil || !taken {
		t.Errorf("NameTaken(ann) = %v, %v; want a banned account to keep its name", taken, err)
	}

	if got := ban(t, s, "Ann", raceStart.Add(time.Hour)); !got.BannedAt.Equal(raceStart) {
		t.Errorf("a second ban moved the time to %v, want %v", got.BannedAt, raceStart)
	}
}

func TestUnbanAccount(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	ann := placedAccount(t, s, "Ann")
	saveTest(t, s, ann.ID, "time", 60, 100, 0.97)
	before := startSession(t, s, ann.ID, nil)
	ban(t, s, "Ann", raceStart)
	if n := countRows(t, pool, "results"); n != 2 {
		t.Errorf("%d results during the ban, want both kept", n)
	}

	for range 2 {
		if got, err := s.UnbanAccount(t.Context(), "ANN"); err != nil || got.ID != ann.ID || got.BannedAt != nil {
			t.Errorf("UnbanAccount = %+v, %v; want Ann, not banned", got, err)
		}
	}
	wantSession(t, s, "Ann's session from before the ban", before, store.ErrNotFound)
	wantSession(t, s, "Ann's new session", startSession(t, s, ann.ID, nil), nil)
	wantLeaderboard(t, s, sixtySeconds, "#1 Ann 100")
	wantPlaces(t, s, ann, "time 60 #1")
	if got := profile(t, s, "Ann"); got.TestsCompleted != 2 {
		t.Errorf("%d tests after the unban, want 2", got.TestsCompleted)
	}
}

func TestOnlyAccountsCanBeBanned(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	guest := newPlayer(t, s)

	for _, name := range []string{guest.Nickname, "nobody", "%", ""} {
		if _, err := s.BanAccount(t.Context(), name, raceStart); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("BanAccount(%q) = %v, want ErrNotFound", name, err)
		}
		if _, err := s.UnbanAccount(t.Context(), name); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("UnbanAccount(%q) = %v, want ErrNotFound", name, err)
		}
	}
	_, err := pool.Exec(t.Context(), "UPDATE players SET banned_at = now() WHERE id = $1", guest.ID)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.ConstraintName != "players_only_accounts_banned" {
		t.Errorf("a banned guest: %v, want it refused by players_only_accounts_banned", err)
	}
}

func waitForListener(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var n int
		err := pool.QueryRow(t.Context(), "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND query ILIKE 'listen %' AND state = 'idle'").Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		if n == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("nothing is listening for sign-outs")
}

func TestListenSignOutsHearsABan(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	ann, bob := signedUp(t, s, "uid-ann", "Ann"), signedUp(t, s, "uid-bob", "Bob")
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	heard := make(chan uuid.UUID, 10)
	done := make(chan error, 1)
	go func() { done <- s.ListenSignOuts(ctx, func(id uuid.UUID) { heard <- id }) }()
	waitForListener(t, pool)

	if _, err := s.UnbanAccount(t.Context(), "Ann"); err != nil {
		t.Fatal(err)
	}
	exec(t, pool, "SELECT pg_notify('player_signed_out', 'not an ID')")
	ban(t, s, "Ann", raceStart)
	ban(t, s, "Bob", raceStart)
	for _, want := range []store.Player{ann, bob} {
		select {
		case got := <-heard:
			if got != want.ID {
				t.Errorf("heard %v, want %s's ban, %v", got, want.Nickname, want.ID)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("no notice of %s's ban after 5 s", want.Nickname)
		}
	}

	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("ListenSignOuts = %v after its context ended, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ListenSignOuts still runs 5 s after its context ended")
	}
}

func TestListenSignOutsReportsALostConnection(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	done := make(chan error, 1)
	go func() { done <- s.ListenSignOuts(t.Context(), func(uuid.UUID) {}) }()
	waitForListener(t, pool)

	exec(t, pool, "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = current_database() AND query ILIKE 'listen %'")
	select {
	case err := <-done:
		if err == nil {
			t.Error("ListenSignOuts = nil after losing its connection, want an error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ListenSignOuts still waits 5 s after losing its connection")
	}
}
