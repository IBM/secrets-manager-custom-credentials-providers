package job

import (
	"net/url"
	"strings"
	"testing"
)

var testAllowedUrls = []string{
	"https://your_server_name.jfrog.io",
	"https://server_name.your_company.com",
	"https://server_name.your_company.com:8082",
}

// setAllowedURLs sets AllowedJfrogURLs for the duration of the test and restores the original value afterwards.
func setAllowedURLs(t *testing.T, urls []string) {
	t.Helper()
	original := AllowedJfrogURLs
	AllowedJfrogURLs = urls
	t.Cleanup(func() { AllowedJfrogURLs = original })
}

func TestResolveJfrogURL_Accepted(t *testing.T) {
	setAllowedURLs(t, testAllowedUrls)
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

// TestWithoutSlash_Accepted
func TestSingleSlash_Accepted(t *testing.T) {
	setAllowedURLs(t, testAllowedUrls)
	for _, allowedUrl := range AllowedJfrogURLs {
		resolvedUrl, err := resolveJfrogURL(allowedUrl + "/")
		if err != nil {
			t.Errorf("resolveJfrogURL(%q) unexpected error: %v", allowedUrl, err)
		}
		if resolvedUrl != allowedUrl {
			t.Errorf("resolveJfrogURL(%q) = %q, want the allowlisted value", allowedUrl, resolvedUrl)
		}
	}
}

func TestCaseInsensitive(t *testing.T) {
	setAllowedURLs(t, testAllowedUrls)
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

func TestEmptyList_Rejected(t *testing.T) {
	setAllowedURLs(t, []string{})
	resolvedUrl, err := resolveJfrogURL("https://your_server_name.jfrog.io")
	if err == nil {
		t.Errorf("resolveJfrogURL = %q, expected an error", resolvedUrl)
		return
	}
	if !strings.Contains(err.Error(), "the list of allowed JFrog base URLs is empty") {
		t.Errorf("resolveJfrogURL with empty list - error is not self-explanatory: %v", err)
	}
}

func TestResolveJfrogURL_Rejected(t *testing.T) {
	setAllowedURLs(t, testAllowedUrls)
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
