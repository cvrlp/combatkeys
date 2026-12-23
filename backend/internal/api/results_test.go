package api_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const (
	sampleTextID = "text-a"
	sampleText   = "the quick brown fox"
)

func seedText(t *testing.T, st *store.Store) {
	t.Helper()
	err := st.SyncTexts(t.Context(), []content.Text{{ID: sampleTextID, Body: sampleText, Source: "Test", License: "original"}})
	if err != nil {
		t.Fatalf("SyncTexts: %v", err)
	}
}

func newGuest(t *testing.T, srv *httptest.Server) *http.Client {
	t.Helper()
	client := withJar(t, srv)
	if res := doWith(t, client, http.MethodPost, srv.URL+"/v1/session", nil, nil); res.StatusCode != http.StatusCreated {
		t.Fatalf("POST /v1/session: status %d, want 201", res.StatusCode)
	}
	return client
}

func typePerfectly(text string, gapMs int64) []engine.Keystroke {
	events := make([]engine.Keystroke, len(text))
	for i := range len(text) {
		events[i] = engine.Keystroke{Key: text[i : i+1], T: int64(i) * gapMs}
	}
	return events
}

func resultBody(textID string, events []engine.Keystroke) map[string]any {
	return map[string]any{"textId": textID, "events": events}
}

func submit(t *testing.T, srv *httptest.Server, client *http.Client, key string, body any) *http.Response {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	header := http.Header{"Content-Type": {"application/json"}}
	if key != "" {
		header.Set("Idempotency-Key", key)
	}
	return doWith(t, client, http.MethodPost, srv.URL+"/v1/results", header, bytes.NewReader(data))
}

func getWords(t *testing.T, srv *httptest.Server, mode string, length int) apigen.WordTest {
	t.Helper()
	res := do(t, srv, http.MethodGet, fmt.Sprintf("/v1/words?mode=%s&length=%d", mode, length), nil, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/words: status %d, want 200", res.StatusCode)
	}
	return decode[apigen.WordTest](t, res)
}

func wordsBody(test apigen.WordTest, events []engine.Keystroke) map[string]any {
	return map[string]any{
		"wordTest": map[string]any{"mode": test.Mode, "length": test.Length, "seed": test.Seed},
		"events":   events,
	}
}

func submitOK(t *testing.T, srv *httptest.Server, client *http.Client, key string, events []engine.Keystroke) apigen.Result {
	t.Helper()
	res := submit(t, srv, client, key, resultBody(sampleTextID, events))
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("POST /v1/results with key %s: status %d, want 201", key, res.StatusCode)
	}
	return decode[apigen.Result](t, res)
}

func TestSubmitResult(t *testing.T) {
	t.Parallel()
	srv, st, _ := newTestAPI(t, testConfig)
	seedText(t, st)
	client := newGuest(t, srv)

	events := slices.Insert(typePerfectly(sampleText, 100), 1,
		engine.Keystroke{Key: "x", T: 50},
		engine.Keystroke{Key: engine.Backspace, T: 60},
	)
	state, err := engine.Replay(sampleText, events)
	if err != nil {
		t.Fatal(err)
	}
	want := engine.ComputeStats(state)

	got := submitOK(t, srv, client, "key-1", events)
	if got.TextID == nil || *got.TextID != sampleTextID || got.Length != nil || got.Mode != apigen.ResultModeSolo || got.RulesVersion != engine.RulesVersion || got.VsGhosts ||
		got.Wpm != want.WPM || got.RawWpm != want.RawWPM || got.Accuracy != want.Accuracy || got.DurationMs != want.DurationMs {
		t.Errorf("saved %+v, want stats %+v", got, want)
	}

	tied := typePerfectly(sampleText, 100)
	tied[2].T = tied[1].T
	second := submitOK(t, srv, client, "key-2", tied)

	res := doWith(t, client, http.MethodGet, srv.URL+"/v1/me/results", nil, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/me/results: status %d, want 200", res.StatusCode)
	}
	list := decode[apigen.ResultList](t, res)
	if len(list.Results) != 2 || list.Results[0].ID != second.ID || list.Results[1].ID != got.ID {
		t.Errorf("history %+v, want %s then %s", list.Results, second.ID, got.ID)
	}
}

