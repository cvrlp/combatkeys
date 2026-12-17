package player

import (
	"net/url"
	"regexp"
	"strings"
)

const (
	maxBioLength     = 250
	maxBioLines      = 5
	maxWebsiteLength = 200
	maxGitHubLength  = 39
)

type Details struct{ Bio, GitHub, X, Website string }

type DetailsError struct {
	Field   string
	Blocked bool
}

func (e *DetailsError) Error() string {
	if e.Blocked {
		return e.Field + " has a word that isn't allowed"
	}
	return e.Field + " isn't valid"
}

var (
	githubLink  = regexp.MustCompile(`(?i)^(?:https?://)?(?:www\.)?github\.com/([^/?#]+)/?(?:[?#].*)?$`)
	xLink       = regexp.MustCompile(`(?i)^(?:https?://)?(?:www\.|mobile\.)?(?:x|twitter)\.com/([^/?#]+)/?(?:[?#].*)?$`)
	githubName  = regexp.MustCompile(`^[A-Za-z0-9](?:-?[A-Za-z0-9])*$`)
	xName       = regexp.MustCompile(`^[A-Za-z0-9_]{1,15}$`)
	websiteHost = regexp.MustCompile(`(?i)^[a-z0-9-]+(?:\.[a-z0-9-]+)+$`)
)

func CleanDetails(d Details) (Details, error) {
	var out Details
	var err error
	if out.Bio, err = cleanBio(d.Bio); err != nil {
		return Details{}, err
	}
	if out.GitHub, err = cleanName(d.GitHub, "github", githubLink, func(name string) bool {
		return len(name) <= maxGitHubLength && githubName.MatchString(name)
	}); err != nil {
		return Details{}, err
	}
	if out.X, err = cleanName(d.X, "x", xLink, xName.MatchString); err != nil {
		return Details{}, err
	}
	if out.Website, err = cleanWebsite(d.Website); err != nil {
		return Details{}, err
	}
	return out, nil
}

func cleanBio(bio string) (string, error) {
	lines := strings.Split(strings.ReplaceAll(bio, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	bio = strings.TrimSpace(strings.Join(lines, "\n"))
	for i := range len(bio) {
		if c := bio[i]; c != '\n' && (c < ' ' || c > '~') {
			return "", &DetailsError{Field: "bio"}
		}
	}
	if len(bio) > maxBioLength || strings.Count(bio, "\n") >= maxBioLines {
		return "", &DetailsError{Field: "bio"}
	}
	if BlockedText(bio) {
		return "", &DetailsError{Field: "bio", Blocked: true}
	}
	return bio, nil
}

func cleanName(name, field string, link *regexp.Regexp, valid func(string) bool) (string, error) {
	name = strings.TrimSpace(name)
	if m := link.FindStringSubmatch(name); m != nil {
		name = m[1]
	}
	name = strings.TrimPrefix(name, "@")
	if name == "" {
		return "", nil
	}
	if !valid(name) {
		return "", &DetailsError{Field: field}
	}
	if Blocked(name) {
		return "", &DetailsError{Field: field, Blocked: true}
	}
	return name, nil
}

func cleanWebsite(website string) (string, error) {
	website = strings.TrimSpace(website)
	if website == "" {
		return "", nil
	}
	if len(website) > maxWebsiteLength {
		return "", &DetailsError{Field: "website"}
	}
	for i := range len(website) {
		if c := website[i]; c <= ' ' || c > '~' {
			return "", &DetailsError{Field: "website"}
		}
	}
	u, err := url.Parse(website)
	if err != nil || u.Scheme != "https" || u.User != nil || !websiteHost.MatchString(u.Hostname()) {
		return "", &DetailsError{Field: "website"}
	}
	if BlockedText(website) {
		return "", &DetailsError{Field: "website", Blocked: true}
	}
	return website, nil
}
