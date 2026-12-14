package api_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/content"
)

func TestWords(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)

	seeds := make(map[uint32]bool)
	for _, path := range []string{
		"mode=time&length=15", "mode=time&length=30", "mode=time&length=60",
		"mode=words&length=10", "mode=words&length=25", "mode=words&length=50",
	} {
		res := do(t, srv, http.MethodGet, "/v1/words?"+path, nil, nil)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d, want 200", path, res.StatusCode)
		}
		got := decode[apigen.WordTest](t, res)
		want, err := content.WordTest{Mode: string(got.Mode), Length: got.Length, Seed: got.Seed}.Words()
		if err != nil || !slices.Equal(got.Words, want) {
			t.Errorf("%s: the seed doesn't give the same words again (err = %v)", path, err)
		}
		seeds[got.Seed] = true
	}
	if len(seeds) < 2 {
		t.Error("every test got the same seed")
	}

	for _, path := range []string{
		"mode=time&length=45", "mode=words&length=60", "mode=zen&length=15", "mode=time", "length=15", "mode=time&length=x",
	} {
		res := do(t, srv, http.MethodGet, "/v1/words?"+path, nil, nil)
		wantError(t, res, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest)
	}
}
