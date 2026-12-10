package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
)

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(v)
	if err == nil && !errors.Is(dec.Decode(&struct{}{}), io.EOF) {
		err = errors.New("the body must hold exactly one JSON value")
	}
	if err == nil {
		return true
	}
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		writeError(w, http.StatusRequestEntityTooLarge, apigen.ErrorCodeBodyTooLarge, "the request body is larger than 256 KiB")
		return false
	}
	writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, err.Error())
	return false
}
