package auth_test

import (
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"testing"
	"time"
)

// Run against a disposable local Compose stack. The account must have no
// required actions and its token lifetime must be shorter than the session.
func TestBrowserProfile(t *testing.T) {
	password := os.Getenv("TEST_BROWSER_PASSWORD")
	if password == "" {
		t.Skip("requires local Compose with check@example.com")
	}
	const origin = "http://localhost:3000"
	const issuer = "http://localhost:8180"
	jar, _ := cookiejar.New(nil)
	browser := &http.Client{Jar: jar, Timeout: 15 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 10 || req.URL.Scheme != "http" || (req.URL.Host != "localhost:3000" && req.URL.Host != "localhost:8180") {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	page, err := browser.Get(origin + "/api/auth/login")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(page.Body)
	page.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`<form[^>]+action="([^"]+)"`).FindSubmatch(body)
	if match == nil {
		t.Fatal("missing login form")
	}
	action, err := url.Parse(html.UnescapeString(string(match[1])))
	if err != nil || action.Scheme+"://"+action.Host != issuer || action.User != nil {
		t.Fatal("unexpected login origin")
	}
	// Only the expected Keycloak endpoint may receive the password.
	browser.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	result, err := browser.PostForm(action.String(), url.Values{"username": {"check@example.com"}, "password": {password}})
	if err != nil {
		t.Fatal(err)
	}
	result.Body.Close()
	location, err := result.Location()
	if err != nil || location.Scheme+"://"+location.Host != origin || location.Path != "/api/auth/callback" {
		t.Fatal("missing callback")
	}
	callback, err := browser.Get(location.String())
	if err != nil {
		t.Fatal("callback failed")
	}
	callback.Body.Close()
	if callback.StatusCode != 303 {
		t.Fatal(callback.StatusCode)
	}
	uuidV4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	profile := func(want int) string {
		t.Helper()
		res, err := browser.Get(origin + "/api/v1/users/me")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("profile status %d, want %d", res.StatusCode, want)
		}
		if want != 200 {
			return ""
		}
		var p struct {
			ID   string `json:"id"`
			Name string `json:"displayName"`
		}
		if json.NewDecoder(res.Body).Decode(&p) != nil || !uuidV4.MatchString(p.ID) || p.Name == "" {
			t.Fatal("invalid profile")
		}
		return p.ID
	}
	id := profile(200)
	if profile(200) != id {
		t.Fatal("unstable profile ID")
	}
	if wait := os.Getenv("TEST_REFRESH_WAIT"); wait != "" {
		d, err := time.ParseDuration(wait)
		if err != nil || d <= 0 || d >= 30*time.Minute {
			t.Fatal("invalid refresh interval")
		}
		time.Sleep(d)
		if profile(200) != id {
			t.Fatal("profile changed after refresh")
		}
	}
	req, _ := http.NewRequest("POST", origin+"/api/auth/logout", nil)
	req.Header.Set("Origin", origin)
	out, err := browser.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	out.Body.Close()
	if out.StatusCode != 204 {
		t.Fatal(out.StatusCode)
	}
	profile(401)
}
