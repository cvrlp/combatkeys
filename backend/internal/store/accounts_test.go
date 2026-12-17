package store_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func newAccount(uid, username string) store.NewAccount {
	_, hash := player.NewSessionToken()
	return store.NewAccount{FirebaseUID: uid, Username: username, TokenHash: hash, ExpiresAt: time.Now().Add(time.Hour)}
}

func TestCreateAccountKeepsTheGuestsData(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	guest, firstHash := createGuest(t, s, time.Now().Add(time.Hour))
	_, secondHash := player.NewSessionToken()
	if _, err := pool.Exec(ctx, `INSERT INTO sessions (token_hash, player_id, expires_at) VALUES ($1, $2, now() + interval '1 hour')`, secondHash, guest.ID); err != nil {
		t.Fatal(err)
	}
	result := saveResult(t, s, newResult(guest.ID, "before"))

	a := newAccount("uid-ann", "Ann")
	got, err := s.CreateAccount(ctx, guest.ID, a)
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	if got.ID != guest.ID || got.Kind != store.KindUser || got.Nickname != "Ann" || got.FirebaseUID == nil || *got.FirebaseUID != "uid-ann" || got.NameChangedAt != nil {
		t.Errorf("CreateAccount = %+v, want the guest's ID as user Ann with uid-ann and no name change yet", got)
	}
	for _, hash := range [][]byte{firstHash, secondHash} {
		if _, err := s.PlayerBySession(ctx, hash, time.Now()); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("an old guest session still finds %v, want ErrNotFound", err)
		}
	}
	if p, err := s.PlayerBySession(ctx, a.TokenHash, time.Now()); err != nil || p.ID != guest.ID {
		t.Errorf("the new session finds %+v, %v; want the account", p, err)
	}
	results, err := s.ResultsByPlayer(ctx, guest.ID, 10)
	if err != nil || len(results) != 1 || results[0].ID != result.ID {
		t.Errorf("the account's results are %v, %v; want the guest's result", resultIDs(results), err)
	}
}

func TestCreateAccountNameRace(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	first, second := newPlayer(t, s), newPlayer(t, s)
	start := make(chan struct{})
	errs := make(chan error, 2)
	for _, c := range []struct {
		guest uuid.UUID
		uid   string
		name  string
	}{{first.ID, "uid-1", "Ann"}, {second.ID, "uid-2", "ann"}} {
		go func() {
			<-start
			_, err := s.CreateAccount(t.Context(), c.guest, newAccount(c.uid, c.name))
			errs <- err
		}()
	}
	close(start)

	var got []string
	for range 2 {
		switch err := <-errs; {
		case err == nil:
			got = append(got, "created")
		case errors.Is(err, store.ErrNameTaken):
			got = append(got, "taken")
		default:
			got = append(got, err.Error())
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"created", "taken"}) {
		t.Errorf("two guests taking Ann and ann at once: %q, want one created and one ErrNameTaken", got)
	}
}

func TestCreateAccountOncePerFirebaseUser(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	first, second := newPlayer(t, s), newPlayer(t, s)
	if _, err := s.CreateAccount(ctx, first.ID, newAccount("uid-ann", "Ann")); err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}

	again := newAccount("uid-ann", "Annie")
	if _, err := s.CreateAccount(ctx, second.ID, again); !errors.Is(err, store.ErrAccountExists) {
		t.Errorf("the same Firebase user from another guest: %v, want ErrAccountExists", err)
	}
	if _, err := s.PlayerBySession(ctx, again.TokenHash, time.Now()); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("the refused sign-up left a session behind: %v", err)
	}
	if _, err := s.CreateAccount(ctx, first.ID, newAccount("uid-ann", "Anna")); !errors.Is(err, store.ErrAccountExists) {
		t.Errorf("the same Firebase user from the same guest, afterwards: %v, want ErrAccountExists", err)
	}
	if _, err := s.CreateAccount(ctx, first.ID, newAccount("uid-bob", "Bob")); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("another Firebase user for a player that's already an account: %v, want ErrNotFound", err)
	}
	if _, err := s.CreateAccount(ctx, uuid.New(), newAccount("uid-carl", "Carl")); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a guest that doesn't exist: %v, want ErrNotFound", err)
	}
}

func TestNameTaken(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	guest := newPlayer(t, s)
	if _, err := s.CreateAccount(t.Context(), newPlayer(t, s).ID, newAccount("uid-ann", "Ann")); err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}

	for name, want := range map[string]bool{"Ann": true, "ANN": true, "ann": true, "Annie": false, guest.Nickname: false} {
		if got, err := s.NameTaken(t.Context(), name); err != nil || got != want {
			t.Errorf("NameTaken(%q) = %v, %v; want %v", name, got, err, want)
		}
	}
}

func TestAccountConstraints(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	if _, err := s.CreateAccount(t.Context(), newPlayer(t, s).ID, newAccount("uid-ann", "Ann")); err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	guest := newPlayer(t, s)

	for _, c := range []struct {
		name       string
		query      string
		constraint string
	}{
		{"an account without a Firebase user", `UPDATE players SET kind = 'user' WHERE id = $1`, "players_user_has_firebase_uid"},
		{"a guest with a Firebase user", `UPDATE players SET firebase_uid = 'uid-x' WHERE id = $1`, "players_user_has_firebase_uid"},
		{"a second account for one Firebase user", `UPDATE players SET kind = 'user', firebase_uid = 'uid-ann', nickname = 'Other' WHERE id = $1`, "players_firebase_uid_key"},
		{"a second account with a name in other capitals", `UPDATE players SET kind = 'user', firebase_uid = 'uid-x', nickname = 'ANN' WHERE id = $1`, "players_username_idx"},
	} {
		_, err := pool.Exec(t.Context(), c.query, guest.ID)
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.ConstraintName != c.constraint {
			t.Errorf("%s: %v, want %s to refuse it", c.name, err, c.constraint)
		}
	}
}
