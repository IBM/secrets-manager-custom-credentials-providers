package job

import (
	"fmt"
	"net/url"
	"strings"
)

// resolveJfrogURL validates the user supplied SMIN_JFROG_BASE_URL value against AllowedJfrogURLs and returns the
// URL to use.
//
// A single trailing slash is tolerated.
// Anything else besides the exact scheme and host of an allowlisted entry is rejected: userinfo, paths,
// queries, fragments, opaque URLs, whitespace and backslashes.
//
// The returned value is always the allowlist entry itself, never the raw user input.
func resolveJfrogURL(userURL string) (string, error) {
	canonical, err := canonicalOrigin(userURL)
	if err != nil {
		return "", fmt.Errorf("the value of SMIN_JFROG_BASE_URL (%q) is not a valid JFrog base URL: %s", userURL, err.Error())
	}

	if len(AllowedJfrogURLs) == 0 {
		return "", fmt.Errorf("the list of allowed JFrog base URLs is empty")
	}

	for _, allowed := range AllowedJfrogURLs {
		if canonical == strings.ToLower(strings.TrimSuffix(allowed, "/")) {
			return allowed, nil
		}
	}

	return "", fmt.Errorf("the value of SMIN_JFROG_BASE_URL (%q) is not an allowed JFrog base URL", userURL)
}

// canonicalOrigin strictly parses rawURL and returns "https://<lowercase host>".
// It fails unless rawURL consists solely of the https scheme, a host and (optionally) a single trailing slash.
func canonicalOrigin(rawURL string) (string, error) {
	if strings.ContainsAny(rawURL, " \t\r\n\\@?#") {
		return "", fmt.Errorf("it must not contain whitespace, backslashes, userinfo, a query or a fragment")
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("it cannot be parsed as a URL")
	}

	switch {
	case u.Scheme != "https":
		return "", fmt.Errorf("the scheme must be https")
	case u.Opaque != "":
		return "", fmt.Errorf("it must not be an opaque URL")
	case u.User != nil:
		return "", fmt.Errorf("it must not contain userinfo")
	case u.RawQuery != "" || u.ForceQuery:
		return "", fmt.Errorf("it must not contain a query")
	case u.Fragment != "" || u.RawFragment != "":
		return "", fmt.Errorf("it must not contain a fragment")
	case u.Host == "":
		return "", fmt.Errorf("it must contain a host")
	case u.RawPath != "" || (u.Path != "" && u.Path != "/"):
		return "", fmt.Errorf("it must not contain a path")
	}

	return "https://" + strings.ToLower(u.Host), nil
}
