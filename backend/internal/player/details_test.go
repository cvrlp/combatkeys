package player

import (
	"errors"
	"strings"
	"testing"
)

func TestCleanDetails(t *testing.T) {
	a := func(n int) string { return strings.Repeat("a", n) }
	site := func(n int) string { return "https://mightystriker.dev/" + a(n-len("https://mightystriker.dev/")) }
	full := Details{Bio: "Typing since 2026.\nRace me!", GitHub: "mighty-striker", X: "Mighty_Striker", Website: "https://mightystriker.dev"}
	for _, c := range []struct {
		name    string
		in      Details
		want    Details
		field   string
		blocked bool
	}{
		{name: "nothing", in: Details{}, want: Details{}},
		{name: "everything", in: full, want: full},

		{name: "a 250-character bio", in: Details{Bio: a(250)}, want: Details{Bio: a(250)}},
		{name: "a 251-character bio", in: Details{Bio: a(251)}, field: "bio"},
		{name: "a bio measured after trimming", in: Details{Bio: a(250) + "   \n "}, want: Details{Bio: a(250)}},
		{name: "a Windows line break counts once", in: Details{Bio: a(124) + "\r\n" + a(125)}, want: Details{Bio: a(124) + "\n" + a(125)}},
		{name: "spaces trimmed at line ends and around the bio", in: Details{Bio: "  Hello  \r\n  world  \r\n\r\n"}, want: Details{Bio: "Hello\n  world"}},
		{name: "a bio on 5 lines", in: Details{Bio: "a\nb\n\nd\ne"}, want: Details{Bio: "a\nb\n\nd\ne"}},
		{name: "a bio on 6 lines", in: Details{Bio: "a\nb\nc\nd\ne\nf"}, field: "bio"},
		{name: "a letter outside ASCII", in: Details{Bio: "Café"}, field: "bio"},
		{name: "a tab", in: Details{Bio: "a\tb"}, field: "bio"},
		{name: "a blocked word in the bio", in: Details{Bio: "What an ass!"}, field: "bio", blocked: true},

		{name: "a one-letter GitHub name", in: Details{GitHub: "a"}, want: Details{GitHub: "a"}},
		{name: "a 39-letter GitHub name", in: Details{GitHub: a(39)}, want: Details{GitHub: a(39)}},
		{name: "a 40-letter GitHub name", in: Details{GitHub: a(40)}, field: "github"},
		{name: "a GitHub name starting with a hyphen", in: Details{GitHub: "-a"}, field: "github"},
		{name: "a GitHub name ending with a hyphen", in: Details{GitHub: "a-"}, field: "github"},
		{name: "a GitHub name with two hyphens together", in: Details{GitHub: "a--b"}, field: "github"},
		{name: "a GitHub name with an underscore", in: Details{GitHub: "a_b"}, field: "github"},
		{name: "a GitHub name with @", in: Details{GitHub: "@mighty-striker"}, want: Details{GitHub: "mighty-striker"}},
		{name: "a pasted GitHub link", in: Details{GitHub: " https://github.com/Mighty-Striker/ "}, want: Details{GitHub: "Mighty-Striker"}},
		{name: "a GitHub link without https", in: Details{GitHub: "www.github.com/name?tab=repositories"}, want: Details{GitHub: "name"}},
		{name: "a GitHub repository link", in: Details{GitHub: "https://github.com/name/repo"}, field: "github"},
		{name: "a link to another site in the GitHub box", in: Details{GitHub: "https://gitlab.com/name"}, field: "github"},
		{name: "a blocked GitHub name", in: Details{GitHub: "DickHead7"}, field: "github", blocked: true},

		{name: "a 15-letter X name", in: Details{X: "Mighty_Striker1"}, want: Details{X: "Mighty_Striker1"}},
		{name: "a 16-letter X name", in: Details{X: a(16)}, field: "x"},
		{name: "an X name with a hyphen", in: Details{X: "a-b"}, field: "x"},
		{name: "an X name with @", in: Details{X: "@Mighty_1"}, want: Details{X: "Mighty_1"}},
		{name: "a pasted Twitter link", in: Details{X: "https://twitter.com/name"}, want: Details{X: "name"}},
		{name: "a shared X link", in: Details{X: "https://x.com/name?s=21&t=abc"}, want: Details{X: "name"}},
		{name: "a blocked X name", in: Details{X: "xXfuckXx"}, field: "x", blocked: true},

		{name: "a website", in: Details{Website: "https://mightystriker.dev"}, want: Details{Website: "https://mightystriker.dev"}},
		{name: "a website with a path, query and spaces around", in: Details{Website: "  https://mightystriker.dev/blog?page=2#top "}, want: Details{Website: "https://mightystriker.dev/blog?page=2#top"}},
		{name: "a 200-character website", in: Details{Website: site(200)}, want: Details{Website: site(200)}},
		{name: "a 201-character website", in: Details{Website: site(201)}, field: "website"},
		{name: "an http website", in: Details{Website: "http://mightystriker.dev"}, field: "website"},
		{name: "a website without https://", in: Details{Website: "mightystriker.dev"}, field: "website"},
		{name: "a website with a user part", in: Details{Website: "https://github.com@evil.example"}, field: "website"},
		{name: "a website with a user and password", in: Details{Website: "https://user:pass@evil.example"}, field: "website"},
		{name: "a website without a dot", in: Details{Website: "https://localhost"}, field: "website"},
		{name: "a website with a space", in: Details{Website: "https://mightystriker.dev/a b"}, field: "website"},
		{name: "a website outside ASCII", in: Details{Website: "https://exämple.com"}, field: "website"},
		{name: "a script link", in: Details{Website: "javascript:alert(1)"}, field: "website"},
		{name: "a website with a blocked word", in: Details{Website: "https://mightystriker.dev/shit"}, field: "website", blocked: true},
	} {
		got, err := CleanDetails(c.in)
		if c.field == "" {
			if err != nil || got != c.want {
				t.Errorf("%s: CleanDetails(%+v) = %+v, %v; want %+v", c.name, c.in, got, err, c.want)
			}
			continue
		}
		detailsErr, ok := errors.AsType[*DetailsError](err)
		if !ok || detailsErr.Field != c.field || detailsErr.Blocked != c.blocked {
			t.Errorf("%s: CleanDetails(%+v) error %#v, want field %q with blocked %v", c.name, c.in, err, c.field, c.blocked)
		}
	}
}
