package results_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

var tenWords = content.WordTest{Mode: content.ModeWords, Length: 10, Seed: 7}

func submission(playerID uuid.UUID, keys []engine.Keystroke) results.Submission {
	return results.Submission{PlayerID: playerID, IdempotencyKey: uuid.NewString(), Events: keys}
}

func typedWords(t *testing.T, test content.WordTest, gapMs int64) []engine.Keystroke {
	t.Helper()
	words, err := test.Words()
	if err != nil {
		t.Fatal(err)
	}
	body := ""
	for i, word := range words {
		if i > 0 {
			body += " "
		}
		body += word
	}
	return typed(body, gapMs)
}

func TestSubmitPassage(t *testing.T) {
	t.Parallel()
	svc, st, _ := setUp(t)
	p := newGuest(t, st)
	sub := submission(p.ID, typed(fox.Body, 100))

	saved, err := svc.SubmitPassage(t.Context(), sub, fox.ID)
	if err != nil {
		t.Fatal(err)
	}
	res := saved.Result
	if !saved.New || saved.PreviousBest != nil {
		t.Errorf("new %v, previous best %v; want a new result with no earlier best", saved.New, show(saved.PreviousBest))
	}
	if res.Mode != "solo" || res.TextID == nil || *res.TextID != fox.ID || res.RulesVersion != engine.RulesVersion || res.DurationMs != 1800 || res.Accuracy != 1 {
		t.Errorf("saved %+v, want a perfect 1.8 s solo result on %s", res, fox.ID)
	}
	if keys, err := st.Keystrokes(t.Context(), res.ID); err != nil || !slices.Equal(keys, sub.Events) {
		t.Errorf("keystrokes %v, %v; want the ones sent", keys, err)
	}

	again, err := svc.SubmitPassage(t.Context(), sub, fox.ID)
	if err != nil || again.New || again.Result.ID != res.ID {
		t.Errorf("sent again: new %v, result %v, %v; want the first one back", again.New, again.Result.ID, err)
	}
}

func TestSubmitWordTest(t *testing.T) {
	t.Parallel()
	svc, st, _ := setUp(t)
	p := newGuest(t, st)

	first, err := svc.SubmitWordTest(t.Context(), submission(p.ID, typedWords(t, tenWords, 100)), tenWords)
	if err != nil {
		t.Fatal(err)
	}
	res := first.Result
	if res.Mode != "words" || res.TestLength == nil || *res.TestLength != 10 || res.TextID != nil || res.RulesVersion != engine.WordsRulesVersion {
		t.Errorf("saved %+v, want a 10-word result", res)
	}

	second, err := svc.SubmitWordTest(t.Context(), submission(p.ID, typedWords(t, tenWords, 80)), tenWords)
	if err != nil || second.PreviousBest == nil || *second.PreviousBest != res.Wpm {
		t.Errorf("previous best %v, %v; want %v", show(second.PreviousBest), err, res.Wpm)
	}
}

func TestSubmittedTestsAreChecked(t *testing.T) {
	t.Parallel()
	svc, st, _ := setUp(t)
	person, script := newGuest(t, st), newGuest(t, st)
	uneven := typedWords(t, tenWords, 0)
	for i := range uneven[1:] {
		uneven[i+1].T = uneven[i].T + personGaps[i%len(personGaps)]
	}

	for _, sub := range []results.Submission{submission(person.ID, uneven), submission(script.ID, typedWords(t, tenWords, 100))} {
		if _, err := svc.SubmitWordTest(t.Context(), sub, tenWords); err != nil {
			t.Fatal(err)
		}
	}
	if got := onlyResult(t, st, person.ID).CheatCheck; got == nil || *got != "passed" {
		t.Errorf("a person's check %v, want passed", show(got))
	}
	wantChecks(t, onlyResult(t, st, script.ID), 100, "too_even")
}

func TestSubmitRefuses(t *testing.T) {
	t.Parallel()
	svc, st, _ := setUp(t)
	p := newGuest(t, st)
	perfect := typed(fox.Body, 100)
	backwards := slices.Clone(perfect)
	backwards[3].T = 0
	time15 := content.WordTest{Mode: content.ModeTime, Length: 15, Seed: 7}

	passage := func(keys []engine.Keystroke) error {
		_, err := svc.SubmitPassage(t.Context(), submission(p.ID, keys), fox.ID)
		return err
	}
	words := func(test content.WordTest, keys []engine.Keystroke) error {
		_, err := svc.SubmitWordTest(t.Context(), submission(p.ID, keys), test)
		return err
	}
	cases := map[string]struct {
		err    error
		reason results.Reason
	}{
		"a passage with keys out of order":    {passage(backwards), results.InvalidEvents},
		"an unfinished passage":               {passage(perfect[:5]), results.NotFinished},
		"a passage typed impossibly fast":     {passage(typed(fox.Body, 1)), results.Implausible},
		"words with keys out of order":        {words(tenWords, backwards), results.InvalidEvents},
		"unfinished words":                    {words(tenWords, typedWords(t, tenWords, 100)[:5]), results.NotFinished},
		"a time test given up near its start": {words(time15, typedWords(t, time15, 100)[:50]), results.Abandoned},
		"words typed impossibly fast":         {words(tenWords, typedWords(t, tenWords, 1)), results.Implausible},
	}
	for name, c := range cases {
		if refusal, ok := errors.AsType[*results.Refusal](c.err); !ok || refusal.Reason != c.reason || refusal.Error() == "" {
			t.Errorf("%s: %v, want it refused for reason %d", name, c.err, c.reason)
		}
	}

	if _, err := svc.SubmitPassage(t.Context(), submission(p.ID, perfect), "no-such-text"); !errors.Is(err, results.ErrUnknownText) {
		t.Errorf("an unknown text: %v, want ErrUnknownText", err)
	}
	if err := words(content.WordTest{Mode: content.ModeWords, Length: 11}, perfect); !errors.Is(err, content.ErrUnknownTest) {
		t.Errorf("an unknown length: %v, want ErrUnknownTest", err)
	}
	if found, err := st.ResultsByPlayer(t.Context(), p.ID, store.ResultFilter{Limit: 10}); err != nil || len(found) != 0 {
		t.Errorf("%d results were saved, %v; want none", len(found), err)
	}
}
