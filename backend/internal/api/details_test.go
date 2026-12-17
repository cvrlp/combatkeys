package api_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
)

func putDetails(t *testing.T, srv *httptest.Server, client *http.Client, body string) *http.Response {
	t.Helper()
	return doWith(t, client, http.MethodPut, srv.URL+"/v1/me/details", http.Header{"Content-Type": {"application/json"}}, strings.NewReader(body))
}

func detailsBody(bio, github, x, website string) string {
	return fmt.Sprintf(`{"bio":%q,"github":%q,"x":%q,"website":%q}`, bio, github, x, website)
}

func text(p *string) string {
	if p == nil {
		return "<null>"
	}
	return *p
}

func TestSetDetails(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, withAccounts(newFakeAccounts("ann")))
	ann := newAccount(t, srv, "ann", "Ann")

	res := putDetails(t, srv, ann, detailsBody("  Fast hands.\r\nRace me!  ", "@mighty-striker", "https://x.com/Mighty_Striker?s=21", "https://mightystriker.dev"))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("PUT /v1/me/details: status %d, want 200", res.StatusCode)
	}
	want := apigen.Details{Bio: "Fast hands.\nRace me!", Github: "mighty-striker", X: "Mighty_Striker", Website: "https://mightystriker.dev"}
	if got := decode[apigen.Details](t, res); got != want {
		t.Errorf("PUT returned %+v, want the cleaned %+v", got, want)
	}
	got := decode[apigen.Profile](t, profileOf(t, srv, "ann"))
	if text(got.Bio) != want.Bio || text(got.Github) != want.Github || text(got.X) != want.X || text(got.Website) != want.Website {
		t.Errorf("profile shows %q, %q, %q, %q; want %+v", text(got.Bio), text(got.Github), text(got.X), text(got.Website), want)
	}

	for _, c := range []struct {
		body string
		code apigen.ErrorCode
	}{
		{detailsBody("Café", "", "", ""), apigen.ErrorCodeInvalidBio},
		{detailsBody("What an ass!", "", "", ""), apigen.ErrorCodeBioNotAllowed},
		{detailsBody("", "-a", "", ""), apigen.ErrorCodeInvalidGithub},
		{detailsBody("", "", "a-b", ""), apigen.ErrorCodeInvalidX},
		{detailsBody("", "", "", "http://mightystriker.dev"), apigen.ErrorCodeInvalidWebsite},
		{detailsBody("", "DickHead7", "", ""), apigen.ErrorCodeLinkNotAllowed},
		{detailsBody("", "", "xXfuckXx", ""), apigen.ErrorCodeLinkNotAllowed},
		{detailsBody("", "", "", "https://mightystriker.dev/shit"), apigen.ErrorCodeLinkNotAllowed},
	} {
		wantError(t, putDetails(t, srv, ann, c.body), http.StatusBadRequest, c.code)
	}
	if got := decode[apigen.Profile](t, profileOf(t, srv, "ann")); text(got.Bio) != want.Bio || text(got.Website) != want.Website {
		t.Errorf("after refused saves, the profile shows %q and %q, want them unchanged", text(got.Bio), text(got.Website))
	}

	if res := putDetails(t, srv, ann, detailsBody(want.Bio, want.Github, want.X, "")); res.StatusCode != http.StatusOK {
		t.Fatalf("clearing the website: status %d, want 200", res.StatusCode)
	}
	if got := decode[apigen.Profile](t, profileOf(t, srv, "ann")); got.Website != nil || text(got.Github) != want.Github {
		t.Errorf("after clearing the website: website %q and GitHub %q, want null and still %q", text(got.Website), text(got.Github), want.Github)
	}

	valid := detailsBody("Hi", "", "", "")
	wantError(t, putDetails(t, srv, newGuest(t, srv), valid), http.StatusForbidden, apigen.ErrorCodeNotAnAccount)
	wantError(t, putDetails(t, srv, srv.Client(), valid), http.StatusUnauthorized, apigen.ErrorCodeNoSession)
}
