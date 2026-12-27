package instagramurl

import (
	"net/url"
	"regexp"
	"strings"
)

type Reference struct { URL string `json:"url"`; Kind string `json:"kind"`; Shortcode string `json:"shortcode"` }
var pathPattern = regexp.MustCompile(`^/(p|reel|reels|tv)/([A-Za-z0-9_-]+)/?$`)

// Detect accepts only canonical Instagram post/reel URL hosts. It never follows redirects or fetches URLs.
func Detect(raw string) (Reference, bool) {
	u, err := url.Parse(strings.TrimSpace(raw)); if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil { return Reference{}, false }
	host := strings.ToLower(u.Hostname()); if host != "instagram.com" && host != "www.instagram.com" && host != "m.instagram.com" { return Reference{}, false }
	if u.Port() != "" && u.Port() != "443" && u.Port() != "80" { return Reference{}, false }
	m := pathPattern.FindStringSubmatch(u.EscapedPath()); if len(m) != 3 { return Reference{}, false }
	kind := m[1]; if kind == "reels" { kind = "reel" }; if kind == "tv" { kind = "igtv" }
	return Reference{URL: "https://www.instagram.com/" + m[1] + "/" + m[2] + "/", Kind: kind, Shortcode: m[2]}, true
}
