package cli

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/net/html"
)

type weeklyHours struct {
	Caregiver string  `json:"caregiver"`
	Period    string  `json:"period"`
	Requested float64 `json:"requested_hours,omitempty"`
	Completed float64 `json:"completed_hours"`
	Scheduled float64 `json:"scheduled_in_progress_hours"`
	Remaining float64 `json:"remaining_hours,omitempty"`
	Utilized  string  `json:"utilized,omitempty"`
}

func newBusinessCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "hours", Short: "Answer hours and utilization questions"}
	cmd.AddCommand(newWeeklyHoursCmd(flags))
	return cmd
}

func newWeeklyHoursCmd(flags *rootFlags) *cobra.Command {
	var period string
	cmd := &cobra.Command{Use: "weekly", Short: "Completed, scheduled, and requested hours by caregiver"}
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		periodValue := map[string]string{"current": "current_week", "previous": "previous_week"}[period]
		if periodValue == "" {
			return usageErr(fmt.Errorf("period must be current or previous"))
		}
		if flags.dryRun {
			return printDryRunReport(cmd, flags, "/reports/caregiverhours/", periodValue)
		}
		c, err := flags.newClient()
		if err != nil {
			return err
		}
		body, err := c.RunStandardReport(cmd.Context(), "/reports/caregiverhours/", url.Values{"period": {periodValue}, "status": {"3"}, "select_all": {"on"}})
		if err != nil {
			return classifyAPIError(err, flags)
		}
		rows := parseWeeklyHours(body)
		out := make([][]string, 0, len(rows))
		for _, row := range rows {
			out = append(out, []string{row.Caregiver, row.Period, fmt.Sprintf("%.2f", row.Completed), fmt.Sprintf("%.2f", row.Scheduled), row.Utilized})
		}
		return printWellSkyValue(cmd, flags, map[string]any{"source": "caregiver_hours_report", "metric": "caregiver utilization", "rows": rows}, []string{"CAREGIVER", "PERIOD", "COMPLETED", "SCHEDULED", "UTILIZED"}, out)
	}
	cmd.Flags().StringVar(&period, "period", "current", "current or previous week")
	return cmd
}

func parseWeeklyHours(body []byte) []weeklyHours {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil
	}
	var current string
	rows := []weeklyHours{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			cells := rowCells(n)
			if len(cells) == 1 {
				current = cells[0]
			}
			if len(cells) >= 8 && strings.HasPrefix(cells[0], "Week of") {
				rows = append(rows, weeklyHours{Caregiver: current, Period: cells[0], Requested: hoursNumber(cells[1]), Completed: hoursNumber(cells[2]), Scheduled: hoursNumber(cells[3]), Remaining: hoursNumber(cells[6]), Utilized: cells[7]})
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	return rows
}

func hoursNumber(value string) float64 {
	n, _ := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, "%")), 64)
	return n
}
