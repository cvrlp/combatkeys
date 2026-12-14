package api

import (
	"math/rand/v2"
	"net/http"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/content"
)

func (s *server) GetWords(w http.ResponseWriter, _ *http.Request, params apigen.GetWordsParams) {
	test := content.WordTest{Mode: string(params.Mode), Length: params.Length, Seed: rand.Uint32()}
	words, err := test.Words()
	if err != nil {
		writeUnknownWordTest(w)
		return
	}
	writeJSON(w, http.StatusOK, apigen.WordTest{
		Mode:   params.Mode,
		Length: test.Length,
		Seed:   test.Seed,
		Words:  words,
	})
}

func writeUnknownWordTest(w http.ResponseWriter) {
	writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, "the length must be 15, 30 or 60 for a time test, and 10, 25 or 50 for a words test")
}
