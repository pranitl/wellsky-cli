package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// RunStandardReport executes WellSky's asynchronous standard-report lifecycle
// and returns the rendered HTML. It is read-only despite the form POSTs: the
// POSTs create no business record and only request report generation.
func (c *Client) RunStandardReport(ctx context.Context, reportPath string, fields url.Values) ([]byte, error) {
	pageURL, err := url.Parse(strings.TrimRight(c.BaseURL, "/") + reportPath)
	if err != nil {
		return nil, err
	}
	page, err := c.fetchLoginPage(ctx, pageURL)
	if err != nil {
		return nil, fmt.Errorf("opening report form: %w", err)
	}
	form, err := parseLoginForm(page, pageURL)
	if err != nil {
		return nil, fmt.Errorf("reading report form: %w", err)
	}
	fields.Set("csrfmiddlewaretoken", form.csrf)
	fields.Set("return_type", "html")
	if fields.Get("select_all") == "on" {
		if err := addAllVisibleProfiles(page, fields); err != nil {
			return nil, err
		}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, form.action, strings.NewReader(fields.Encode()))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := c.HTTPClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("reading report response: %w", err)
	}
	// Older standard reports render synchronously. Their form POST already
	// contains the report HTML, so no asynchronous report ID exists.
	if strings.Contains(strings.ToLower(response.Header.Get("Content-Type")), "text/html") || strings.Contains(strings.ToLower(string(responseBody)), "report_container") {
		return responseBody, nil
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(responseBody, &created); err != nil || created.ID == "" {
		return nil, fmt.Errorf("WellSky did not return a report ID")
	}

	loadURL := strings.TrimRight(c.BaseURL, "/") + "/reports/get_data/" + created.ID + "/"
	load, _ := http.NewRequestWithContext(ctx, http.MethodPost, loadURL, strings.NewReader(fields.Encode()))
	load.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	loadResp, err := c.HTTPClient.Do(load)
	if err != nil {
		return nil, fmt.Errorf("requesting report data: %w", err)
	}
	loadResp.Body.Close()
	for attempt := 0; attempt < 20; attempt++ {
		displayURL := strings.TrimRight(c.BaseURL, "/") + "/reports/display/" + created.ID + "/"
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, displayURL, nil)
		resp, err := c.HTTPClient.Do(req)
		if err != nil {
			return nil, err
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if len(body) > 0 {
			return body, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return nil, fmt.Errorf("WellSky report was not ready before timeout")
}

// addAllVisibleProfiles mirrors standard_reports.js: selecting every visible
// caregiver/client stores the IDs in select_all_ids before form submission.
func addAllVisibleProfiles(page []byte, fields url.Values) error {
	doc, err := html.Parse(strings.NewReader(string(page)))
	if err != nil {
		return fmt.Errorf("parsing report profiles: %w", err)
	}
	ids := []string{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "input" && nodeAttr(n, "type") == "checkbox" {
			name, value := nodeAttr(n, "name"), nodeAttr(n, "value")
			if value != "" && (name == "caregivers" || name == "clients") {
				ids = append(ids, value)
				fields.Add(name, value)
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	encoded, err := json.Marshal(ids)
	if err != nil {
		return fmt.Errorf("encoding selected profiles: %w", err)
	}
	fields.Set("select_all_ids", string(encoded))
	return nil
}