func TestResultShowsConsistency(t *testing.T) {
	t.Parallel()
	srv, st, pool := newTestAPI(t, testConfig)
	seedText(t, st)
	client := newGuest(t, srv)
	events := typePerfectly(sampleText, 200)
	for i := range events[5:] {
		events[5+i].T += 1000
	}

	check := func(name string, res *http.Response, want string) {
		t.Helper()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), `"consistency":`+want) {
			t.Errorf("%s: %s, want consistency %s", name, body, want)
		}
		if strings.Contains(strings.ToLower(string(body)), "cheat") {
			t.Errorf("%s: %s, want no word of the cheat check", name, body)
		}
	}
	history := func() *http.Response {
		return doWith(t, client, http.MethodGet, srv.URL+"/v1/me/results", nil, nil)
	}

	check("the saved result", submit(t, srv, client, "key-1", resultBody(sampleTextID, events)), "42.26")
	check("the history", history(), "42.26")

	if _, err := pool.Exec(t.Context(), "UPDATE results SET consistency = NULL, cheat_check = NULL"); err != nil {
		t.Fatal(err)
	}
	check("a result from before", history(), "null")
}

func TestSubmitWordsResult(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	client := newGuest(t, srv)

	test := getWords(t, srv, "words", 10)
	firstWord := len(test.Words[0])
	events := slices.Insert(typePerfectly(strings.Join(test.Words, " "), 100), firstWord,
		engine.Keystroke{Key: "x", T: int64(firstWord)*100 - 50},
	)
	state, err := engine.ReplayWords(test.Words, 0, events)
	if err != nil || !state.Finished {
		t.Fatalf("ReplayWords: finished %v, err %v", state.Finished, err)
	}
	want := engine.ComputeWordsStats(state)

	res := submit(t, srv, client, "key-1", wordsBody(test, events))
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("POST /v1/results: status %d, want 201", res.StatusCode)
	}
	got := decode[apigen.Result](t, res)
	if got.Mode != apigen.ResultModeWords || got.Length == nil || *got.Length != 10 || got.TextID != nil || got.RulesVersion != engine.WordsRulesVersion {
		t.Errorf("saved %+v, want a words test of length 10 with no text", got)
	}
	if got.Wpm != want.WPM || got.RawWpm != want.RawWPM || got.Accuracy != want.Accuracy || got.DurationMs != want.DurationMs || got.Wpm >= got.RawWpm {
		t.Errorf("saved %+v, want stats %+v, with a WPM below the raw WPM", got, want)
	}

	res = submit(t, srv, client, "key-1", wordsBody(test, events))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("retry: status %d, want 200", res.StatusCode)
	}
	if retry := decode[apigen.Result](t, res); retry.ID != got.ID {
		t.Errorf("retry returned %s, want the first result %s", retry.ID, got.ID)
	}
}

func TestSubmitTimeResult(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	client := newGuest(t, srv)

	test := getWords(t, srv, "time", 15)
	events := typePerfectly(strings.Join(test.Words, " "), 100)[:141]

	res := submit(t, srv, client, "key-1", wordsBody(test, events))
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("POST /v1/results: status %d, want 201", res.StatusCode)
	}
	got := decode[apigen.Result](t, res)
	if got.Mode != apigen.ResultModeTime || got.Length == nil || *got.Length != 15 || got.TextID != nil || got.RulesVersion != engine.WordsRulesVersion {
		t.Errorf("saved %+v, want a time test of length 15 with no text", got)
	}
	if got.DurationMs != 15_000 || got.Wpm != 141.0/5*4 || got.Accuracy != 1 {
		t.Errorf("saved %+v, want the full 15000 ms and 141 right letters in it, although the last key came at 14000 ms", got)
	}
}

func TestSubmitResultIdempotency(t *testing.T) {
	t.Parallel()
	srv, st, _ := newTestAPI(t, testConfig)
	seedText(t, st)
	client := newGuest(t, srv)
	events := typePerfectly(sampleText, 100)
	body := resultBody(sampleTextID, events)

	first := submitOK(t, srv, client, "same-key", events)
	res := submit(t, srv, client, "same-key", body)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("retry: status %d, want 200", res.StatusCode)
	}
	if retry := decode[apigen.Result](t, res); retry.ID != first.ID {
		t.Errorf("retry returned %s, want the first result %s", retry.ID, first.ID)
	}

	wantError(t, submit(t, srv, client, "", body), http.StatusBadRequest, apigen.ErrorCodeInvalidRequest)
	for _, key := range []string{"bad key!", strings.Repeat("a", 65)} {
		wantError(t, submit(t, srv, client, key, body), http.StatusBadRequest, apigen.ErrorCodeInvalidIdempotencyKey)
	}
	if res := submit(t, srv, client, strings.Repeat("a", 64), body); res.StatusCode != http.StatusCreated {
		t.Errorf("a 64-character key: status %d, want 201", res.StatusCode)
	}
}

