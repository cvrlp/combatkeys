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
	return store.NewAccount{FirebaseUID: uid, Username: username, TokenHash: hash, ExpiresAt: time.Now().Add(time.Hour), SignedUpAt: time.Now().Add(time.Minute).Truncate(time.Microsecond)}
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
	if guest.SignedUpAt != nil || got.SignedUpAt == nil || !got.SignedUpAt.Equal(a.SignedUpAt) {
		t.Errorf("signed up at %v, then %v; want none as a guest, then %v", guest.SignedUpAt, got.SignedUpAt, a.SignedUpAt)
	}
	for _, hash := range [][]byte{firstHash, secondHash} {
		if _, err := s.PlayerBySession(ctx, hash, time.Now()); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("an old guest session still finds %v, want ErrNotFound", err)
		}
	}
	if p, err := s.PlayerBySession(ctx, a.TokenHash, time.Now()); err != nil || p.ID != guest.ID {
		t.Errorf("the new session finds %+v, %v; want the account", p, err)
	}
	results, err := s.ResultsByPlayer(ctx, guest.ID, store.ResultFilter{Limit: 10})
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
		{"an account without a sign-up time", `UPDATE players SET kind = 'user', firebase_uid = 'uid-x', nickname = 'Other' WHERE id = $1`, "players_user_has_sign_up_time"},
		{"a guest with a sign-up time", `UPDATE players SET signed_up_at = now() WHERE id = $1`, "players_user_has_sign_up_time"},
		{"a second account for one Firebase user", `UPDATE players SET kind = 'user', firebase_uid = 'uid-ann', nickname = 'Other', signed_up_at = now() WHERE id = $1`, "players_firebase_uid_key"},
		{"a second account with a name in other capitals", `UPDATE players SET kind = 'user', firebase_uid = 'uid-x', nickname = 'ANN', signed_up_at = now() WHERE id = $1`, "players_username_idx"},
	} {
		_, err := pool.Exec(t.Context(), c.query, guest.ID)
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.ConstraintName != c.constraint {
			t.Errorf("%s: %v, want %s to refuse it", c.name, err, c.constraint)
		}
	}
}

func signedUp(t *testing.T, s *store.Store, uid, username string) store.Player {
	t.Helper()
	p, err := s.CreateAccount(t.Context(), newPlayer(t, s).ID, newAccount(uid, username))
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	return p
}

func startSession(t *testing.T, s *store.Store, playerID uuid.UUID, offer *uuid.UUID) []byte {
	t.Helper()
	_, hash := player.NewSessionToken()
	if err := s.StartSession(t.Context(), playerID, hash, time.Now().Add(time.Hour), offer); err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	return hash
}

func ownedBy(t *testing.T, s *store.Store, playerID uuid.UUID) []uuid.UUID {
	t.Helper()
	results, err := s.ResultsByPlayer(t.Context(), playerID, store.ResultFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ResultsByPlayer: %v", err)
	}
	return resultIDs(results)
}

func TestAccountByFirebaseUID(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ann := signedUp(t, s, "uid-ann", "Ann")
	newPlayer(t, s)

	if got, err := s.AccountByFirebaseUID(t.Context(), "uid-ann"); err != nil || got.ID != ann.ID {
		t.Errorf("AccountByFirebaseUID(uid-ann) = %v, %v; want Ann %v", got.ID, err, ann.ID)
	}
	if _, err := s.AccountByFirebaseUID(t.Context(), "uid-bob"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("AccountByFirebaseUID(uid-bob) = %v, want ErrNotFound", err)
	}
}

func TestLastGuestResult(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	guest, passageGuest, other := newPlayer(t, s), newPlayer(t, s), newPlayer(t, s)
	saveResult(t, s, newWordsResult(guest.ID, "time", 15))
	words := saveResult(t, s, newWordsResult(guest.ID, "words", 10))
	saveRace(t, s, newRace(finisher(guest.ID, 1, 2000)))
	passage := saveResult(t, s, newResult(passageGuest.ID, "passage"))
	saveResult(t, s, newResult(other.ID, "other"))

	hourBefore := words.CreatedAt.Add(-time.Hour)
	if got, err := s.LastGuestResult(ctx, guest.ID, hourBefore); err != nil || got.ID != words.ID {
		t.Errorf("LastGuestResult = %v, %v; want the words test %v, not the race after it", got.ID, err, words.ID)
	}
	if got, err := s.LastGuestResult(ctx, passageGuest.ID, hourBefore); err != nil || got.ID != passage.ID {
		t.Errorf("LastGuestResult for a passage = %v, %v; want %v", got.ID, err, passage.ID)
	}
	if _, err := s.LastGuestResult(ctx, guest.ID, words.CreatedAt); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a words test made exactly at since: %v, want ErrNotFound", err)
	}
	if _, err := s.LastGuestResult(ctx, newPlayer(t, s).ID, hourBefore); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a guest with no results: %v, want ErrNotFound", err)
	}
}

