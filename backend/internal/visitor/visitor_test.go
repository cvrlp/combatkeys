package visitor_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/visitor"
)

const fromFly = "Fly-Client-IP"

var key = []byte("a key for these tests, 32 bytes +")

func from(address string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	if address != "" {
		r.Header.Set(fromFly, address)
	}
	return r
}

func fromTheSite(signed string) *http.Request {
	r := from("76.76.21.21")
	r.Header.Set(visitor.Header, signed)
	return r
}

func TestAddress(t *testing.T) {
	t.Parallel()
	visitors := visitor.New(fromFly, key)
	for _, test := range []struct{ sent, want string }{
		{"203.0.113.7", "203.0.113.7"},
		{"::ffff:203.0.113.7", "203.0.113.7"},
		{"2001:db8:1:2:3:4:5:6", "2001:db8:1:2::/64"},
		{"2001:db8:1:2::9", "2001:db8:1:2::/64"},
		{"2001:db8:1:3::9", "2001:db8:1:3::/64"},
		{"fe80::1%eth0", "fe80::/64"},
		{"nonsense", ""},
		{"", ""},
	} {
		if got := visitors.Address(from(test.sent)); got != test.want {
			t.Errorf("Address of %q = %q, want %q", test.sent, got, test.want)
		}
	}
}

func TestTheSiteHandsTheVisitorBack(t *testing.T) {
	t.Parallel()
	visitors := visitor.New(fromFly, key)
	for _, address := range []string{"203.0.113.7", "2001:db8:1:2:3:4:5:6"} {
		want := visitors.Address(from(address))
		if got := visitors.Address(fromTheSite(visitors.Sign(from(address)))); got != want {
			t.Errorf("signed for %s, then read back as %q, want %q", address, got, want)
		}
	}
}

func TestAMadeUpVisitorIsIgnored(t *testing.T) {
	t.Parallel()
	visitors := visitor.New(fromFly, key)
	signed := visitors.Sign(from("203.0.113.7"))
	_, signature, _ := strings.Cut(signed, "203.0.113.7.")
	for name, sent := range map[string]string{
		"no signature":          "203.0.113.7",
		"an empty signature":    "203.0.113.7.",
		"another address":       "203.0.113.8." + signature,
		"a shortened signature": signed[:len(signed)-1],
		"another key":           visitor.New(fromFly, []byte("another key for these tests, 32 b")).Sign(from("203.0.113.7")),
		"only a signature":      "." + signature,
		"nonsense":              "unsigned",
	} {
		if got := visitors.Address(fromTheSite(sent)); got != "76.76.21.21" {
			t.Errorf("%s: Address = %q, want the caller's own", name, got)
		}
	}
}

func TestSigningIgnoresWhatTheBrowserClaims(t *testing.T) {
	t.Parallel()
	visitors := visitor.New(fromFly, key)
	r := from("203.0.113.7")
	r.Header.Set(visitor.Header, visitors.Sign(from("198.51.100.1")))
	if got, want := visitors.Sign(r), visitors.Sign(from("203.0.113.7")); got != want {
		t.Errorf("Sign = %q, want %q", got, want)
	}
}

func TestSignIsNeverEmpty(t *testing.T) {
	t.Parallel()
	for name, visitors := range map[string]*visitor.Identifier{
		"no address":        visitor.New(fromFly, key),
		"no header, no key": visitor.New("", nil),
	} {
		if got := visitors.Sign(from("")); got == "" {
			t.Errorf("%s: Sign returned nothing, so the site would redirect the visitor forever", name)
		}
	}
}
