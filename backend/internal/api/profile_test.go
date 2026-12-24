package api_test

import (
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func savedTest(t *testing.T, st *store.Store, playerID uuid.UUID, mode string, length int, wpm float64, durationMs int64) store.Result {
	t.Helper()
	r := store.NewResult{
		PlayerID:       playerID,
		Mode:           mode,
		IdempotencyKey: uuid.NewString(),
		Stats:          engine.Stats{WPM: wpm, RawWPM: wpm, Accuracy: 0.97, DurationMs: durationMs, Progress: 1},
		Events:         typePerfectly("ab", 100),
		Checks:         &store.Checks{Consistency: 90, Verdict: "passed"},
	}
	if mode == "solo" {
		r.TextID = new(sampleTextID)
		r.RulesVersion = engine.RulesVersion
	} else {
		r.TestLength = &length
		r.Words = []string{"a", "b"}
		r.RulesVersion = engine.WordsRulesVersion
	}
	res, _, err := st.SaveResult(t.Context(), r)
	if err != nil {
		t.Fatalf("SaveResult: %v", err)
	}
	return res
}

func profileOf(t *testing.T, srv *httptest.Server, name string) *http.Response {
	t.Helper()
	return do(t, srv, http.MethodGet, "/v1/players/"+url.PathEscape(name), nil, nil)
}

func apiResultIDs(results []apigen.Result) []uuid.UUID {
	ids := make([]uuid.UUID, len(results))
	for i, r := range results {
		ids[i] = r.ID
	}
	return ids
}

func TestProfile(t *testing.T) {
	t.Parallel()
	cfg := withAccounts(newFakeAccounts("ann", "bob"))
	signedUpAt := time.Now().Add(48 * time.Hour).Truncate(time.Microsecond)
	cfg.Now = func() time.Time { return signedUpAt }
	srv, st, _ := newTestAPI(t, cfg)
	seedText(t, st)
	annClient := newAccount(t, srv, "ann", "Ann")
	ann := me(t, srv, annClient)
	newAccount(t, srv, "bob", "Bob")
	guest := me(t, srv, newGuest(t, srv))

	sixty := savedTest(t, st, ann.ID, "time", 60, 85, 60_000)
	savedTest(t, st, ann.ID, "time", 60, 70, 60_000)
	words := savedTest(t, st, ann.ID, "words", 10, 95, 7_600)
	savedTest(t, st, ann.ID, "solo", 0, 70, 20_900)
	savedTest(t, st, guest.ID, "time", 15, 200, 15_000)

	res := profileOf(t, srv, "aNN")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/players/aNN with no session: status %d, want 200", res.StatusCode)
	}
	got := decode[apigen.Profile](t, res)
	if got.Name != "Ann" || !got.CreatedAt.Equal(signedUpAt) {
		t.Errorf("name %q created %v, want Ann, spelled as the account spells it, created when she signed up, %v, not when the guest came, %v", got.Name, got.CreatedAt, signedUpAt, ann.CreatedAt)
	}
	if got.TestsCompleted != 4 || got.SecondsTyping != 148 {
		t.Errorf("%d tests and %d s, want 4 tests and 148 s", got.TestsCompleted, got.SecondsTyping)
	}
	if want := []uuid.UUID{sixty.ID, words.ID}; !slices.Equal(apiResultIDs(got.Best), want) {
		t.Errorf("best %v, want %v", apiResultIDs(got.Best), want)
	} else if b := got.Best[0]; b.Wpm != 85 || b.Mode != apigen.ResultModeTime || b.Length == nil || *b.Length != 60 {
		t.Errorf("best 60 s = %+v, want the 85 WPM time test", b)
	}

	if r := got.Recent; r == nil || r.Tests != 4 || r.Wpm != 80 || math.Abs(r.Accuracy-0.97) > 1e-9 {
		t.Errorf("recent form %+v, want 4 tests at 80 WPM and 0.97 accuracy", r)
	}
	if got.Bio != nil || got.Github != nil || got.X != nil || got.Website != nil {
		t.Errorf("details %v %v %v %v, want all null for an account that set none", got.Bio, got.Github, got.X, got.Website)
	}

	bob := decode[apigen.Profile](t, profileOf(t, srv, "bob"))
	if bob.Best == nil || len(bob.Best) != 0 || bob.TestsCompleted != 0 || bob.SecondsTyping != 0 {
		t.Errorf("a new account's profile = %+v, want no tests and best an empty list, not null", bob)
	}
	if bob.Recent != nil {
		t.Errorf("a new account's recent form = %+v, want null", bob.Recent)
	}

	for _, name := range []string{guest.Nickname, "nobody", "A_n", "an%"} {
		wantError(t, profileOf(t, srv, name), http.StatusNotFound, apigen.ErrorCodePlayerNotFound)
	}

	if res := renameAs(t, srv, annClient, `{"nickname":"Anna"}`); res.StatusCode != http.StatusOK {
		t.Fatalf("rename to Anna: status %d, want 200", res.StatusCode)
	}
	wantError(t, profileOf(t, srv, "ann"), http.StatusNotFound, apigen.ErrorCodePlayerNotFound)
	if got := decode[apigen.Profile](t, profileOf(t, srv, "anna")); got.Name != "Anna" || len(got.Best) != 2 {
		t.Errorf("after the rename: %+v, want Anna with her results", got)
	}
}
