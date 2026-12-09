package api_test

import (
	"net/http"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/content"
)

func TestRandomText(t *testing.T) {
	t.Parallel()
	srv, st, pool := newTestAPI(t, testConfig)

	res := do(t, srv, http.MethodGet, "/v1/texts/random", nil, nil)
	wantError(t, res, http.StatusServiceUnavailable, apigen.ErrorCodeNoTexts)

	err := st.SyncTexts(t.Context(), []content.Text{
		{ID: "text-a", Body: "the quick brown fox", Source: "Source A", License: "original"},
		{ID: "text-b", Body: "jumps over the lazy dog", Source: "Source B", License: "public-domain"},
	})
	if err != nil {
		t.Fatalf("SyncTexts: %v", err)
	}

	want := apigen.Text{ID: "text-b", Body: "jumps over the lazy dog", Source: "Source B", License: apigen.TextLicensePublicDomain}
	for range 20 {
		res = do(t, srv, http.MethodGet, "/v1/texts/random?exclude=text-a", nil, nil)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("status %d, want 200", res.StatusCode)
		}
		if got := decode[apigen.Text](t, res); got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}

	pool.Close()
	res = do(t, srv, http.MethodGet, "/v1/texts/random", nil, nil)
	wantError(t, res, http.StatusInternalServerError, apigen.ErrorCodeInternal)
}
