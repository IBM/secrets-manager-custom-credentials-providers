package job

import (
	"net/url"
	"strings"
	"testing"
)

func TestResolveJfrogURL_Accepted(t *testing.T) {
	for _, allowedUrl := range AllowedJfrogURLs {
		resolvedUrl, err := resolveJfrogURL(allowedUrl)
		if err != nil {
			t.Errorf("resolveJfrogURL(%q) unexpected error: %v", allowedUrl, err)
		}
		if resolvedUrl != allowedUrl {
			t.Errorf("resolveJfrogURL(%q) = %q, want the allowlisted value", allowedUrl, resolvedUrl)
		}
	}
}

func TestSingleSlash_Accepted(t *testing.T) {
	for _, allowedUrl := range AllowedJfrogURLs {
		if !strings.HasSuffix(allowedUrl, "/") {
			resolvedUrl, err := resolveJfrogURL(allowedUrl + "/")
			if err != nil {
				t.Errorf("resolveJfrogURL(%q) unexpected error: %v", allowedUrl, err)
			}
			if resolvedUrl != allowedUrl {
				t.Errorf("resolveJfrogURL(%q) = %q, want the allowlisted value", allowedUrl, resolvedUrl)
			}
		}
	}
}

func TestCaseInsensitive(t *testing.T) {
	for _, allowedUrl := range AllowedJfrogURLs {
		resolvedUrl, err := resolveJfrogURL(strings.ToUpper(allowedUrl))
		if err != nil {
			t.Errorf("resolveJfrogURL(%q) unexpected error: %v", allowedUrl, err)
		}
		if resolvedUrl != allowedUrl {
			t.Errorf("resolveJfrogURL(%q) = %q, want the allowlisted value", allowedUrl, resolvedUrl)
		}
	}
}

func TestResolveJfrogURL_Rejected(t *testing.T) {
	for _, allowedUrl := range AllowedJfrogURLs {
		allowedUrl = strings.TrimSuffix(allowedUrl, "/")
		parsed, err := url.Parse(allowedUrl)
		if err != nil {
			t.Errorf("URL in allowed URL list cannot be parsed as URL: %s", allowedUrl)
		}
		allowedHost := parsed.Host
		for _, in := range []string{
			"https:///",
			"not a url",
			"http://127.0.0.1:61434",
			"https://attacker.example.com",
			allowedUrl + "//",
			allowedUrl + "artifactory",
			allowedUrl + ".",
			allowedUrl + "\n",
			allowedUrl + " ",
			allowedUrl + ":1234",
			" " + allowedUrl,
			allowedHost,
			"ftp://" + allowedHost,
			"//" + allowedHost,
		} {
			got, err := resolveJfrogURL(in)
			if err == nil {
				t.Errorf("resolveJfrogURL(%q) = %q, expected an error", in, got)
				continue
			}
			if !strings.Contains(err.Error(), "SMIN_JFROG_BASE_URL") || !strings.Contains(err.Error(), "JFrog base URL") {
				t.Errorf("resolveJfrogURL(%q) error is not self-explanatory: %v", in, err)
			}
		}
	}
}
