package client

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"wellsky-pp-cli/internal/config"
)

func TestLoginKeepsSessionInMemory(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login/":
			fmt.Fprint(w, `<form action="/login/one"><input name="csrfmiddlewaretoken" value="one"><input name="username"><input name="next" value="/dashboard/"></form>`)
		case "/login/one":
			if err := r.ParseForm(); err != nil || r.Form.Get("username") != "operator" || r.Form.Get("csrfmiddlewaretoken") != "one" {
				http.Error(w, "bad first step", http.StatusBadRequest)
				return
			}
			fmt.Fprint(w, `<form action="/login/two"><input name="csrfmiddlewaretoken" value="two"><input name="username"><input name="password"><input name="next" value="/dashboard/"></form>`)
		case "/login/two":
			if err := r.ParseForm(); err != nil || r.Form.Get("username") != "operator" || r.Form.Get("password") != "correct-password" || r.Form.Get("csrfmiddlewaretoken") != "two" {
				http.Error(w, "bad second step", http.StatusUnauthorized)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "sessionid", Value: "temporary-session", Path: "/"})
			http.Redirect(w, r, "/dashboard/", http.StatusFound)
		case "/dashboard/":
			cookie, err := r.Cookie("sessionid")
			if err != nil || cookie.Value != "temporary-session" {
				http.Error(w, "missing session", http.StatusUnauthorized)
				return
			}
			fmt.Fprint(w, "ok")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	base, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	c := New(&config.Config{BaseURL: base.String()}, 0, 0)
	if err := c.Login(context.Background(), "operator", "correct-password"); err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	body, err := c.Get(context.Background(), "/dashboard/", nil)
	if err != nil {
		t.Fatalf("authenticated GET error = %v", err)
	}
	if string(body) != "ok" {
		t.Fatalf("authenticated body = %q", body)
	}
}
