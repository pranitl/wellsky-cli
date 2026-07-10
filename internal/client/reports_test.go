package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"wellsky-pp-cli/internal/config"
)

func TestAddAllVisibleProfiles(t *testing.T) {
	values := url.Values{"select_all": {"on"}}
	page := []byte(`<input type="checkbox" name="caregivers" value="10"><input type="checkbox" name="caregivers" value="11"><input type="checkbox" name="select_all" value="on">`)
	if err := addAllVisibleProfiles(page, values); err != nil {
		t.Fatal(err)
	}
	if got := values["caregivers"]; len(got) != 2 || got[0] != "10" || got[1] != "11" {
		t.Fatalf("caregivers = %#v", got)
	}
	if values.Get("select_all_ids") != `["10","11"]` {
		t.Fatalf("select_all_ids = %q", values.Get("select_all_ids"))
	}
}

func TestRunStandardReportSupportsSynchronousHTML(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<form action="/report"><input name="csrfmiddlewaretoken" value="csrf"></form>`))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<div id="report_container"><table><tr><td>ready</td></tr></table></div>`))
	}))
	defer server.Close()
	c := New(&config.Config{BaseURL: server.URL}, 0, 0)
	body, err := c.RunStandardReport(context.Background(), "/report", url.Values{})
	if err != nil {
		t.Fatal(err)
	}
	if string(body) == "" {
		t.Fatal("expected report body")
	}
}