func TestSubmitResultRejects(t *testing.T) {
	t.Parallel()
	srv, st, pool := newTestAPI(t, testConfig)
	seedText(t, st)
	client := newGuest(t, srv)
	perfect := typePerfectly(sampleText, 100)

	backwards := slices.Clone(perfect)
	backwards[2].T = backwards[1].T - 1
	afterFinish := append(slices.Clone(perfect), engine.Keystroke{Key: "x", T: 2000})

	tenWords := getWords(t, srv, "words", 10)
	typedWords := typePerfectly(strings.Join(tenWords.Words, " "), 100)
	afterLastWord := append(slices.Clone(typedWords), engine.Keystroke{Key: "x", T: 600_000})
	withWords := wordsBody(tenWords, typedWords)
	withWords["wordTest"] = tenWords
	withBoth := wordsBody(tenWords, typedWords)
	withBoth["textId"] = sampleTextID
	elevenWords := tenWords
	elevenWords.Length = 11

	timed := getWords(t, srv, "time", 15)
	typedTimed := typePerfectly(strings.Join(timed.Words, " "), 100)

	cases := []struct {
		name   string
		client *http.Client
		body   any
		status int
		code   apigen.ErrorCode
	}{
		{"no session", srv.Client(), resultBody(sampleTextID, perfect), http.StatusUnauthorized, apigen.ErrorCodeNoSession},
		{"unknown text", client, resultBody("missing", perfect), http.StatusNotFound, apigen.ErrorCodeTextNotFound},
		{"client-sent stats", client, map[string]any{"textId": sampleTextID, "events": perfect, "wpm": 999}, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest},
		{"time goes backwards", client, resultBody(sampleTextID, backwards), http.StatusBadRequest, apigen.ErrorCodeInvalidEvents},
		{"an event after the finish", client, resultBody(sampleTextID, afterFinish), http.StatusBadRequest, apigen.ErrorCodeInvalidEvents},
		{"not finished", client, resultBody(sampleTextID, perfect[:5]), http.StatusUnprocessableEntity, apigen.ErrorCodeNotFinished},
		{"neither a text nor a word test", client, map[string]any{"events": perfect}, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest},
		{"both a text and a word test", client, withBoth, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest},
		{"client-sent words", client, withWords, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest},
		{"an unknown length", client, wordsBody(elevenWords, typedWords), http.StatusBadRequest, apigen.ErrorCodeInvalidRequest},
		{"words not finished", client, wordsBody(tenWords, typedWords[:5]), http.StatusUnprocessableEntity, apigen.ErrorCodeNotFinished},
		{"a key after the last word", client, wordsBody(tenWords, afterLastWord), http.StatusBadRequest, apigen.ErrorCodeInvalidEvents},
		{"words too fast", client, wordsBody(tenWords, typePerfectly(strings.Join(tenWords.Words, " "), 1)), http.StatusUnprocessableEntity, apigen.ErrorCodeImplausibleResult},
		{"keys after the time", client, wordsBody(timed, typedTimed[:153]), http.StatusBadRequest, apigen.ErrorCodeInvalidEvents},
		{"stopped before the time", client, wordsBody(timed, typedTimed[:100]), http.StatusUnprocessableEntity, apigen.ErrorCodeAbandoned},
		{"too fast", client, resultBody(sampleTextID, typePerfectly(sampleText, 1)), http.StatusUnprocessableEntity, apigen.ErrorCodeImplausibleResult},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantError(t, submit(t, srv, c.client, fmt.Sprintf("key-%d", i), c.body), c.status, c.code)
		})
	}

	var n int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM results").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("%d results stored after only rejected submissions, want 0", n)
	}
}

func TestListMyResults(t *testing.T) {
	t.Parallel()
	srv, st, _ := newTestAPI(t, testConfig)
	seedText(t, st)
	client := newGuest(t, srv)
	list := func(query string) *http.Response {
		return doWith(t, client, http.MethodGet, srv.URL+"/v1/me/results"+query, nil, nil)
	}
	count := func(query string) int {
		t.Helper()
		res := list(query)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("GET /v1/me/results%s: status %d, want 200", query, res.StatusCode)
		}
		got := decode[apigen.ResultList](t, res)
		if got.Results == nil {
			t.Fatalf("GET /v1/me/results%s: results is null, want a list", query)
		}
		return len(got.Results)
	}

	if n := count(""); n != 0 {
		t.Errorf("a new player has %d results, want 0", n)
	}

	events := typePerfectly(sampleText, 100)
	var last apigen.Result
	for i := range 21 {
		last = submitOK(t, srv, client, fmt.Sprintf("key-%d", i), events)
	}
	submitOK(t, srv, newGuest(t, srv), "key-0", events)

	if n := count(""); n != 20 {
		t.Errorf("without a limit: %d results, want 20", n)
	}
	if n := count("?limit=100"); n != 21 {
		t.Errorf("with limit=100: %d results, want 21, all of them this player's", n)
	}
	res := list("?limit=1")
	if got := decode[apigen.ResultList](t, res); len(got.Results) != 1 || got.Results[0].ID != last.ID {
		t.Errorf("with limit=1: %+v, want only the newest result %s", got.Results, last.ID)
	}
	for _, query := range []string{"?limit=0", "?limit=101"} {
		wantError(t, list(query), http.StatusBadRequest, apigen.ErrorCodeInvalidRequest)
	}
	wantError(t, do(t, srv, http.MethodGet, "/v1/me/results", nil, nil), http.StatusUnauthorized, apigen.ErrorCodeNoSession)
}