func TestStartAndEndSessions(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	ann := signedUp(t, s, "uid-ann", "Ann")
	_, guestHash := createGuest(t, s, time.Now().Add(time.Hour))
	first, second := startSession(t, s, ann.ID, nil), startSession(t, s, ann.ID, nil)
	finds := func(hash []byte) error {
		p, err := s.PlayerBySession(ctx, hash, time.Now())
		if err == nil && p.ID != ann.ID {
			t.Fatalf("the session found %v, want Ann", p.ID)
		}
		return err
	}
	for _, hash := range [][]byte{first, second} {
		if err := finds(hash); err != nil {
			t.Fatalf("a new session: %v", err)
		}
	}

	if err := s.EndSession(ctx, first); err != nil {
		t.Fatalf("EndSession: %v", err)
	}
	if err := finds(first); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("the ended session: %v, want ErrNotFound", err)
	}
	if err := finds(second); err != nil {
		t.Errorf("the other session after EndSession: %v", err)
	}
	if err := s.EndSession(ctx, []byte("unknown")); err != nil {
		t.Errorf("EndSession of an unknown session: %v, want nil", err)
	}

	third := startSession(t, s, ann.ID, nil)
	if err := s.EndAllSessions(ctx, ann.ID); err != nil {
		t.Fatalf("EndAllSessions: %v", err)
	}
	for _, hash := range [][]byte{second, third} {
		if err := finds(hash); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("a session after EndAllSessions: %v, want ErrNotFound", err)
		}
	}
	if _, err := s.PlayerBySession(ctx, guestHash, time.Now()); err != nil {
		t.Errorf("another player's session after EndAllSessions: %v", err)
	}
}

func TestSettleGuestResult(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	ann := signedUp(t, s, "uid-ann", "Ann")
	guest := newPlayer(t, s)
	kept := saveResult(t, s, newResult(guest.ID, "kept"))
	discarded := saveResult(t, s, newResult(guest.ID, "discarded"))
	keeping := startSession(t, s, ann.ID, &kept.ID)
	discarding := startSession(t, s, ann.ID, &discarded.ID)
	plain := startSession(t, s, ann.ID, nil)

	if err := s.SettleGuestResult(ctx, plain, true); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a session with nothing offered: %v, want ErrNotFound", err)
	}
	if err := s.SettleGuestResult(ctx, keeping, true); err != nil {
		t.Fatalf("keep: %v", err)
	}
	if err := s.SettleGuestResult(ctx, discarding, false); err != nil {
		t.Fatalf("discard: %v", err)
	}
	for _, hash := range [][]byte{keeping, discarding} {
		if err := s.SettleGuestResult(ctx, hash, true); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("settling twice: %v, want ErrNotFound", err)
		}
	}
	if err := s.SettleGuestResult(ctx, []byte("unknown"), true); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("an unknown session: %v, want ErrNotFound", err)
	}

	if got := ownedBy(t, s, ann.ID); !slices.Equal(got, []uuid.UUID{kept.ID}) {
		t.Errorf("the account has %v, want the kept result %v", got, kept.ID)
	}
	if got := ownedBy(t, s, guest.ID); !slices.Equal(got, []uuid.UUID{discarded.ID}) {
		t.Errorf("the guest has %v, want the discarded result %v", got, discarded.ID)
	}
}

func TestKeepingAResultTheAccountAlreadyHas(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	ann := signedUp(t, s, "uid-ann", "Ann")
	guest := newPlayer(t, s)
	offered := saveResult(t, s, newResult(guest.ID, "same-key"))
	resent := saveResult(t, s, newResult(ann.ID, "same-key"))
	hash := startSession(t, s, ann.ID, &offered.ID)

	if err := s.SettleGuestResult(ctx, hash, true); err != nil {
		t.Fatalf("keep a result the account already has under the same key: %v", err)
	}
	if got := ownedBy(t, s, ann.ID); !slices.Equal(got, []uuid.UUID{resent.ID}) {
		t.Errorf("the account has %v, want only its own copy %v", got, resent.ID)
	}
	if got := ownedBy(t, s, guest.ID); !slices.Equal(got, []uuid.UUID{offered.ID}) {
		t.Errorf("the guest has %v, want its result %v", got, offered.ID)
	}
	if err := s.SettleGuestResult(ctx, hash, true); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("the offer after keeping: %v, want ErrNotFound", err)
	}
}

func TestAnOfferEndsWithItsResult(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	ann := signedUp(t, s, "uid-ann", "Ann")
	guest := newPlayer(t, s)
	offered := saveResult(t, s, newResult(guest.ID, "offered"))
	hash := startSession(t, s, ann.ID, &offered.ID)

	if err := s.DeletePlayer(ctx, guest.ID); err != nil {
		t.Fatalf("delete the guest: %v", err)
	}
	if err := s.SettleGuestResult(ctx, hash, true); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("an offer whose result was deleted: %v, want ErrNotFound", err)
	}
	if _, err := s.PlayerBySession(ctx, hash, time.Now()); err != nil {
		t.Errorf("the account's session after its offer went: %v", err)
	}
}

func TestRenameAccount(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	signedUp(t, s, "uid-bob", "Bob")
	ann := signedUp(t, s, "uid-ann", "ann")
	guest := newPlayer(t, s)
	now := time.Now().Truncate(time.Microsecond)

	got, err := s.RenameAccount(ctx, ann.ID, "Ann", now)
	if err != nil || got.Nickname != "Ann" || got.NameChangedAt == nil || !got.NameChangedAt.Equal(now) {
		t.Errorf("RenameAccount(ann, Ann) = %+v, %v; want Ann changed at %v", got, err, now)
	}
	if _, err := s.RenameAccount(ctx, ann.ID, "BOB", now); !errors.Is(err, store.ErrNameTaken) {
		t.Errorf("another account's name in other capitals: %v, want ErrNameTaken", err)
	}
	if _, err := s.RenameAccount(ctx, guest.ID, "Guesty", now); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("renaming a guest as an account: %v, want ErrNotFound", err)
	}
	if _, err := s.RenameAccount(ctx, uuid.New(), "Nobody", now); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("renaming a player that doesn't exist: %v, want ErrNotFound", err)
	}
}
