// Copyright 2026 Pranit Lahoty and contributors. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/net/html"
	"wellsky-pp-cli/internal/config"
)

type personMatch struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Name string `json:"name"`
}

type openShift struct {
	Client string `json:"client"`
	Age    string `json:"age"`
	Path   string `json:"path"`
}

type careAlert struct {
	At      string `json:"at"`
	Message string `json:"message"`
}

type dashboardSummary struct {
	TaskStatus string      `json:"task_status"`
	AlertCount int         `json:"alert_count"`
	OpenShifts []openShift `json:"open_shifts"`
}

var personPath = regexp.MustCompile(`^/(clients|caregivers)/(\d+)/?$`)
var shiftPath = regexp.MustCompile(`^/scheduling/edit-shift/\d+/\d+/$`)
var shiftAge = regexp.MustCompile(`\s*\(([^)]+)\)\s*$`)

func newDashboardSummaryCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "summary",
		Short: "Summarize tasks, current care-alert count, and open shifts",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			body, err := c.Get(cmd.Context(), "/dashboard/", nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			alertsBody, err := c.Get(cmd.Context(), "/dashboard/alerts/", nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			summary := parseDashboard(body)
			summary.AlertCount = len(parseAlerts(alertsBody))
			return printWellSkyValue(cmd, flags, summary, []string{"TASK STATUS", "ALERTS", "OPEN SHIFTS"}, [][]string{{summary.TaskStatus, fmt.Sprint(summary.AlertCount), fmt.Sprint(len(summary.OpenShifts))}})
		},
	}
}

func newAlertsCmd(flags *rootFlags) *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "alerts",
		Short: "List current care alerts",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			body, err := c.Get(cmd.Context(), "/dashboard/alerts/", nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			alerts := parseAlerts(body)
			if limit > 0 && len(alerts) > limit {
				alerts = alerts[:limit]
			}
			rows := make([][]string, 0, len(alerts))
			for _, alert := range alerts {
				rows = append(rows, []string{alert.At, alert.Message})
			}
			return printWellSkyValue(cmd, flags, alerts, []string{"TIME", "ALERT"}, rows)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 25, "Maximum alerts to return (0 for all)")
	return cmd
}

func newOpenShiftsCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:     "open-shifts",
		Aliases: []string{"shifts"},
		Short:   "List open shifts shown on the dashboard",
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			body, err := c.Get(cmd.Context(), "/dashboard/", nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}
			shifts := parseDashboard(body).OpenShifts
			rows := make([][]string, 0, len(shifts))
			for _, shift := range shifts {
				rows = append(rows, []string{shift.Client, shift.Age, shift.Path})
			}
			return printWellSkyValue(cmd, flags, shifts, []string{"CLIENT", "AGE", "SHIFT PATH"}, rows)
		},
	}
}

func newFindCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:     "find <name>",
		Aliases: []string{"search"},
		Short:   "Find matching clients or caregivers by name",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := strings.TrimSpace(args[0])
			if query == "" {
				return usageErr(fmt.Errorf("a name or partial name is required"))
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			body, err := c.Get(cmd.Context(), "/search/", map[string]string{"q": query})
			if err != nil {
				return classifyAPIError(err, flags)
			}
			matches := parsePeople(body)
			rows := make([][]string, 0, len(matches))
			for _, match := range matches {
				rows = append(rows, []string{match.Type, match.ID, match.Name})
			}
			return printWellSkyValue(cmd, flags, matches, []string{"TYPE", "ID", "NAME"}, rows)
		},
	}
}

func newRuntimeAuthCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "auth", Aliases: []string{"onboard"}, Short: "Verify first-time WellSky sign-in"}
	var save bool
	login := &cobra.Command{
		Use:   "login",
		Short: "Sign in and optionally save username/password locally",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if flags.dryRun {
				return printWellSkyValue(cmd, flags, map[string]bool{"dry_run": true}, nil, nil)
			}
			_, _, username, password, err := flags.newAuthenticatedClient(cmd.Context())
			if err != nil {
				return err
			}
			result := map[string]any{"authenticated": true, "saved": false}
			if save {
				if err := config.SaveLogin(username, password); err != nil {
					return configErr(fmt.Errorf("saving credentials: %w", err))
				}
				path, _ := config.SavedCredentialsPath()
				result["saved"] = true
				result["credentials_file"] = path
			}
			return printWellSkyValue(cmd, flags, result, []string{"AUTHENTICATED", "SAVED"}, [][]string{{"true", fmt.Sprint(result["saved"])}})
		},
	}
	login.Flags().BoolVar(&save, "save", false, "Save the username and password to the local credentials file")
	cmd.AddCommand(login)
	cmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Show whether credentials are available (not whether login is valid)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load(flags.configPath)
			if err != nil {
				return configErr(err)
			}
			present := cfg.Username != "" && cfg.Password != ""
			if cfg.AuthHeader() != "" {
				present = true
			}
			return printWellSkyValue(cmd, flags, map[string]any{"credentials_present": present, "source": cfg.AuthSource}, []string{"CREDENTIALS", "SOURCE"}, [][]string{{fmt.Sprint(present), cfg.AuthSource}})
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "logout",
		Short: "Remove saved username/password from the local credentials file",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := config.ClearLogin(); err != nil {
				return configErr(fmt.Errorf("clearing saved credentials: %w", err))
			}
			return printWellSkyValue(cmd, flags, map[string]bool{"cleared": true}, []string{"CLEARED"}, [][]string{{"true"}})
		},
	})
	return cmd
}

func printWellSkyValue(cmd *cobra.Command, flags *rootFlags, value any, headers []string, rows [][]string) error {
	if flags.asJSON || flags.agent {
		return flags.printJSON(cmd, value)
	}
	if len(headers) == 0 {
		return nil
	}
	return flags.printTable(cmd, headers, rows)
}

func parseDashboard(body []byte) dashboardSummary {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return dashboardSummary{}
	}
	summary := dashboardSummary{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "p" {
			text := normalizedText(n)
			if strings.Contains(strings.ToLower(text), "nothing to do") {
				summary.TaskStatus = text
			}
		}
		if n.Type == html.ElementNode && n.Data == "a" {
			href := nodeAttribute(n, "href")
			if shiftPath.MatchString(href) {
				label := normalizedText(n)
				shift := openShift{Client: strings.TrimSpace(shiftAge.ReplaceAllString(label, "")), Path: href}
				if match := shiftAge.FindStringSubmatch(label); len(match) == 2 {
					shift.Age = match[1]
				}
				summary.OpenShifts = append(summary.OpenShifts, shift)
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	if summary.TaskStatus == "" {
		summary.TaskStatus = "Task status not available"
	}
	return summary
}

func parseAlerts(body []byte) []careAlert {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil
	}
	alerts := []careAlert{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			cells := rowCells(n)
			if len(cells) >= 2 && cells[0] != "Date/Time" && cells[1] != "Alert" {
				alerts = append(alerts, careAlert{At: cells[0], Message: cells[1]})
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	return alerts
}

func parsePeople(body []byte) []personMatch {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	matches := []personMatch{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			if parts := personPath.FindStringSubmatch(nodeAttribute(n, "href")); len(parts) == 3 {
				key := parts[1] + ":" + parts[2]
				if !seen[key] {
					seen[key] = true
					matches = append(matches, personMatch{Type: strings.TrimSuffix(parts[1], "s"), ID: parts[2], Name: normalizedText(n)})
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Name == matches[j].Name {
			return matches[i].ID < matches[j].ID
		}
		return matches[i].Name < matches[j].Name
	})
	return matches
}

func rowCells(row *html.Node) []string {
	cells := []string{}
	for child := row.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode && (child.Data == "td" || child.Data == "th") {
			cells = append(cells, normalizedText(child))
		}
	}
	return cells
}

func normalizedText(n *html.Node) string {
	parts := []string{}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			parts = append(parts, node.Data)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(strings.Join(parts, " ")), " ")
}

func nodeAttribute(n *html.Node, key string) string {
	for _, attr := range n.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}