func TestMyResultsFiltersAndPages(t *testing.T) {
	t.Parallel()
	srv, st, _ := newTestAPI(t, testConfig)
	seedText(t, st)
	client := newGuest(t, srv)
	id := me(t, srv, client).ID

	var all, sixties []uuid.UUID
	for _, kind := range []struct {
		mode   string
		length int
	}{{"time", 60}, {"solo", 0}, {"time", 60}, {"words", 25}, {"time", 15}, {"time", 60}} {
		r := savedTest(t, st, id, kind.mode, kind.length, 80, 1_000)
		all = append(all, r.ID)
		if kind.mode == "time" && kind.length == 60 {
			sixties = append(sixties, r.ID)
		}
	}
	slices.Reverse(all)
	slices.Reverse(sixties)
	savedTest(t, st, me(t, srv, newGuest(t, srv)).ID, "time", 60, 80, 1_000)

	list := func(query string) *http.Response {
		return doWith(t, client, http.MethodGet, srv.URL+"/v1/me/results?"+query, nil, nil)
	}
	page := func(t *testing.T, query string) apigen.ResultList {
		t.Helper()
		res := list(query)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("GET /v1/me/results?%s: status %d, want 200", query, res.StatusCode)
		}
		return decode[apigen.ResultList](t, res)
	}
	pageThrough := func(t *testing.T, query string) ([]uuid.UUID, int) {
		t.Helper()
		var ids []uuid.UUID
		q := query
		for pages := 1; pages <= 10; pages++ {
			got := page(t, q)
			ids = append(ids, apiResultIDs(got.Results)...)
			if got.Next == nil {
				return ids, pages
			}
			q = query + "&before=" + url.QueryEscape(*got.Next)
		}
		t.Fatalf("%s: still more after 10 pages", query)
		return nil, 0
	}

	if got := page(t, "mode=time&length=60"); !slices.Equal(apiResultIDs(got.Results), sixties) || got.Next != nil {
		t.Errorf("mode=time&length=60: %v, next %v; want %v and no next page", apiResultIDs(got.Results), got.Next, sixties)
	}
	if ids, pages := pageThrough(t, "limit=2"); !slices.Equal(ids, all) || pages != 3 {
		t.Errorf("limit=2: %v over %d pages, want %v over 3, the last with no next page", ids, pages, all)
	}
	if ids, pages := pageThrough(t, "mode=time&length=60&limit=2"); !slices.Equal(ids, sixties) || pages != 2 {
		t.Errorf("mode=time&length=60&limit=2: %v over %d pages, want %v over 2", ids, pages, sixties)
	}

	for _, query := range []string{"before=", "before=abc", "before=%21%21%21%21", "before=AAAA", "mode=chess", "length=sixty"} {
		wantError(t, list(query), http.StatusBadRequest, apigen.ErrorCodeInvalidRequest)
	}
}

func TestSubmitResultTellsThePreviousBest(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	client := newGuest(t, srv)
	send := func(key string, gap int64) apigen.SavedResult {
		t.Helper()
		test := getWords(t, srv, "words", 10)
		res := submit(t, srv, client, key, wordsBody(test, typePerfectly(strings.Join(test.Words, " "), gap)))
		return decode[apigen.SavedResult](t, res)
	}

	slow := send("slow", 200)
	if slow.PreviousBest != nil {
		t.Errorf("the first test's previous best is %v, want null", *slow.PreviousBest)
	}
	fast := send("fast", 100)
	if fast.PreviousBest == nil || *fast.PreviousBest != slow.Wpm || fast.Wpm <= slow.Wpm {
		t.Errorf("the second test %+v, want a faster one with the first as its previous best", fast)
	}
}
